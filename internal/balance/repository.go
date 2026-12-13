package balance

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func applyAdjustment(r *service.Request, entry adjustment) error {
	// Запоздалое сообщение или повтор после таймаута не меняют баланс.
	_, err := r.DB.Exec(r, `INSERT INTO work_time_adjustments(shift_id,user_id,delta_minutes,reason,source_revision)
   VALUES($1,$2,$3,$4,$5) ON CONFLICT(shift_id) DO UPDATE SET
   delta_minutes=excluded.delta_minutes,reason=excluded.reason,source_revision=excluded.source_revision
   WHERE work_time_adjustments.source_revision<excluded.source_revision AND work_time_adjustments.user_id=excluded.user_id`,
		entry.ShiftID, entry.UserID, entry.Delta, entry.Reason, entry.Revision)
	return err
}

func listAdjustments(r *service.Request, uid string) (rpc.Data, error) {
	return r.List("SELECT * FROM work_time_adjustments WHERE user_id=$1", uid)
}

func totalMinutes(r *service.Request, uid string) (rpc.Data, error) {
	return r.One("SELECT coalesce(sum(delta_minutes),0)::bigint AS balance_minutes FROM work_time_adjustments WHERE user_id=$1", uid)
}
