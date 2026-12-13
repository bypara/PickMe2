// Package verification реализует gRPC-сервис verification.
package verification

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса verification и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("StartRegistration", "users", begin)
	m.Handle("BeginLogin", "sessions", begin)
	m.Handle("BeginEmailVerification", "gateway", begin)
	m.Handle("BeginPasswordReset", "gateway", begin)
	m.Handle("BeginPasswordChange", "member", begin)
	m.Handle("BeginEmailChange", "member", begin)
	m.Handle("ResendCode", "gateway", resendCode)
	m.Handle("ConfirmEmailVerification", "gateway", confirm)
	m.Handle("ConfirmLogin", "gateway", confirm)
	m.Handle("ConfirmPasswordReset", "gateway", confirm)
	m.Handle("ConfirmPasswordChange", "member", confirm)
	m.Handle("ConfirmCurrentEmail", "member", confirm)
	m.Handle("ConfirmNewEmail", "member", confirm)
}
