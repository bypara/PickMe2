package backend

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

func init() {
	handle("UpdateShift", "admin", updateShift)
	workers["shifts"] = append(workers["shifts"], reviewShifts)
}

func updateShift(r *request) (data, error) {
	s, err := getShift(r)
	if err != nil {
		return nil, err
	}
	uid := text(s, "user_id")
	value := func(k string) string {
		if _, ok := r.in[k]; ok {
			return r.get(k)
		}
		return text(s, k)
	}
	if s["status"] == "planned" {
		if r.in["checked_in_at"] != nil || r.in["checked_out_at"] != nil {
			return nil, conflict()
		}
		start, end, err := planned(value("planned_start"), value("planned_end"))
		if err != nil {
			return nil, err
		}
		return changeShift(r, `UPDATE volunteer_shifts SET planned_start=$2,planned_end=$3,reminded_at=NULL,events=events||$4::jsonb
   WHERE id=$1 AND status='planned' AND planned_start>now()`, r.id, start, end, shiftEvent(uid, "Расписание смены изменилось."))
	}
	if s["status"] != "needs_review" && s["status"] != "completed" && s["status"] != "missed" {
		return nil, conflict()
	}
	if r.in["planned_start"] != nil || r.in["planned_end"] != nil {
		return nil, conflict()
	}
	if r.get("reason") == "" {
		return nil, invalid("reason")
	}
	start, e1 := timestamp(value("checked_in_at"))
	end, e2 := timestamp(value("checked_out_at"))
	if e1 != nil || e2 != nil || end.Before(start) || end.After(time.Now()) {
		return nil, invalid("checked_out_at")
	}
	result, err := changeShift(r, `UPDATE volunteer_shifts SET checked_in_at=$2,checked_out_at=$3,status='completed',reason=$4,
  revision=revision+1,balance_sync_status='pending',events=events||$5::jsonb WHERE id=$1 AND revision=$6`,
		r.id, start, end, r.get("reason"), shiftEvent(uid, "Администратор исправил время смены."), s["revision"])
	if err == nil {
		r.syncOne(r, result)
	}
	return result, err
}

func reviewShifts(ctx context.Context, a *app) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := a.review(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("не удалось обновить статусы смен")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *app) review(ctx context.Context) error {
	// После планового конца оставляем два часа на обычную отметку переработки.
	rows, err := a.db.Query(ctx, `SELECT id,user_id,CASE
  WHEN planned_end<=now() AND status='planned' THEN 'missed'
  WHEN planned_end+interval '2 hours'<=now() AND status='active' THEN 'needs_review'
  ELSE 'reminder' END AS action
  FROM volunteer_shifts WHERE
   (status='planned' AND (planned_end<=now() OR (reminded_at IS NULL AND planned_start BETWEEN now() AND now()+interval '1 hour')))
   OR (status='active' AND planned_end+interval '2 hours'<=now())`)
	if err != nil {
		return err
	}
	updates, err := pgx.CollectRows(rows, rowValues)
	if err != nil {
		return err
	}
	for _, u := range updates {
		var query, msg string
		switch u["action"] {
		case "missed":
			query = `UPDATE volunteer_shifts SET status='missed',revision=revision+1,balance_sync_status='pending',events=events||$2::jsonb
   WHERE id=$1 AND status='planned' AND planned_end<=now()`
			msg = "Смена пропущена. Плановые минуты учтены как недоработка."
		case "needs_review":
			query = `UPDATE volunteer_shifts SET status='needs_review',events=events||$2::jsonb WHERE id=$1 AND status='active'`
			msg = "Нет отметки ухода. Обратитесь к администратору."
		default:
			query = `UPDATE volunteer_shifts SET reminded_at=now(),events=events||$2::jsonb
   WHERE id=$1 AND status='planned' AND reminded_at IS NULL AND planned_start BETWEEN now() AND now()+interval '1 hour'`
			msg = "В течение часа начнётся ваша смена."
		}
		if _, err = a.db.Exec(ctx, query, u["id"], shiftEvent(text(u, "user_id"), msg)); err != nil {
			return err
		}
	}
	return nil
}
