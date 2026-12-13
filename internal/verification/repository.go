package verification

import (
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const limitScript = `
local n=redis.call("incr",KEYS[1])
if n==1 then redis.call("expire",KEYS[1],600) end
return n`

func incrementAttempts(db service.Store, digest string) (int, error) {
	return db.Cache.Eval(db, limitScript, []string{"verification:limit:" + digest}).Int()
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

func insertChallenge(db service.Store, input challengeInput) (rpc.Data, error) {
	return db.One(`INSERT INTO auth_challenges(id,user_id,purpose,credentials_version,target_email,flow_binding_hash,expires_at)
 VALUES($1,$2,$3,$4,$5,$6,now()+interval '10 minutes') RETURNING *`, input.ID, input.UserID, input.Purpose, input.Version, input.Target, input.Binding)
}

func findChallenge(db service.Store, id, binding string) (rpc.Data, error) {
	return db.One("SELECT * FROM auth_challenges WHERE id=$1 AND flow_binding_hash=$2 AND expires_at>now() AND status IN ('pending','processing')", id, binding)
}

func nextGeneration(db service.Store, c rpc.Data, stage string) (rpc.Data, error) {
	return db.One(`UPDATE auth_challenges SET code_generation=code_generation+1,stage=$3,status='pending',
 expires_at=now()+interval '10 minutes' WHERE id=$1 AND code_generation=$2 AND status=$4 RETURNING *`, c["id"], c["code_generation"], stage, c["status"])
}

func reserveOperation(db service.Store, id string, c rpc.Data, binding string) (rpc.Data, error) {
	return db.One(`UPDATE auth_challenges SET status='processing',operation_result=jsonb_build_object('binding',$4::text)
   WHERE id=$1 AND status='pending' AND code_generation=$2 AND stage=$3 AND expires_at>now() RETURNING *`, id, c["code_generation"], c["stage"], binding)
}

func finishOperation(db service.Store, id string, c rpc.Data) error {
	return db.Exec(`UPDATE auth_challenges SET status='consumed',operation_result='{"ok":true}',consumed_at=now()
  WHERE id=$1 AND status='processing' AND code_generation=$2`, id, c["code_generation"])
}

func saveCode(db service.Store, key, digest, id string, expires time.Time) error {
	if err := db.Cache.Set(db, key, digest, time.Until(expires)).Err(); err != nil {
		return err
	}
	return db.Cache.Set(db, "verification:resend:"+id, "1", time.Minute).Err()
}

func reserveResend(db service.Store, id string) (bool, error) {
	return db.Cache.SetNX(db, "verification:resend:"+id, "1", time.Minute).Result()
}

func verifyCode(db service.Store, key, digest string) (int, error) {
	return db.Cache.Eval(db, checkCode, []string{key, key + ":attempts"}, digest).Int()
}
