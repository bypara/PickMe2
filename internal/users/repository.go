package users

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const publicUser = "id,full_name,email,role,active,email_reminders,email_verified_at,created_at"

func getAccessContext(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+publicUser+",credentials_version FROM users WHERE id=$1", r.ID)
}

func findAccount(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+publicUser+",credentials_version FROM users WHERE email=$1", r.Get("email"))
}

func listUsers(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+publicUser+" FROM users WHERE ($1='' OR role=$1)", r.Get("role"))
}

func createUser(r *service.Request, account newUser) (rpc.Data, error) {
	return r.One("INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING "+publicUser, account.Name, account.Email, account.PasswordHash)
}

func loginAccount(r *service.Request, email string) (rpc.Data, error) {
	return r.One("SELECT "+publicUser+",credentials_version,password_hash FROM users WHERE email=$1", email)
}

func findUser(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+publicUser+" FROM users WHERE id=$1", r.ID)
}

func deactivate(r *service.Request) error {
	return r.Exec("UPDATE users SET active=false WHERE id=$1", r.ID)
}

func setRole(r *service.Request) (rpc.Data, error) {
	return r.One("UPDATE users SET role=$2 WHERE id=$1 RETURNING "+publicUser, r.ID, r.Get("role"))
}

func editProfile(r *service.Request) (rpc.Data, error) {
	return r.One("UPDATE users SET full_name=coalesce(nullif($2,''),full_name),email_reminders=coalesce($3,email_reminders) WHERE id=$1 RETURNING "+publicUser, r.ID, r.Get("full_name"), r.Input["email_reminders"])
}

func activeUser(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT email,last_operation,credentials_version FROM users WHERE id=$1 AND active", r.ID)
}

func markVerified(r *service.Request, version int64, op string) (rpc.Data, error) {
	return r.One(`UPDATE users SET email_verified_at=coalesce(email_verified_at,now()),last_operation=$3
   WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, r.ID, version, op)
}

func writeCredential(r *service.Request, version int64, op, col, newValue string, events []rpc.Data) (rpc.Data, error) {
	return r.One("UPDATE users SET "+col+`=$4,credentials_version=credentials_version+1,last_operation=$3,events=events||$5::jsonb
  WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, r.ID, version, op, newValue, events)
}
