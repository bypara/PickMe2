package gateway

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/go-playground/validator/v10"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/metadata"
)

type api struct{ clients rpc.Clients }

func (a api) register(mux *http.ServeMux) {
	for _, route := range routes {
		mux.HandleFunc(route.method+" "+route.path, func(w http.ResponseWriter, r *http.Request) {
			if err := a.serve(w, r, route); err != nil {
				p := rpc.Public(err)
				writeJSON(w, p.Status, object{"error": p})
			}
		})
	}
}

func cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil || len(c.Value) > 128 {
		return ""
	}
	if _, err := base64.RawURLEncoding.DecodeString(c.Value); err != nil {
		return ""
	}
	return c.Value
}

func setCookie(w http.ResponseWriter, name, value string, ttl int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/api", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: os.Getenv("COOKIE_SECURE") == "true", MaxAge: ttl})
}

func (a api) serve(w http.ResponseWriter, r *http.Request, route route) error {
	id := r.PathValue("id")
	if id != "" && route.rpc != "ResendCode" {
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil || n <= 0 {
			return rpc.Fail(404, "Запись не найдена.")
		}
	}
	session := cookie(r, "pickme_session")
	flow := cookie(r, "pickme_flow")
	if flow == "" && (route.service == "verification" || route.rpc == "Login" || route.rpc == "Register") {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		flow = base64.RawURLEncoding.EncodeToString(buf)
		setCookie(w, "pickme_flow", flow, 86400)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("session", session, "flow", flow, "ip", r.Header.Get("X-Real-IP")))
	in, photo, err := readInput(w, r, route)
	if err != nil {
		return err
	}
	d, err := a.dispatch(ctx, route, id, in, photo, session != "")
	if err != nil {
		return err
	}
	if route.rpc == "GetPhoto" {
		b, _ := d["_photo"].([]byte)
		w.Header().Set("Content-Type", d["_mime"].(string))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
		return nil
	}
	if token, ok := d["_session"].(string); ok {
		if route.rpc == "ConfirmLogin" {
			setCookie(w, "pickme_session", token, 86400)
		}
		delete(d, "_session")
	}
	switch route.rpc {
	case "Logout", "ConfirmNewEmail", "ConfirmPasswordChange":
		setCookie(w, "pickme_session", "", -1)
	}
	if route.success == 204 {
		w.WriteHeader(204)
		return nil
	}
	writeJSON(w, route.success, d)
	return nil
}

func (a api) dispatch(ctx context.Context, route route, id string, in object, photo []byte, signed bool) (object, error) {
	if route.rpc == "AnimalDetails" {
		pet, err := a.clients.Call(ctx, "animals", "GetAnimal", id, nil, nil)
		if err != nil || !signed {
			return pet, err
		}
		if _, err = a.clients.Call(ctx, "sessions", "ValidateSession", "", nil, nil); err != nil {
			if rpc.Public(err).Status == 401 {
				return pet, nil
			}
			return nil, err
		}
		// Отказ одного раздела не прерывает загрузку другого.
		var group errgroup.Group
		var book, tasks object
		group.Go(func() error {
			var err error
			book, err = a.clients.Call(ctx, "medical", "GetMedicalBook", id, nil, nil)
			return err
		})
		group.Go(func() error {
			var err error
			tasks, err = a.clients.Call(ctx, "care", "ListCareTasks", id, nil, nil)
			return err
		})
		_ = group.Wait()
		pet["medical_book"] = book
		pet["care_tasks"] = tasks
		return pet, nil
	}
	return a.clients.Call(ctx, route.service, route.rpc, id, in, photo)
}

var validate = validator.New()

var rules = map[string]string{
	"user_id":          "number,gt=0,max=19",
	"role":             "oneof=volunteer admin",
	"code":             "len=6,number",
	"microchip_number": "omitempty,len=15,number",
	"sex":              "oneof=male female unknown",
	"owner_status":     "oneof=private shelter unknown",
	"record_type":      "oneof=vaccination parasite_treatment note",
	"comment":          "max=2000",
	"notes":            "max=4000",
	"reason":           "max=1000",
}

func readInput(w http.ResponseWriter, r *http.Request, route route) (object, []byte, error) {
	bad := rpc.Fail(400, "Проверьте формат запроса.")
	large := rpc.Fail(413, "Превышен размер файла или формы.")
	in := object{}
	if route.fields == "!photo" {
		r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
		if err := r.ParseMultipartForm(6 << 20); err != nil {
			var max *http.MaxBytesError
			if errors.As(err, &max) {
				return nil, nil, large
			}
			return nil, nil, bad
		}
		defer r.MultipartForm.RemoveAll()
		form := r.MultipartForm.File
		if len(form) != 1 || len(form["photo"]) != 1 {
			return nil, nil, bad
		}
		if form["photo"][0].Size > 5<<20 {
			return nil, nil, large
		}
		file, err := form["photo"][0].Open()
		if err != nil {
			return nil, nil, bad
		}
		defer file.Close()
		buf, err := io.ReadAll(file)
		if err != nil {
			return nil, nil, bad
		}
		return in, buf, nil
	}
	if r.Method == "GET" {
		for k, values := range r.URL.Query() {
			if len(values) != 1 || !strings.Contains(" "+route.fields+" ", " ?"+k+" ") {
				return nil, nil, bad
			}
			in[k] = values[0]
		}
		return in, nil, nil
	}
	if r.ContentLength != 0 {
		kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if kind != "application/json" {
			return nil, nil, bad
		}
		buf, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
		if err != nil {
			return nil, nil, large
		}
		if json.Unmarshal(buf, &in) != nil || in == nil {
			return nil, nil, bad
		}
	}
	allowed := map[string]bool{}
	problem := rpc.Fail(422, "Проверьте поля формы.")
	problem.Fields = map[string]string{}
	for _, token := range strings.Fields(route.fields) {
		key := strings.TrimPrefix(token, "!")
		allowed[key] = true
		value, ok := in[key]
		if token[0] == '!' && (!ok || value == nil || value == "") {
			problem.Fields[key] = "Заполните поле."
		}
		if ok && value == nil && schema(key)["nullable"] != true {
			problem.Fields[key] = "Значение не может быть пустым."
		}
		if ok && value != nil {
			_, isBool := value.(bool)
			_, isString := value.(string)
			if (schema(key)["type"] == "boolean" && !isBool) || (schema(key)["type"] == "string" && !isString) {
				problem.Fields[key] = "Неверный тип."
			} else if str, ok := value.(string); ok {
				if rule := rules[key]; rule != "" && validate.Var(str, rule) != nil {
					problem.Fields[key] = "Проверьте значение."
				}
				if schema(key)["format"] == "date-time" {
					if _, err := time.Parse(time.RFC3339, str); err != nil {
						problem.Fields[key] = "Укажите дату и время с часовым поясом."
					}
				}
			}
		}
	}
	for k := range in {
		if !allowed[k] {
			problem.Fields[k] = "Недопустимое поле."
		}
	}
	if len(problem.Fields) > 0 {
		return nil, nil, problem
	}
	return in, nil, nil
}
