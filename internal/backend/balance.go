package backend

func init() {
	handle("RecordShiftResult", "shifts", func(r *request) (data, error) {
		if r.id == "" || r.get("user_id") == "" || number(r.in, "revision") < 1 {
			return nil, invalid("shift_id")
		}
		// Запоздалое сообщение или повтор после таймаута не меняют баланс.
		_, err := r.db.Exec(r, `INSERT INTO work_time_adjustments(shift_id,user_id,delta_minutes,reason,source_revision)
   VALUES($1,$2,$3,$4,$5) ON CONFLICT(shift_id) DO UPDATE SET
   delta_minutes=excluded.delta_minutes,reason=excluded.reason,source_revision=excluded.source_revision
   WHERE work_time_adjustments.source_revision<excluded.source_revision AND work_time_adjustments.user_id=excluded.user_id`,
			r.id, r.get("user_id"), number(r.in, "delta"), r.get("reason"), number(r.in, "revision"))
		return data{"ok": err == nil}, err
	})
	for _, method := range []string{"GetTimeBalance", "ListTimeAdjustments"} {
		handle(method, "member", func(r *request) (data, error) {
			if r.id != "" && !r.admin() {
				return nil, denied()
			}
			uid := r.id
			if uid == "" {
				uid = r.uid()
			}
			if method == "ListTimeAdjustments" {
				return r.list("SELECT * FROM work_time_adjustments WHERE user_id=$1", uid)
			}
			return r.one("SELECT coalesce(sum(delta_minutes),0)::bigint AS balance_minutes FROM work_time_adjustments WHERE user_id=$1", uid)
		})
	}
}
