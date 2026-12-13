package notifications

import (
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const noteFields = "id,type,title,body,resource_type,resource_id,created_at,read_at"

func countUnread(db service.Store, actorID string) (rpc.Data, error) {
	return db.One("SELECT count(*) AS count FROM notifications WHERE user_id=$1 AND deleted_at IS NULL AND read_at IS NULL", actorID)
}

func findNotification(db service.Store, id, actorID string) (rpc.Data, error) {
	return db.One("SELECT "+noteFields+" FROM notifications WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL", id, actorID)
}

func softDelete(db service.Store, id, actorID string) (rpc.Data, error) {
	return nil, db.Exec("UPDATE notifications SET deleted_at=COALESCE(deleted_at,now()) WHERE id=$1 AND user_id=$2", id, actorID)
}

func findNotifications(db service.Store, actorID, unread string) (rpc.Data, error) {
	filter := ""
	switch unread {
	case "true":
		filter = " AND read_at IS NULL"
	case "false":
		filter = " AND read_at IS NOT NULL"
	case "":
	default:
		return nil, service.Invalid("unread")
	}
	return db.List("SELECT "+noteFields+" FROM notifications WHERE user_id=$1 AND deleted_at IS NULL"+filter, actorID)
}

func insertNotification(db service.Store, note notification) (rpc.Data, error) {
	return db.One(`INSERT INTO notifications(user_id,type,title,body,resource_type,resource_id,deduplication_key)
   VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(user_id,deduplication_key)
   DO UPDATE SET deduplication_key=excluded.deduplication_key RETURNING id`,
		note.UserID, note.Source, note.Title, note.Body, note.Source, note.ResourceID, note.Key)
}

func setRead(db service.Store, id, actorID string) (rpc.Data, error) {
	return db.One("UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL RETURNING "+noteFields, id, actorID)
}

func readThrough(db service.Store, actorID string, cutoff time.Time) (rpc.Data, error) {
	result, err := db.DB.Exec(db, "UPDATE notifications SET read_at=now() WHERE user_id=$1 AND created_at<=$2 AND read_at IS NULL AND deleted_at IS NULL", actorID, cutoff)
	return rpc.Data{"updated": result.RowsAffected()}, err
}
