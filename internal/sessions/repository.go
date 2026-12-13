package sessions

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"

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

// Ключ операции живёт дольше проверки кода. Выход не позволяет повторно
// создать сессию из той же операции даже при повторе RPC.
const issueScript = `
if redis.call("exists",KEYS[2]) == 1 then
 return redis.call("exists",KEYS[1])
end
redis.call("set",KEYS[1],ARGV[1],"EX",86400)
redis.call("set",KEYS[2],"1","EX",86400)
return 1`

func saveSession(r *service.Request, token string, state sessionState) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	success, err := r.Cache.Eval(r, issueScript, []string{sessionKey(token), "sessions:issuance:" + state.Operation}, string(raw)).Int()
	if err != nil {
		return err
	}
	if success != 1 {
		return service.Conflict()
	}
	return nil
}

func loadSession(r *service.Request, token string) (sessionState, error) {
	var state sessionState
	unauthorized := rpc.Fail(401, "Войдите в аккаунт.")
	raw, err := r.Cache.Get(r, sessionKey(token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return state, unauthorized
	}
	if err != nil {
		return state, err
	}

	if json.Unmarshal(raw, &state) != nil {
		return state, unauthorized
	}
	return state, nil
}
