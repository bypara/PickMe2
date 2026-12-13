package backend

import (
	"github.com/bypara/PickMe2/internal/rpc"
)

// Один скрипт проверяет код, считает неудачи и резервирует успех.
// Ключ попыток не переживает сам код.
const checkCode = `
local expected=redis.call("get",KEYS[1])
if not expected then return 0 end
if expected~=ARGV[1] then
 local count=redis.call("incr",KEYS[2])
 if count==1 then redis.call("expire",KEYS[2],600) end
 if count>=5 then redis.call("del",KEYS[1]) end
 return 0
end
redis.call("del",KEYS[1],KEYS[2])
return 1`

func init() {
	handle("ConfirmEmailVerification", "gateway", confirm)
	handle("ConfirmLogin", "gateway", confirm)
	handle("ConfirmPasswordReset", "gateway", confirm)
	handle("ConfirmPasswordChange", "member", confirm)
	handle("ConfirmCurrentEmail", "member", confirm)
	handle("ConfirmNewEmail", "member", confirm)
}

func confirm(r *request) (data, error) {
	id := r.get("challenge_id")
	c, u, err := challenge(r, id)
	if err != nil {
		return nil, err
	}
	purpose := text(c, "purpose")
	action := map[string]string{
		"email_verification": "ConfirmEmailVerification", "login_code": "ConfirmLogin", "password_change_code": "ConfirmPasswordChange",
		"password_reset_code": "ConfirmPasswordReset", "email_change_code": "ConfirmCurrentEmail",
	}[purpose]
	if c["stage"] == "new" {
		action = "ConfirmNewEmail"
	}
	if action != r.method {
		return nil, invalid("code")
	}
	if purpose == "password_change_code" || purpose == "password_reset_code" {
		if !length(text(r.in, "new_password"), 12, 128) {
			return nil, invalid("new_password")
		}
	}
	// При повторе после ошибки RPC нельзя заменить новый пароль.
	binding := keyed(r.secret, id+"/"+text(r.in, "new_password"))
	if c["status"] == "pending" {
		key := codeKey(c)
		valid, err := r.cache.Eval(r, checkCode, []string{key, key + ":attempts"}, keyed(r.secret, key+r.get("code"))).Int()
		if err != nil {
			return nil, err
		}
		if valid != 1 {
			return nil, invalid("code")
		}
		c, err = r.one(`UPDATE auth_challenges SET status='processing',operation_result=jsonb_build_object('binding',$4::text)
   WHERE id=$1 AND status='pending' AND code_generation=$2 AND stage=$3 AND expires_at>now() RETURNING *`, id, c["code_generation"], c["stage"], binding)
		if err != nil {
			return nil, err
		}
	} else {
		saved, _ := c["operation_result"].(map[string]any)
		if saved["binding"] != binding {
			return nil, conflict()
		}
	}
	uid := text(c, "user_id")
	input := data{"operation": id, "version": c["credentials_version"]}
	switch action {
	case "ConfirmCurrentEmail":
		return rotate(r, c, u, "new")
	case "ConfirmLogin":
		if u["email_verified_at"] == nil {
			return nil, denied()
		}
	default:
		method := "MarkEmailVerified"
		if action == "ConfirmNewEmail" {
			method = "ChangeEmail"
			input["email"] = c["target_email"]
		}
		if action == "ConfirmPasswordChange" || action == "ConfirmPasswordReset" {
			method = "ChangePassword"
			input["new_password"] = r.in["new_password"]
		}
		if _, err = r.call("users", method, uid, input); err != nil {
			if rpc.Public(err).Status == 409 {
				return nil, rpc.Fail(409, "Этот адрес уже занят.")
			}
			return nil, err
		}
	}
	// Завершаем выдачу только один раз. После потери сессии нужен новый вход.
	if err = r.exec(`UPDATE auth_challenges SET status='consumed',operation_result='{"ok":true}',consumed_at=now()
  WHERE id=$1 AND status='processing' AND code_generation=$2`, id, c["code_generation"]); err != nil {
		return nil, err
	}
	if action == "ConfirmLogin" {
		return r.call("sessions", "CreateVerifiedSession", uid, input)
	}
	return data{"ok": true}, nil
}
