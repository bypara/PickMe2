package balance

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func recordShiftResult(r *service.Request) (rpc.Data, error) {
	entry := adjustment{ShiftID: r.ID, UserID: r.Get("user_id"), Delta: service.Number(r.Input, "delta"), Reason: r.Get("reason"), Revision: service.Number(r.Input, "revision")}
	if !entry.valid() {
		return nil, service.Invalid("shift_id")
	}
	err := applyAdjustment(r.Store(), entry)
	return rpc.Data{"ok": err == nil}, err
}

func readBalance(r *service.Request) (rpc.Data, error) {
	if r.ID != "" && !r.Admin() {
		return nil, service.Denied()
	}
	uid := r.ID
	if uid == "" {
		uid = r.UserID()
	}
	if r.Method == "ListTimeAdjustments" {
		return listAdjustments(r.Store(), uid)
	}
	return totalMinutes(r.Store(), uid)
}
