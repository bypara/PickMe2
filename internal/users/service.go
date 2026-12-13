package users

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"golang.org/x/crypto/argon2"
)

// Ограничиваем число одновременных вычислений Argon2id по памяти контейнера.
var slots = make(chan struct{}, 3)

func derive(password string, salt []byte) []byte {
	slots <- struct{}{}
	defer func() { <-slots }()
	return argon2.IDKey([]byte(password), salt, 2, 64*1024, 2, 32)
}

func hashPassword(password string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	return base64.RawStdEncoding.EncodeToString(append(salt, derive(password, salt)...))
}

func register(r *service.Request) (rpc.Data, error) {
	email, name, password := strings.ToLower(r.Get("email")), r.Get("full_name"), service.Text(r.Input, "password")
	if !service.ValidEmail(email) {
		return nil, service.Invalid("email")
	}
	if !service.Length(name, 2, 100) {
		return nil, service.Invalid("full_name")
	}
	if !service.Length(password, 12, 128) {
		return nil, service.Invalid("password")
	}
	user, err := createUser(r.Store(), newUser{Name: name, Email: email, PasswordHash: hashPassword(password)})
	if err != nil {
		return nil, err
	}
	code, err := r.Call("verification", "StartRegistration", service.Text(user, "id"), nil)
	if err != nil {
		// Регистрация завершена. Отправку можно повторить через /api/email-verification.
		user["delivery_pending"] = true
	} else {
		user["challenge_id"] = code["challenge_id"]
	}
	return user, nil
}

func credentials(r *service.Request) (rpc.Data, error) {
	email := strings.ToLower(r.Get("email"))
	u, err := loginAccount(r.Store(), email)
	if err != nil && rpc.Public(err).Status != 404 {
		return nil, err
	}
	hash, _ := base64.RawStdEncoding.DecodeString(service.Text(u, "password_hash"))
	if len(hash) != 48 {
		hash = make([]byte, 48)
	}
	if subtle.ConstantTimeCompare(hash[16:], derive(service.Text(r.Input, "password"), hash[:16])) != 1 || u["active"] != true {
		return nil, rpc.Fail(401, "Неверная почта или пароль.")
	}
	if u["email_verified_at"] == nil {
		return nil, rpc.Fail(403, "Подтвердите адрес почты.")
	}
	delete(u, "password_hash")
	return u, nil
}

func getUser(r *service.Request) (rpc.Data, error) {
	if r.ID == "" {
		r.ID = r.UserID()
	}
	if r.ID != r.UserID() && !r.Admin() {
		return nil, service.Denied()
	}
	return findUser(r.Store(), r.ID)
}

func deactivateUser(r *service.Request) (rpc.Data, error) {
	if r.UserID() == r.ID {
		return nil, service.Conflict()
	}
	return nil, deactivate(r.Store(), r.ID)
}

func updateUser(r *service.Request) (rpc.Data, error) {
	if _, ok := r.Input["role"]; ok {
		if !r.Admin() {
			return nil, service.Denied()
		}
		if r.UserID() == r.ID || len(r.Input) != 1 {
			return nil, service.Conflict()
		}
		return setRole(r.Store(), r.ID, r.Get("role"))
	}
	if r.UserID() != r.ID {
		return nil, service.Denied()
	}
	if _, ok := r.Input["full_name"]; ok && !service.Length(r.Get("full_name"), 2, 100) {
		return nil, service.Invalid("full_name")
	}
	return editProfile(r.Store(), r.ID, r.Get("full_name"), r.Input["email_reminders"])
}

func applyChange(r *service.Request) (rpc.Data, error) {
	version, op := service.Number(r.Input, "version"), r.Get("operation")
	if op == "" || version < 1 {
		return nil, service.Denied()
	}
	u, err := activeUser(r.Store(), r.ID)
	if err != nil {
		return nil, err
	}
	if u["last_operation"] == op {
		return rpc.Data{"ok": true}, nil
	}
	if version != service.Number(u, "credentials_version") {
		return nil, service.Conflict()
	}
	if r.Method == "MarkEmailVerified" {
		return markVerified(r.Store(), r.ID, version, op)
	}
	address := service.Text(u, "email")
	col, newValue, template, body := "email", r.Get("email"), "email_changed", "Адрес почты изменён."
	if r.Method == "ChangePassword" {
		password := service.Text(r.Input, "new_password")
		if !service.Length(password, 12, 128) {
			return nil, service.Invalid("new_password")
		}
		col, newValue, template, body = "password_hash", hashPassword(password), "password_changed", "Пароль изменён."
	} else if !service.ValidEmail(newValue) || newValue == address {
		return nil, service.Invalid("new_email")
	}
	events := outbox.Event(r.ID, template, "Безопасность аккаунта", body, address)
	return writeCredential(r.Store(), r.ID, version, op, col, newValue, events)
}

func getAccessContext(r *service.Request) (rpc.Data, error) {
	return accountByID(r.Store(), r.ID)
}

func findAccount(r *service.Request) (rpc.Data, error) {
	return accountByEmail(r.Store(), r.Get("email"))
}

func listUsers(r *service.Request) (rpc.Data, error) {
	return accountsByRole(r.Store(), r.Get("role"))
}
