package notifications

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func createNotification(r *service.Request) (rpc.Data, error) {
	if r.Get("key") == "" || r.Get("user_id") == "" || r.Get("type") != r.Caller {
		return nil, service.Denied()
	}
	note := notification{UserID: r.Get("user_id"), Source: r.Caller, Title: r.Get("title"), Body: r.Get("content"), ResourceID: r.ID, Key: r.Caller + "/" + r.Get("key")}
	return insertNotification(r.Store(), note)
}

func markNotificationRead(r *service.Request) (rpc.Data, error) {
	if v, ok := r.Input["read"]; ok && v != true {
		return nil, service.Invalid("read")
	}
	return setRead(r.Store(), r.ID, r.UserID())
}

func markAllNotificationsRead(r *service.Request) (rpc.Data, error) {
	cutoff, err := service.Timestamp(r.Get("cutoff"))
	if err != nil {
		return nil, service.Invalid("cutoff")
	}
	return readThrough(r.Store(), r.UserID(), cutoff)
}

func getUnreadCount(r *service.Request) (rpc.Data, error) {
	return countUnread(r.Store(), r.UserID())
}

func getNotification(r *service.Request) (rpc.Data, error) {
	return findNotification(r.Store(), r.ID, r.UserID())
}

func hideNotification(r *service.Request) (rpc.Data, error) {
	return softDelete(r.Store(), r.ID, r.UserID())
}

func listNotifications(r *service.Request) (rpc.Data, error) {
	return findNotifications(r.Store(), r.UserID(), r.Get("unread"))
}
