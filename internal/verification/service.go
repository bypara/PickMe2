package verification

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const limitScript = `
local n=redis.call("incr",KEYS[1])
if n==1 then redis.call("expire",KEYS[1],600) end
return n`

func limited(r *service.Request, scope string, max int) error {
	n, err := r.Cache.Eval(r, limitScript, []string{"verification:limit:" + service.HMAC(r.Secret, scope)}).Int()
	if err != nil {
		return err
	}
	if n > max {
		return rpc.Fail(429, "Слишком много попыток. Попробуйте позже.")
	}
	return nil
}

func begin(r *service.Request) (rpc.Data, error) {
	if r.Meta("flow") == "" {
		return nil, service.Denied()
	}
	if err := limited(r, "ip:"+r.Meta("ip"), 100); err != nil {
		return nil, err
	}
	var user rpc.Data
	var err error
	var target string
	purpose := map[string]string{
		"StartRegistration": "email_verification", "BeginEmailVerification": "email_verification", "BeginLogin": "login_code",
		"BeginPasswordReset": "password_reset_code", "BeginPasswordChange": "password_change_code", "BeginEmailChange": "email_change_code",
	}[r.Method]
	switch r.Method {
	case "BeginEmailVerification", "BeginPasswordReset":
		email := strings.ToLower(r.Get("email"))
		if !service.ValidEmail(email) {
			return nil, service.Invalid("email")
		}
		if err = limited(r, "email:"+email, 12); err != nil {
			return nil, err
		}
		user, err = r.Call("users", "FindAccount", "", rpc.Data{"email": email})
		if err != nil && rpc.Public(err).Status != 404 {
			return nil, err
		}
		if user["active"] != true || (purpose == "email_verification") != (user["email_verified_at"] == nil) {
			return rpc.Data{"challenge_id": rand.Text()}, nil
		}
	case "BeginPasswordChange", "BeginEmailChange":
		user, err = r.Call("users", "CheckCredentials", "", rpc.Data{"email": r.User["email"], "password": r.Input["current_password"]})
		if err != nil {
			return nil, err
		}
		if user["id"] != r.UserID() {
			return nil, service.Denied()
		}
		if r.Method == "BeginEmailChange" {
			target = strings.ToLower(r.Get("new_email"))
			if !service.ValidEmail(target) || target == user["email"] {
				return nil, service.Invalid("new_email")
			}
		}
	default:
		user, err = r.Call("users", "GetAccessContext", r.ID, nil)
		if err != nil {
			return nil, err
		}
		if r.Method == "BeginLogin" && service.Number(user, "credentials_version") != service.Number(r.Input, "version") {
			return nil, service.Conflict()
		}
	}
	if err = limited(r, "account:"+service.Text(user, "id"), 30); err != nil {
		if r.Method == "BeginPasswordReset" || r.Method == "BeginEmailVerification" {
			return rpc.Data{"challenge_id": rand.Text()}, nil
		}
		return nil, err
	}
	id := rand.Text()
	c, err := r.One(`INSERT INTO auth_challenges(id,user_id,purpose,credentials_version,target_email,flow_binding_hash,expires_at)
 VALUES($1,$2,$3,$4,$5,$6,now()+interval '10 minutes') RETURNING *`, id, user["id"], purpose, service.Number(user, "credentials_version"), target, service.HMAC(r.Secret, r.Meta("flow")))
	if err != nil {
		return nil, err
	}
	if err = sendCode(r, c, service.Text(user, "email")); err != nil && r.Method != "BeginPasswordReset" && r.Method != "BeginEmailVerification" {
		return nil, err
	}
	return rpc.Data{"challenge_id": id}, nil
}

func codeKey(c rpc.Data) string {
	return fmt.Sprintf("verification:code:%s:%v", c["id"], c["code_generation"])
}

func sendCode(r *service.Request, c rpc.Data, address string) error {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n)
	key := codeKey(c)
	expires, err := service.Timestamp(service.Text(c, "expires_at"))
	if err != nil {
		return err
	}
	if err = r.Cache.Set(r, key, service.HMAC(r.Secret, key+code), time.Until(expires)).Err(); err != nil {
		return err
	}
	if err = r.Cache.Set(r, "verification:resend:"+service.Text(c, "id"), "1", time.Minute).Err(); err != nil {
		return err
	}
	_, err = r.Call("email", "EnqueueEmail", "", rpc.Data{"user_id": c["user_id"], "recipient": address, "template": c["purpose"], "key": key,
		"expires_at": c["expires_at"], "content": "Код подтверждения: " + code + ". Действует 10 минут. Никому его не сообщайте."})
	return err
}

func challenge(r *service.Request, id string) (rpc.Data, rpc.Data, error) {
	c, err := r.One("SELECT * FROM auth_challenges WHERE id=$1 AND flow_binding_hash=$2 AND expires_at>now() AND status IN ('pending','processing')", id, service.HMAC(r.Secret, r.Meta("flow")))
	if err != nil {
		if rpc.Public(err).Status == 404 {
			return nil, nil, service.Invalid("code")
		}
		return nil, nil, err
	}
	if c["purpose"] == "password_change_code" || c["purpose"] == "email_change_code" {
		if r.User == nil {
			r.User, err = r.Call("sessions", "ValidateSession", "", nil)
			if err != nil {
				return nil, nil, err
			}
		}
		if r.User["id"] != c["user_id"] {
			return nil, nil, service.Denied()
		}
	}
	u, err := r.Call("users", "GetAccessContext", service.Text(c, "user_id"), nil)
	if err != nil {
		return nil, nil, err
	}
	if u["active"] != true || service.Number(c, "credentials_version") != service.Number(u, "credentials_version") {
		return nil, nil, service.Invalid("code")
	}
	return c, u, nil
}

func resendCode(r *service.Request) (rpc.Data, error) {
	c, u, err := challenge(r, r.ID)
	if err != nil {
		return nil, err
	}
	if err = limited(r, "resend:"+service.Text(u, "id"), 10); err != nil {
		return nil, err
	}
	ok, err := r.Cache.SetNX(r, "verification:resend:"+r.ID, "1", time.Minute).Result()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, rpc.Fail(429, "Следующий код можно запросить через минуту.")
	}
	return rotate(r, c, u, service.Text(c, "stage"))
}

func rotate(r *service.Request, c, u rpc.Data, stage string) (rpc.Data, error) {
	next, err := r.One(`UPDATE auth_challenges SET code_generation=code_generation+1,stage=$3,status='pending',
 expires_at=now()+interval '10 minutes' WHERE id=$1 AND code_generation=$2 AND status=$4 RETURNING *`, c["id"], c["code_generation"], stage, c["status"])
	if err != nil {
		return nil, err
	}
	address := service.Text(u, "email")
	if stage == "new" {
		address = service.Text(c, "target_email")
	}
	return rpc.Data{"challenge_id": next["id"]}, sendCode(r, next, address)
}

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

func confirm(r *service.Request) (rpc.Data, error) {
	id := r.Get("challenge_id")
	c, u, err := challenge(r, id)
	if err != nil {
		return nil, err
	}
	purpose := service.Text(c, "purpose")
	action := map[string]string{
		"email_verification": "ConfirmEmailVerification", "login_code": "ConfirmLogin", "password_change_code": "ConfirmPasswordChange",
		"password_reset_code": "ConfirmPasswordReset", "email_change_code": "ConfirmCurrentEmail",
	}[purpose]
	if c["stage"] == "new" {
		action = "ConfirmNewEmail"
	}
	if action != r.Method {
		return nil, service.Invalid("code")
	}
	if purpose == "password_change_code" || purpose == "password_reset_code" {
		if !service.Length(service.Text(r.Input, "new_password"), 12, 128) {
			return nil, service.Invalid("new_password")
		}
	}
	// При повторе после ошибки RPC нельзя заменить новый пароль.
	binding := service.HMAC(r.Secret, id+"/"+service.Text(r.Input, "new_password"))
	if c["status"] == "pending" {
		key := codeKey(c)
		valid, err := r.Cache.Eval(r, checkCode, []string{key, key + ":attempts"}, service.HMAC(r.Secret, key+r.Get("code"))).Int()
		if err != nil {
			return nil, err
		}
		if valid != 1 {
			return nil, service.Invalid("code")
		}
		c, err = r.One(`UPDATE auth_challenges SET status='processing',operation_result=jsonb_build_object('binding',$4::text)
   WHERE id=$1 AND status='pending' AND code_generation=$2 AND stage=$3 AND expires_at>now() RETURNING *`, id, c["code_generation"], c["stage"], binding)
		if err != nil {
			return nil, err
		}
	} else {
		saved, _ := c["operation_result"].(map[string]any)
		if saved["binding"] != binding {
			return nil, service.Conflict()
		}
	}
	uid := service.Text(c, "user_id")
	input := rpc.Data{"operation": id, "version": c["credentials_version"]}
	switch action {
	case "ConfirmCurrentEmail":
		return rotate(r, c, u, "new")
	case "ConfirmLogin":
		if u["email_verified_at"] == nil {
			return nil, service.Denied()
		}
	default:
		method := "MarkEmailVerified"
		if action == "ConfirmNewEmail" {
			method = "ChangeEmail"
			input["email"] = c["target_email"]
		}
		if action == "ConfirmPasswordChange" || action == "ConfirmPasswordReset" {
			method = "ChangePassword"
			input["new_password"] = r.Input["new_password"]
		}
		if _, err = r.Call("users", method, uid, input); err != nil {
			if rpc.Public(err).Status == 409 {
				return nil, rpc.Fail(409, "Этот адрес уже занят.")
			}
			return nil, err
		}
	}
	// Завершаем выдачу только один раз. После потери сессии нужен новый вход.
	if err = r.Exec(`UPDATE auth_challenges SET status='consumed',operation_result='{"ok":true}',consumed_at=now()
  WHERE id=$1 AND status='processing' AND code_generation=$2`, id, c["code_generation"]); err != nil {
		return nil, err
	}
	if action == "ConfirmLogin" {
		return r.Call("sessions", "CreateVerifiedSession", uid, input)
	}
	return rpc.Data{"ok": true}, nil
}
