package backend

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func init() {
	handle("CheckIn", "member", attend)
	handle("CheckOut", "member", attend)
	handle("GetAttendanceNotices", "member", func(r *request) (data, error) {
		return r.list("SELECT "+shiftFields+` FROM volunteer_shifts WHERE user_id=$1 AND
    (status IN ('missed','needs_review') OR (status='completed' AND
     floor(extract(epoch from checked_out_at-checked_in_at)/60)<floor(extract(epoch from planned_end-planned_start)/60)))`, r.uid())
	})
	workers["shifts"] = append(workers["shifts"], syncShifts)
}

func attend(r *request) (data, error) {
	s, err := getShift(r)
	if err != nil {
		return nil, err
	}
	if s["user_id"] != r.uid() {
		return nil, denied()
	}
	if r.method == "CheckIn" {
		if s["checked_in_at"] != nil {
			return s, nil
		}
		s, err = changeShift(r, `UPDATE volunteer_shifts SET checked_in_at=coalesce(checked_in_at,now()),status='active'
   WHERE id=$1 AND status IN ('planned','active') AND planned_end>now()`, r.id)
	} else {
		if s["status"] == "completed" {
			return s, nil
		}
		if s["status"] != "active" {
			return nil, conflict()
		}
		// Начисление и его версия сохраняются до первого обращения к Balance.
		s, err = changeShift(r, `UPDATE volunteer_shifts SET checked_out_at=now(),status='completed',
   revision=revision+1,balance_sync_status='pending',
   events=CASE WHEN floor(extract(epoch from now()-checked_in_at)/60)<floor(extract(epoch from planned_end-planned_start)/60)
   THEN events||$2::jsonb ELSE events END WHERE id=$1 AND status='active'`, r.id, shiftEvent(r.uid(), "Есть недоработка. Проверьте баланс времени."))
	}
	if err != nil {
		// Два одновременных запроса могут прочитать старое состояние до UPDATE.
		latest, lookup := getShift(r)
		if lookup == nil && (latest["status"] == "completed" || r.method == "CheckIn" && latest["checked_in_at"] != nil) {
			return latest, nil
		}
		return nil, err
	}
	if s["status"] == "completed" {
		r.syncOne(r, s)
	}
	return s, nil
}

func (a *app) syncOne(ctx context.Context, s data) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reason := text(s, "reason")
	if reason == "" {
		reason = text(s, "status")
	}
	_, err := a.peers.Call(ctx, "balance", "RecordShiftResult", text(s, "id"), data{
		"user_id": s["user_id"], "delta": number(s, "worked_minutes") - number(s, "planned_minutes"),
		"revision": s["revision"], "reason": reason,
	}, nil)
	if err != nil {
		return
	}
	result, err := a.db.Exec(ctx, "UPDATE volunteer_shifts SET balance_sync_status='synced' WHERE id=$1 AND revision=$2", s["id"], s["revision"])
	if err == nil && result.RowsAffected() == 1 {
		s["balance_sync_status"] = "synced"
	}
}

func syncShifts(ctx context.Context, a *app) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		rows, err := a.db.Query(ctx, "SELECT "+shiftFields+" FROM volunteer_shifts WHERE balance_sync_status='pending' ORDER BY id LIMIT 100")
		if err != nil {
			continue
		}
		items, err := pgx.CollectRows(rows, rowValues)
		if err != nil {
			continue
		}
		for _, s := range items {
			a.syncOne(ctx, s)
		}
	}
}
