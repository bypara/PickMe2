package backend

func init() {
	handle("CreateNotification", "users meetings shifts verification", func(r *request) (data, error) {
		if r.get("key") == "" || r.get("user_id") == "" || r.get("type") != r.caller {
			return nil, denied()
		}
		return r.one(`INSERT INTO notifications(user_id,type,title,body,resource_type,resource_id,deduplication_key)
   VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(user_id,deduplication_key)
   DO UPDATE SET deduplication_key=excluded.deduplication_key RETURNING id`,
			r.get("user_id"), r.caller, r.get("title"), r.get("content"), r.caller, r.id, r.caller+"/"+r.get("key"))
	})
	handle("GetUnreadCount", "member", func(r *request) (data, error) {
		return r.one("SELECT count(*) AS count FROM notifications WHERE user_id=$1 AND deleted_at IS NULL AND read_at IS NULL", r.uid())
	})
	handle("ListNotifications", "member", func(r *request) (data, error) {
		filter := ""
		switch r.get("unread") {
		case "true":
			filter = " AND read_at IS NULL"
		case "false":
			filter = " AND read_at IS NOT NULL"
		case "":
		default:
			return nil, invalid("unread")
		}
		return r.list("SELECT "+noteFields+" FROM notifications WHERE user_id=$1 AND deleted_at IS NULL"+filter, r.uid())
	})
	handle("GetNotification", "member", func(r *request) (data, error) {
		return r.one("SELECT "+noteFields+" FROM notifications WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL", r.id, r.uid())
	})
}

const noteFields = "id,type,title,body,resource_type,resource_id,created_at,read_at"
