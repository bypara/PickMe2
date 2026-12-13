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
	return insertNotification(r, note)
}

func markNotificationRead(r *service.Request) (rpc.Data, error) {
	if v, ok := r.Input["read"]; ok && v != true {
		return nil, service.Invalid("read")
	}
	return setRead(r)
}

func markAllNotificationsRead(r *service.Request) (rpc.Data, error) {
	cutoff, err := service.Timestamp(r.Get("cutoff"))
	if err != nil {
		return nil, service.Invalid("cutoff")
	}
	return readThrough(r, cutoff)
}
