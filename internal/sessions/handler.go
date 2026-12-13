// Package sessions реализует gRPC-сервис sessions.
package sessions

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса sessions и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("Login", "gateway", login)
	m.Handle("Logout", "gateway", logout)
	m.Handle("CreateVerifiedSession", "verification", issue)
	m.Handle("ValidateSession", "gateway users animals care photos medical shifts balance meetings verification notifications email", validateSession)
}
