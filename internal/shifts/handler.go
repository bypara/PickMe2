// Package shifts реализует gRPC-сервис shifts.
package shifts

import (
	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса shifts и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("CreateShift", "admin", createShift)
	m.Handle("GetShift", "member", getShift)
	m.Handle("ListShifts", "member", listShifts)
	m.Handle("CancelShift", "admin", cancelShift)
	m.Handle("CheckIn", "member", attend)
	m.Handle("CheckOut", "member", attend)
	m.Handle("GetAttendanceNotices", "member", getAttendanceNotices)
	m.Worker(syncShifts)
	m.Handle("UpdateShift", "admin", updateShift)
	m.Worker(reviewShifts)
	m.Worker(outbox.Relay)
}
