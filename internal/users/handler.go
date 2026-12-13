// Package users реализует gRPC-сервис users.
package users

import (
	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса users и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("Register", "gateway", register)
	m.Handle("CheckCredentials", "sessions verification", credentials)
	m.Handle("GetAccessContext", "sessions verification meetings shifts", getAccessContext)
	m.Handle("FindAccount", "verification", findAccount)
	m.Handle("GetUser", "member", getUser)
	m.Handle("ListUsers", "admin", listUsers)
	m.Handle("UpdateUser", "member", updateUser)
	m.Handle("DeactivateUser", "admin", deactivateUser)
	for _, action := range []string{"MarkEmailVerified", "ChangeEmail", "ChangePassword"} {
		m.Handle(action, "verification", applyChange)
	}
	m.Worker(outbox.Relay)
}
