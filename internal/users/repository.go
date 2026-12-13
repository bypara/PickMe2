package users

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const publicUser = "id,full_name,email,role,active,email_reminders,email_verified_at,created_at"

func accountByID(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT "+publicUser+",credentials_version FROM users WHERE id=$1", id)
}

func accountByEmail(db service.Store, email string) (rpc.Data, error) {
	return db.One("SELECT "+publicUser+",credentials_version FROM users WHERE email=$1", email)
}

func accountsByRole(db service.Store, role string) (rpc.Data, error) {
	return db.List("SELECT "+publicUser+" FROM users WHERE ($1='' OR role=$1)", role)
}

func createUser(db service.Store, account newUser) (rpc.Data, error) {
	return db.One("INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING "+publicUser, account.Name, account.Email, account.PasswordHash)
}

func loginAccount(db service.Store, email string) (rpc.Data, error) {
	return db.One("SELECT "+publicUser+",credentials_version,password_hash FROM users WHERE email=$1", email)
}

func findUser(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT "+publicUser+" FROM users WHERE id=$1", id)
}

func deactivate(db service.Store, id string) error {
	return db.Exec("UPDATE users SET active=false WHERE id=$1", id)
}

func setRole(db service.Store, id, role string) (rpc.Data, error) {
	return db.One("UPDATE users SET role=$2 WHERE id=$1 RETURNING "+publicUser, id, role)
}

func editProfile(db service.Store, id, fullName string, reminders any) (rpc.Data, error) {
	return db.One("UPDATE users SET full_name=coalesce(nullif($2,''),full_name),email_reminders=coalesce($3,email_reminders) WHERE id=$1 RETURNING "+publicUser, id, fullName, reminders)
}

func activeUser(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT email,last_operation,credentials_version FROM users WHERE id=$1 AND active", id)
}

func markVerified(db service.Store, id string, version int64, op string) (rpc.Data, error) {
	return db.One(`UPDATE users SET email_verified_at=coalesce(email_verified_at,now()),last_operation=$3
   WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, id, version, op)
}

func writeCredential(db service.Store, id string, version int64, op, col, newValue string, events []rpc.Data) (rpc.Data, error) {
	return db.One("UPDATE users SET "+col+`=$4,credentials_version=credentials_version+1,last_operation=$3,events=events||$5::jsonb
  WHERE id=$1 AND credentials_version=$2 AND active RETURNING true AS ok`, id, version, op, newValue, events)
}
