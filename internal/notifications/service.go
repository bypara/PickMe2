package notifications

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func createNotification(r *service.Request) (rpc.Data, error) {
	if r.Get("key") == "" || r.Get("user_id") == "" || r.Get("type") != r.Caller {
		return nil, service.Denied()
	}
	return r.One(`INSERT INTO notifications(user_id,type,title,body,resource_type,resource_id,deduplication_key)
   VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(user_id,deduplication_key)
   DO UPDATE SET deduplication_key=excluded.deduplication_key RETURNING id`,
		r.Get("user_id"), r.Caller, r.Get("title"), r.Get("content"), r.Caller, r.ID, r.Caller+"/"+r.Get("key"))
}

func getUnreadCount(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT count(*) AS count FROM notifications WHERE user_id=$1 AND deleted_at IS NULL AND read_at IS NULL", r.UserID())
}

func listNotifications(r *service.Request) (rpc.Data, error) {
	filter := ""
	switch r.Get("unread") {
	case "true":
		filter = " AND read_at IS NULL"
	case "false":
		filter = " AND read_at IS NOT NULL"
	case "":
	default:
		return nil, service.Invalid("unread")
	}
	return r.List("SELECT "+noteFields+" FROM notifications WHERE user_id=$1 AND deleted_at IS NULL"+filter, r.UserID())
}

func getNotification(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+noteFields+" FROM notifications WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL", r.ID, r.UserID())
}

const noteFields = "id,type,title,body,resource_type,resource_id,created_at,read_at"

func markNotificationRead(r *service.Request) (rpc.Data, error) {
	if v, ok := r.Input["read"]; ok && v != true {
		return nil, service.Invalid("read")
	}
	return r.One("UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL RETURNING "+noteFields, r.ID, r.UserID())
}

func markAllNotificationsRead(r *service.Request) (rpc.Data, error) {
	cutoff, err := service.Timestamp(r.Get("cutoff"))
	if err != nil {
		return nil, service.Invalid("cutoff")
	}
	result, err := r.DB.Exec(r, "UPDATE notifications SET read_at=now() WHERE user_id=$1 AND created_at<=$2 AND read_at IS NULL AND deleted_at IS NULL", r.UserID(), cutoff)
	return rpc.Data{"updated": result.RowsAffected()}, err
}

func hideNotification(r *service.Request) (rpc.Data, error) {
	return nil, r.Exec("UPDATE notifications SET deleted_at=COALESCE(deleted_at,now()) WHERE id=$1 AND user_id=$2", r.ID, r.UserID())
}
