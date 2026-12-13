// Package meetings реализует gRPC-сервис meetings.
package meetings

import (
	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса meetings и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("CreateMeetingRequest", "member", createMeetingRequest)
	m.Handle("GetMeetingRequest", "member", meeting)
	m.Handle("ListMeetingRequests", "member", listMeetingRequests)
	m.Handle("UpdateMeetingRequest", "member", editMeeting)
	m.Handle("CancelMeetingRequest", "member", editMeeting)
	m.Worker(outbox.Relay)
}
