// Package care реализует gRPC-сервис care.
package care

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса care и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("CreateCareTask", "member", createCareTask)
	m.Handle("ListCareTasks", "member", listCareTasks)
	m.Handle("GetCareTask", "member", task)
	m.Handle("UpdateCareTask", "member", updateCareTask)
	m.Handle("DeleteCareTask", "member", deleteCareTask)
	m.Handle("CompleteCareTask", "member", completeCareTask)
	m.Handle("ReopenCareTask", "member", reopenCareTask)
}
