package backend

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/bypara/PickMe2/internal/rpc"
	"golang.org/x/crypto/argon2"
)

const publicUser = "id,full_name,email,role,active,email_reminders,email_verified_at,created_at"

func init() {
	handle("Register", "gateway", register)
	handle("CheckCredentials", "sessions verification", credentials)
	handle("GetAccessContext", "sessions verification meetings shifts", func(r *request) (data, error) {
		return r.one("SELECT "+publicUser+",credentials_version FROM users WHERE id=$1", r.id)
	})
	handle("FindAccount", "verification", func(r *request) (data, error) {
		return r.one("SELECT "+publicUser+",credentials_version FROM users WHERE email=$1", r.get("email"))
	})
}

func validEmail(s string) bool {
	address, err := mail.ParseAddress(s)
	return len(s) <= 254 && err == nil && address.Address == s
}

func length(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}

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

func register(r *request) (data, error) {
	email, name, password := strings.ToLower(r.get("email")), r.get("full_name"), text(r.in, "password")
	if !validEmail(email) {
		return nil, invalid("email")
	}
	if !length(name, 2, 100) {
		return nil, invalid("full_name")
	}
	if !length(password, 12, 128) {
		return nil, invalid("password")
	}
	user, err := r.one("INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING "+publicUser, name, email, hashPassword(password))
	if err != nil {
		return nil, err
	}
	code, err := r.call("verification", "StartRegistration", text(user, "id"), nil)
	if err != nil {
		// Регистрация завершена. Отправку можно повторить через /api/email-verification.
		user["delivery_pending"] = true
	} else {
		user["challenge_id"] = code["challenge_id"]
	}
	return user, nil
}

func credentials(r *request) (data, error) {
	email := strings.ToLower(r.get("email"))
	u, err := r.one("SELECT "+publicUser+",credentials_version,password_hash FROM users WHERE email=$1", email)
	if err != nil && rpc.Public(err).Status != 404 {
		return nil, err
	}
	hash, _ := base64.RawStdEncoding.DecodeString(text(u, "password_hash"))
	if len(hash) != 48 {
		hash = make([]byte, 48)
	}
	if subtle.ConstantTimeCompare(hash[16:], derive(text(r.in, "password"), hash[:16])) != 1 || u["active"] != true {
		return nil, rpc.Fail(401, "Неверная почта или пароль.")
	}
	if u["email_verified_at"] == nil {
		return nil, rpc.Fail(403, "Подтвердите адрес почты.")
	}
	delete(u, "password_hash")
	return u, nil
}
