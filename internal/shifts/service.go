package shifts

import (
	"context"
	"log/slog"
	"time"

	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
)

func createShift(r *service.Request) (rpc.Data, error) {
	uid := r.Get("user_id")
	u, err := r.Call("users", "GetAccessContext", uid, nil)
	if err != nil {
		return nil, err
	}
	if u["active"] != true || u["role"] != "volunteer" || u["email_verified_at"] == nil {
		return nil, service.Invalid("user_id")
	}
	start, end, err := planned(r.Get("planned_start"), r.Get("planned_end"))
	if err != nil {
		return nil, err
	}
	return r.One("INSERT INTO volunteer_shifts(user_id,planned_start,planned_end,events) VALUES($1,$2,$3,$4) RETURNING "+shiftFields, uid, start, end, shiftEvent(uid, "Вам назначена смена. Проверьте расписание."))
}

func listShifts(r *service.Request) (rpc.Data, error) {
	uid := r.Get("user_id")
	if !r.Admin() {
		if uid != "" && uid != r.UserID() {
			return nil, service.Denied()
		}
		uid = r.UserID()
	}
	for _, field := range []string{"from", "to"} {
		if s := r.Get(field); s != "" {
			if _, err := service.Timestamp(s); err != nil {
				return nil, service.Invalid(field)
			}
		}
	}
	return r.List("SELECT "+shiftFields+` FROM volunteer_shifts WHERE ($1='' OR user_id=nullif($1,'')::bigint)
   AND ($2='' OR planned_end>nullif($2,'')::timestamptz)
   AND ($3='' OR planned_start<nullif($3,'')::timestamptz)`, uid, r.Get("from"), r.Get("to"))
}

func cancelShift(r *service.Request) (rpc.Data, error) {
	s, err := getShift(r)
	if err != nil {
		return nil, err
	}
	_, err = changeShift(r, `UPDATE volunteer_shifts SET status='cancelled',events=events||$2::jsonb
    WHERE id=$1 AND status='planned' AND planned_start>now()`, r.ID, shiftEvent(service.Text(s, "user_id"), "Ваша смена отменена."))
	return nil, err
}

const shiftFields = `id,user_id,planned_start,planned_end,checked_in_at,checked_out_at,status,reason,revision,balance_sync_status,
 floor(extract(epoch from planned_end-planned_start)/60)::int AS planned_minutes,
 coalesce(floor(extract(epoch from checked_out_at-checked_in_at)/60),0)::int AS worked_minutes`

func shiftEvent(uid, body string) []rpc.Data {
	return outbox.Event(uid, "shift_reminder", "Смены в приюте", body, "")
}

func planned(start, end string) (time.Time, time.Time, error) {
	a, e1 := service.Timestamp(start)
	b, e2 := service.Timestamp(end)
	if e1 != nil || !a.After(time.Now()) {
		return a, b, service.Invalid("planned_start")
	}
	if e2 != nil || b.Sub(a) < time.Minute {
		return a, b, service.Invalid("planned_end")
	}
	return a, b, nil
}

func getShift(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+shiftFields+" FROM volunteer_shifts WHERE id=$1 AND (user_id=$2 OR $3)", r.ID, r.UserID(), r.Admin())
}
func changeShift(r *service.Request, sql string, args ...any) (rpc.Data, error) {
	result, err := r.One(sql+" RETURNING "+shiftFields, args...)
	if err != nil && rpc.Public(err).Status == 404 {
		return nil, service.Conflict()
	}
	return result, err
}

func getAttendanceNotices(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+shiftFields+` FROM volunteer_shifts WHERE user_id=$1 AND
    (status IN ('missed','needs_review') OR (status='completed' AND
     floor(extract(epoch from checked_out_at-checked_in_at)/60)<floor(extract(epoch from planned_end-planned_start)/60)))`, r.UserID())
}

func attend(r *service.Request) (rpc.Data, error) {
	s, err := getShift(r)
	if err != nil {
		return nil, err
	}
	if s["user_id"] != r.UserID() {
		return nil, service.Denied()
	}
	if r.Method == "CheckIn" {
		if s["checked_in_at"] != nil {
			return s, nil
		}
		s, err = changeShift(r, `UPDATE volunteer_shifts SET checked_in_at=coalesce(checked_in_at,now()),status='active'
   WHERE id=$1 AND status IN ('planned','active') AND planned_end>now()`, r.ID)
	} else {
		if s["status"] == "completed" {
			return s, nil
		}
		if s["status"] != "active" {
			return nil, service.Conflict()
		}
		// Начисление и его версия сохраняются до первого обращения к Balance.
		s, err = changeShift(r, `UPDATE volunteer_shifts SET checked_out_at=now(),status='completed',
   revision=revision+1,balance_sync_status='pending',
   events=CASE WHEN floor(extract(epoch from now()-checked_in_at)/60)<floor(extract(epoch from planned_end-planned_start)/60)
   THEN events||$2::jsonb ELSE events END WHERE id=$1 AND status='active'`, r.ID, shiftEvent(r.UserID(), "Есть недоработка. Проверьте баланс времени."))
	}
	if err != nil {
		// Два одновременных запроса могут прочитать старое состояние до UPDATE.
		latest, lookup := getShift(r)
		if lookup == nil && (latest["status"] == "completed" || r.Method == "CheckIn" && latest["checked_in_at"] != nil) {
			return latest, nil
		}
		return nil, err
	}
	if s["status"] == "completed" {
		syncOne(r.App, r, s)
	}
	return s, nil
}

func syncOne(a *service.App, ctx context.Context, s rpc.Data) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reason := service.Text(s, "reason")
	if reason == "" {
		reason = service.Text(s, "status")
	}
	_, err := a.Peers.Call(ctx, "balance", "RecordShiftResult", service.Text(s, "id"), rpc.Data{
		"user_id": s["user_id"], "delta": service.Number(s, "worked_minutes") - service.Number(s, "planned_minutes"),
		"revision": s["revision"], "reason": reason,
	}, nil)
	if err != nil {
		return
	}
	result, err := a.DB.Exec(ctx, "UPDATE volunteer_shifts SET balance_sync_status='synced' WHERE id=$1 AND revision=$2", s["id"], s["revision"])
	if err == nil && result.RowsAffected() == 1 {
		s["balance_sync_status"] = "synced"
	}
}

func syncShifts(ctx context.Context, a *service.App) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		rows, err := a.DB.Query(ctx, "SELECT "+shiftFields+" FROM volunteer_shifts WHERE balance_sync_status='pending' ORDER BY id LIMIT 100")
		if err != nil {
			continue
		}
		items, err := pgx.CollectRows(rows, service.RowValues)
		if err != nil {
			continue
		}
		for _, s := range items {
			syncOne(a, ctx, s)
		}
	}
}

func updateShift(r *service.Request) (rpc.Data, error) {
	s, err := getShift(r)
	if err != nil {
		return nil, err
	}
	uid := service.Text(s, "user_id")
	value := func(k string) string {
		if _, ok := r.Input[k]; ok {
			return r.Get(k)
		}
		return service.Text(s, k)
	}
	if s["status"] == "planned" {
		if r.Input["checked_in_at"] != nil || r.Input["checked_out_at"] != nil {
			return nil, service.Conflict()
		}
		start, end, err := planned(value("planned_start"), value("planned_end"))
		if err != nil {
			return nil, err
		}
		return changeShift(r, `UPDATE volunteer_shifts SET planned_start=$2,planned_end=$3,reminded_at=NULL,events=events||$4::jsonb
   WHERE id=$1 AND status='planned' AND planned_start>now()`, r.ID, start, end, shiftEvent(uid, "Расписание смены изменилось."))
	}
	if s["status"] != "needs_review" && s["status"] != "completed" && s["status"] != "missed" {
		return nil, service.Conflict()
	}
	if r.Input["planned_start"] != nil || r.Input["planned_end"] != nil {
		return nil, service.Conflict()
	}
	if r.Get("reason") == "" {
		return nil, service.Invalid("reason")
	}
	start, e1 := service.Timestamp(value("checked_in_at"))
	end, e2 := service.Timestamp(value("checked_out_at"))
	if e1 != nil || e2 != nil || end.Before(start) || end.After(time.Now()) {
		return nil, service.Invalid("checked_out_at")
	}
	result, err := changeShift(r, `UPDATE volunteer_shifts SET checked_in_at=$2,checked_out_at=$3,status='completed',reason=$4,
  revision=revision+1,balance_sync_status='pending',events=events||$5::jsonb WHERE id=$1 AND revision=$6`,
		r.ID, start, end, r.Get("reason"), shiftEvent(uid, "Администратор исправил время смены."), s["revision"])
	if err == nil {
		syncOne(r.App, r, result)
	}
	return result, err
}

func reviewShifts(ctx context.Context, a *service.App) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := review(a, ctx); err != nil && ctx.Err() == nil {
			slog.Warn("не удалось обновить статусы смен")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func review(a *service.App, ctx context.Context) error {
	// После планового конца оставляем два часа на обычную отметку переработки.
	rows, err := a.DB.Query(ctx, `SELECT id,user_id,CASE
  WHEN planned_end<=now() AND status='planned' THEN 'missed'
  WHEN planned_end+interval '2 hours'<=now() AND status='active' THEN 'needs_review'
  ELSE 'reminder' END AS action
  FROM volunteer_shifts WHERE
   (status='planned' AND (planned_end<=now() OR (reminded_at IS NULL AND planned_start BETWEEN now() AND now()+interval '1 hour')))
   OR (status='active' AND planned_end+interval '2 hours'<=now())`)
	if err != nil {
		return err
	}
	updates, err := pgx.CollectRows(rows, service.RowValues)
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
		if _, err = a.DB.Exec(ctx, query, u["id"], shiftEvent(service.Text(u, "user_id"), msg)); err != nil {
			return err
		}
	}
	return nil
}
