// Package photos реализует gRPC-сервис photos.
package photos

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса photos и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("GetPhoto", "gateway", photo)
	m.Handle("CreatePhoto", "member", photo)
	m.Handle("ReplacePhoto", "member", photo)
	m.Handle("DeletePhoto", "member", photo)
}
