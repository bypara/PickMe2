package backend

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/redis/go-redis/v9"
)

func init() {
	handle("Login", "gateway", login)
	handle("Logout", "gateway", func(r *request) (data, error) {
		return nil, r.cache.Del(r, sessionKey(r.meta("session"))).Err()
	})
	handle("CreateVerifiedSession", "verification", issue)
	handle("ValidateSession", "gateway users animals care photos medical shifts balance meetings verification notifications email", validateSession)
}

func digest(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func keyed(key []byte, s string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return digest(h.Sum(nil))
}
func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "sessions:" + digest(sum[:])
}

func login(r *request) (data, error) {
	u, err := r.call("users", "CheckCredentials", "", r.in)
	if err != nil {
		return nil, err
	}
	return r.call("verification", "BeginLogin", text(u, "id"), data{"version": u["credentials_version"]})
}

// Ключ операции живёт дольше проверки кода. Выход не позволяет повторно
// создать сессию из той же операции даже при повторе RPC.
const issueScript = `
if redis.call("exists",KEYS[2]) == 1 then
 return redis.call("exists",KEYS[1])
end
redis.call("set",KEYS[1],ARGV[1],"EX",86400)
redis.call("set",KEYS[2],"1","EX",86400)
return 1`

func issue(r *request) (data, error) {
	op := r.get("operation")
	if op == "" || r.id == "" {
		return nil, denied()
	}
	token := keyed(r.secret, op+"/"+r.meta("flow"))
	raw, _ := json.Marshal(data{"id": r.id, "version": number(r.in, "version"), "issued_by_operation_id": op, "expires_at": time.Now().Add(24 * time.Hour)})
	success, err := r.cache.Eval(r, issueScript, []string{sessionKey(token), "sessions:issuance:" + op}, string(raw)).Int()
	if err != nil {
		return nil, err
	}
	if success != 1 {
		return nil, conflict()
	}
	return data{"_session": token, "id": r.id}, nil
}

func validateSession(r *request) (data, error) {
	unauthorized := rpc.Fail(401, "Войдите в аккаунт.")
	token := r.meta("session")
	if token == "" {
		return nil, unauthorized
	}
	raw, err := r.cache.Get(r, sessionKey(token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, unauthorized
	}
	if err != nil {
		return nil, err
	}
	var state data
	if json.Unmarshal(raw, &state) != nil {
		return nil, unauthorized
	}
	u, err := r.call("users", "GetAccessContext", text(state, "id"), nil)
	if err != nil {
		return nil, err
	}
	if u["active"] != true || u["email_verified_at"] == nil || fmt.Sprint(state["version"]) != fmt.Sprint(u["credentials_version"]) {
		return nil, unauthorized
	}
	delete(u, "credentials_version")
	return u, nil
}
