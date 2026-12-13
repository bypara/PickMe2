package backend

func init() {
	handle("MarkNotificationRead", "member", func(r *request) (data, error) {
		if v, ok := r.in["read"]; ok && v != true {
			return nil, invalid("read")
		}
		return r.one("UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL RETURNING "+noteFields, r.id, r.uid())
	})
	handle("MarkAllNotificationsRead", "member", func(r *request) (data, error) {
		cutoff, err := timestamp(r.get("cutoff"))
		if err != nil {
			return nil, invalid("cutoff")
		}
		result, err := r.db.Exec(r, "UPDATE notifications SET read_at=now() WHERE user_id=$1 AND created_at<=$2 AND read_at IS NULL AND deleted_at IS NULL", r.uid(), cutoff)
		return data{"updated": result.RowsAffected()}, err
	})
	handle("HideNotification", "member", func(r *request) (data, error) {
		return nil, r.exec("UPDATE notifications SET deleted_at=COALESCE(deleted_at,now()) WHERE id=$1 AND user_id=$2", r.id, r.uid())
	})
}
