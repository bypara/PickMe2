// Package notifications реализует gRPC-сервис notifications.
package notifications

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса notifications и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("CreateNotification", "users meetings shifts verification", createNotification)
	m.Handle("GetUnreadCount", "member", getUnreadCount)
	m.Handle("ListNotifications", "member", listNotifications)
	m.Handle("GetNotification", "member", getNotification)
	m.Handle("MarkNotificationRead", "member", markNotificationRead)
	m.Handle("MarkAllNotificationsRead", "member", markAllNotificationsRead)
	m.Handle("HideNotification", "member", hideNotification)
}
