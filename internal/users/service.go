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

func getAccessContext(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+publicUser+",credentials_version FROM users WHERE id=$1", r.ID)
}

func findAccount(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+publicUser+",credentials_version FROM users WHERE email=$1", r.Get("email"))
}

const publicUser = "id,full_name,email,role,active,email_reminders,email_verified_at,created_at"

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
	user, err := r.One("INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING "+publicUser, name, email, hashPassword(password))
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
	u, err := r.One("SELECT "+publicUser+",credentials_version,password_hash FROM users WHERE email=$1", email)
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
	return r.One("SELECT "+publicUser+" FROM users WHERE id=$1", r.ID)
}

func listUsers(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+publicUser+" FROM users WHERE ($1='' OR role=$1)", r.Get("role"))
}

func deactivateUser(r *service.Request) (rpc.Data, error) {
	if r.UserID() == r.ID {
		return nil, service.Conflict()
	}
	return nil, r.Exec("UPDATE users SET active=false WHERE id=$1", r.ID)
}

func updateUser(r *service.Request) (rpc.Data, error) {
	if _, ok := r.Input["role"]; ok {
		if !r.Admin() {
			return nil, service.Denied()
		}
		if r.UserID() == r.ID || len(r.Input) != 1 {
			return nil, service.Conflict()
		}
		return r.One("UPDATE users SET role=$2 WHERE id=$1 RETURNING "+publicUser, r.ID, r.Get("role"))
	}
	if r.UserID() != r.ID {
		return nil, service.Denied()
	}
	if _, ok := r.Input["full_name"]; ok && !service.Length(r.Get("full_name"), 2, 100) {
		return nil, service.Invalid("full_name")
	}
	return r.One("UPDATE users SET full_name=coalesce(nullif($2,''),full_name),email_reminders=coalesce($3,email_reminders) WHERE id=$1 RETURNING "+publicUser, r.ID, r.Get("full_name"), r.Input["email_reminders"])
}

func applyChange(r *service.Request) (rpc.Data, error) {
	version, op := service.Number(r.Input, "version"), r.Get("operation")
	if op == "" || version < 1 {
		return nil, service.Denied()
	}
	u, err := r.One("SELECT email,last_operation,credentials_version FROM users WHERE id=$1 AND active", r.ID)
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
		return r.One(`UPDATE users SET email_verified_at=coalesce(email_verified_at,now()),last_operation=$3
   WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, r.ID, version, op)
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
	return r.One("UPDATE users SET "+col+`=$4,credentials_version=credentials_version+1,last_operation=$3,events=events||$5::jsonb
  WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, r.ID, version, op, newValue, outbox.Event(r.ID, template, "Безопасность аккаунта", body, address))
}
