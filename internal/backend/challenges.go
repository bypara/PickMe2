package backend

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
)

func init() {
	handle("StartRegistration", "users", begin)
	handle("BeginLogin", "sessions", begin)
	handle("BeginEmailVerification", "gateway", begin)
	handle("BeginPasswordReset", "gateway", begin)
	handle("BeginPasswordChange", "member", begin)
	handle("BeginEmailChange", "member", begin)
	handle("ResendCode", "gateway", resendCode)
}

const limitScript = `
local n=redis.call("incr",KEYS[1])
if n==1 then redis.call("expire",KEYS[1],600) end
return n`

func (r *request) limited(scope string, max int) error {
	n, err := r.cache.Eval(r, limitScript, []string{"verification:limit:" + keyed(r.secret, scope)}).Int()
	if err != nil {
		return err
	}
	if n > max {
		return rpc.Fail(429, "Слишком много попыток. Попробуйте позже.")
	}
	return nil
}

func begin(r *request) (data, error) {
	if r.meta("flow") == "" {
		return nil, denied()
	}
	if err := r.limited("ip:"+r.meta("ip"), 100); err != nil {
		return nil, err
	}
	var user data
	var err error
	var target string
	purpose := map[string]string{
		"StartRegistration": "email_verification", "BeginEmailVerification": "email_verification", "BeginLogin": "login_code",
		"BeginPasswordReset": "password_reset_code", "BeginPasswordChange": "password_change_code", "BeginEmailChange": "email_change_code",
	}[r.method]
	switch r.method {
	case "BeginEmailVerification", "BeginPasswordReset":
		email := strings.ToLower(r.get("email"))
		if !validEmail(email) {
			return nil, invalid("email")
		}
		if err = r.limited("email:"+email, 12); err != nil {
			return nil, err
		}
		user, err = r.call("users", "FindAccount", "", data{"email": email})
		if err != nil && rpc.Public(err).Status != 404 {
			return nil, err
		}
		if user["active"] != true || (purpose == "email_verification") != (user["email_verified_at"] == nil) {
			return data{"challenge_id": rand.Text()}, nil
		}
	case "BeginPasswordChange", "BeginEmailChange":
		user, err = r.call("users", "CheckCredentials", "", data{"email": r.user["email"], "password": r.in["current_password"]})
		if err != nil {
			return nil, err
		}
		if user["id"] != r.uid() {
			return nil, denied()
		}
		if r.method == "BeginEmailChange" {
			target = strings.ToLower(r.get("new_email"))
			if !validEmail(target) || target == user["email"] {
				return nil, invalid("new_email")
			}
		}
	default:
		user, err = r.call("users", "GetAccessContext", r.id, nil)
		if err != nil {
			return nil, err
		}
		if r.method == "BeginLogin" && number(user, "credentials_version") != number(r.in, "version") {
			return nil, conflict()
		}
	}
	if err = r.limited("account:"+text(user, "id"), 30); err != nil {
		if r.method == "BeginPasswordReset" || r.method == "BeginEmailVerification" {
			return data{"challenge_id": rand.Text()}, nil
		}
		return nil, err
	}
	id := rand.Text()
	c, err := r.one(`INSERT INTO auth_challenges(id,user_id,purpose,credentials_version,target_email,flow_binding_hash,expires_at)
 VALUES($1,$2,$3,$4,$5,$6,now()+interval '10 minutes') RETURNING *`, id, user["id"], purpose, number(user, "credentials_version"), target, keyed(r.secret, r.meta("flow")))
	if err != nil {
		return nil, err
	}
	if err = sendCode(r, c, text(user, "email")); err != nil && r.method != "BeginPasswordReset" && r.method != "BeginEmailVerification" {
		return nil, err
	}
	return data{"challenge_id": id}, nil
}

func codeKey(c data) string {
	return fmt.Sprintf("verification:code:%s:%v", c["id"], c["code_generation"])
}

func sendCode(r *request, c data, address string) error {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n)
	key := codeKey(c)
	expires, err := timestamp(text(c, "expires_at"))
	if err != nil {
		return err
	}
	if err = r.cache.Set(r, key, keyed(r.secret, key+code), time.Until(expires)).Err(); err != nil {
		return err
	}
	if err = r.cache.Set(r, "verification:resend:"+text(c, "id"), "1", time.Minute).Err(); err != nil {
		return err
	}
	_, err = r.call("email", "EnqueueEmail", "", data{"user_id": c["user_id"], "recipient": address, "template": c["purpose"], "key": key,
		"expires_at": c["expires_at"], "content": "Код подтверждения: " + code + ". Действует 10 минут. Никому его не сообщайте."})
	return err
}

func challenge(r *request, id string) (data, data, error) {
	c, err := r.one("SELECT * FROM auth_challenges WHERE id=$1 AND flow_binding_hash=$2 AND expires_at>now() AND status IN ('pending','processing')", id, keyed(r.secret, r.meta("flow")))
	if err != nil {
		if rpc.Public(err).Status == 404 {
			return nil, nil, invalid("code")
		}
		return nil, nil, err
	}
	if c["purpose"] == "password_change_code" || c["purpose"] == "email_change_code" {
		if r.user == nil {
			r.user, err = r.call("sessions", "ValidateSession", "", nil)
			if err != nil {
				return nil, nil, err
			}
		}
		if r.user["id"] != c["user_id"] {
			return nil, nil, denied()
		}
	}
	u, err := r.call("users", "GetAccessContext", text(c, "user_id"), nil)
	if err != nil {
		return nil, nil, err
	}
	if u["active"] != true || number(c, "credentials_version") != number(u, "credentials_version") {
		return nil, nil, invalid("code")
	}
	return c, u, nil
}

func resendCode(r *request) (data, error) {
	c, u, err := challenge(r, r.id)
	if err != nil {
		return nil, err
	}
	if err = r.limited("resend:"+text(u, "id"), 10); err != nil {
		return nil, err
	}
	ok, err := r.cache.SetNX(r, "verification:resend:"+r.id, "1", time.Minute).Result()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, rpc.Fail(429, "Следующий код можно запросить через минуту.")
	}
	return rotate(r, c, u, text(c, "stage"))
}

func rotate(r *request, c, u data, stage string) (data, error) {
	next, err := r.one(`UPDATE auth_challenges SET code_generation=code_generation+1,stage=$3,status='pending',
 expires_at=now()+interval '10 minutes' WHERE id=$1 AND code_generation=$2 AND status=$4 RETURNING *`, c["id"], c["code_generation"], stage, c["status"])
	if err != nil {
		return nil, err
	}
	address := text(u, "email")
	if stage == "new" {
		address = text(c, "target_email")
	}
	return data{"challenge_id": next["id"]}, sendCode(r, next, address)
}
