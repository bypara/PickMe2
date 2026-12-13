package sessions

import (
	"fmt"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func login(r *service.Request) (rpc.Data, error) {
	u, err := r.Call("users", "CheckCredentials", "", r.Input)
	if err != nil {
		return nil, err
	}
	return r.Call("verification", "BeginLogin", service.Text(u, "id"), rpc.Data{"version": u["credentials_version"]})
}

func issue(r *service.Request) (rpc.Data, error) {
	op := r.Get("operation")
	if op == "" || r.ID == "" {
		return nil, service.Denied()
	}
	token := service.HMAC(r.Secret, op+"/"+r.Meta("flow"))
	state := sessionState{ID: r.ID, Version: service.Number(r.Input, "version"), Operation: op, ExpiresAt: time.Now().Add(24 * time.Hour)}
	if err := saveSession(r.Store(), token, state); err != nil {
		return nil, err
	}
	return rpc.Data{"_session": token, "id": r.ID}, nil
}

func validateSession(r *service.Request) (rpc.Data, error) {
	unauthorized := rpc.Fail(401, "Войдите в аккаунт.")
	token := r.Meta("session")
	if token == "" {
		return nil, unauthorized
	}
	state, err := loadSession(r.Store(), token)
	if err != nil {
		return nil, err
	}
	u, err := r.Call("users", "GetAccessContext", state.ID, nil)
	if err != nil {
		return nil, err
	}
	if u["active"] != true || u["email_verified_at"] == nil || fmt.Sprint(state.Version) != fmt.Sprint(u["credentials_version"]) {
		return nil, unauthorized
	}
	delete(u, "credentials_version")
	return u, nil
}

func logout(r *service.Request) (rpc.Data, error) {
	return nil, deleteSession(r.Store(), r.Meta("session"))
}
