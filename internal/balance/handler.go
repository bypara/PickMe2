// Package balance реализует gRPC-сервис balance.
package balance

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса balance и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("RecordShiftResult", "shifts", recordShiftResult)
	m.Handle("GetTimeBalance", "member", readBalance)
	m.Handle("ListTimeAdjustments", "member", readBalance)
}
