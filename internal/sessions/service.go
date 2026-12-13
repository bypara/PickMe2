package sessions

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/redis/go-redis/v9"
)

func logout(r *service.Request) (rpc.Data, error) {
	return nil, r.Cache.Del(r, sessionKey(r.Meta("session"))).Err()
}

func digest(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "sessions:" + digest(sum[:])
}

func login(r *service.Request) (rpc.Data, error) {
	u, err := r.Call("users", "CheckCredentials", "", r.Input)
	if err != nil {
		return nil, err
	}
	return r.Call("verification", "BeginLogin", service.Text(u, "id"), rpc.Data{"version": u["credentials_version"]})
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

func issue(r *service.Request) (rpc.Data, error) {
	op := r.Get("operation")
	if op == "" || r.ID == "" {
		return nil, service.Denied()
	}
	token := service.HMAC(r.Secret, op+"/"+r.Meta("flow"))
	raw, _ := json.Marshal(rpc.Data{"id": r.ID, "version": service.Number(r.Input, "version"), "issued_by_operation_id": op, "expires_at": time.Now().Add(24 * time.Hour)})
	success, err := r.Cache.Eval(r, issueScript, []string{sessionKey(token), "sessions:issuance:" + op}, string(raw)).Int()
	if err != nil {
		return nil, err
	}
	if success != 1 {
		return nil, service.Conflict()
	}
	return rpc.Data{"_session": token, "id": r.ID}, nil
}

func validateSession(r *service.Request) (rpc.Data, error) {
	unauthorized := rpc.Fail(401, "Войдите в аккаунт.")
	token := r.Meta("session")
	if token == "" {
		return nil, unauthorized
	}
	raw, err := r.Cache.Get(r, sessionKey(token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, unauthorized
	}
	if err != nil {
		return nil, err
	}
	var state rpc.Data
	if json.Unmarshal(raw, &state) != nil {
		return nil, unauthorized
	}
	u, err := r.Call("users", "GetAccessContext", service.Text(state, "id"), nil)
	if err != nil {
		return nil, err
	}
	if u["active"] != true || u["email_verified_at"] == nil || fmt.Sprint(state["version"]) != fmt.Sprint(u["credentials_version"]) {
		return nil, unauthorized
	}
	delete(u, "credentials_version")
	return u, nil
}
