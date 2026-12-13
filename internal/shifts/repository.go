package shifts

import (
	"context"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const shiftFields = `id,user_id,planned_start,planned_end,checked_in_at,checked_out_at,status,reason,revision,balance_sync_status,
 floor(extract(epoch from planned_end-planned_start)/60)::int AS planned_minutes,
 coalesce(floor(extract(epoch from checked_out_at-checked_in_at)/60),0)::int AS worked_minutes`

func findShift(db service.Store, id, actorID string, admin bool) (rpc.Data, error) {
	return db.One("SELECT "+shiftFields+" FROM volunteer_shifts WHERE id=$1 AND (user_id=$2 OR $3)", id, actorID, admin)
}

func changeShift(db service.Store, sql string, args ...any) (rpc.Data, error) {
	result, err := db.One(sql+" RETURNING "+shiftFields, args...)
	if err != nil && rpc.Public(err).Status == 404 {
		return nil, service.Conflict()
	}
	return result, err
}

func listNotices(db service.Store, actorID string) (rpc.Data, error) {
	return db.List("SELECT "+shiftFields+` FROM volunteer_shifts WHERE user_id=$1 AND
    (status IN ('missed','needs_review') OR (status='completed' AND
     floor(extract(epoch from checked_out_at-checked_in_at)/60)<floor(extract(epoch from planned_end-planned_start)/60)))`, actorID)
}

func insertShift(db service.Store, uid string, period interval, events []rpc.Data) (rpc.Data, error) {
	return db.One("INSERT INTO volunteer_shifts(user_id,planned_start,planned_end,events) VALUES($1,$2,$3,$4) RETURNING "+shiftFields, uid, period.Start, period.End, events)
}

func queryShifts(db service.Store, fromTime, toTime, uid string) (rpc.Data, error) {
	return db.List("SELECT "+shiftFields+` FROM volunteer_shifts WHERE ($1='' OR user_id=nullif($1,'')::bigint)
   AND ($2='' OR planned_end>nullif($2,'')::timestamptz)
   AND ($3='' OR planned_start<nullif($3,'')::timestamptz)`, uid, fromTime, toTime)
}

func cancelPlanned(db service.Store, id string, events []rpc.Data) (rpc.Data, error) {
	return changeShift(db, `UPDATE volunteer_shifts SET status='cancelled',events=events||$2::jsonb
    WHERE id=$1 AND status='planned' AND planned_start>now()`, id, events)
}

func checkIn(db service.Store, id string) (rpc.Data, error) {
	return changeShift(db, `UPDATE volunteer_shifts SET checked_in_at=coalesce(checked_in_at,now()),status='active'
   WHERE id=$1 AND status IN ('planned','active') AND planned_end>now()`, id)
}

func checkOut(db service.Store, id string, events []rpc.Data) (rpc.Data, error) {
	return changeShift(db, `UPDATE volunteer_shifts SET checked_out_at=now(),status='completed',
   revision=revision+1,balance_sync_status='pending',
   events=CASE WHEN floor(extract(epoch from now()-checked_in_at)/60)<floor(extract(epoch from planned_end-planned_start)/60)
   THEN events||$2::jsonb ELSE events END WHERE id=$1 AND status='active'`, id, events)
}

func reschedule(db service.Store, id string, period interval, events []rpc.Data) (rpc.Data, error) {
	return changeShift(db, `UPDATE volunteer_shifts SET planned_start=$2,planned_end=$3,reminded_at=NULL,events=events||$4::jsonb
   WHERE id=$1 AND status='planned' AND planned_start>now()`, id, period.Start, period.End, events)
}

func correctAttendance(db service.Store, id, reason string, period interval, revision any, events []rpc.Data) (rpc.Data, error) {
	return changeShift(db, `UPDATE volunteer_shifts SET checked_in_at=$2,checked_out_at=$3,status='completed',reason=$4,
  revision=revision+1,balance_sync_status='pending',events=events||$5::jsonb WHERE id=$1 AND revision=$6`,
		id, period.Start, period.End, reason, events, revision)
}

func markSynced(ctx context.Context, pool *pgxpool.Pool, s rpc.Data) bool {
	result, err := pool.Exec(ctx, "UPDATE volunteer_shifts SET balance_sync_status='synced' WHERE id=$1 AND revision=$2", s["id"], s["revision"])
	return err == nil && result.RowsAffected() == 1
}

func pendingShifts(ctx context.Context, pool *pgxpool.Pool) ([]rpc.Data, error) {
	rows, err := pool.Query(ctx, "SELECT "+shiftFields+" FROM volunteer_shifts WHERE balance_sync_status='pending' ORDER BY id LIMIT 100")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, service.RowValues)
}

func dueShifts(ctx context.Context, pool *pgxpool.Pool) ([]rpc.Data, error) {
	// После планового конца оставляем два часа на обычную отметку переработки.
	rows, err := pool.Query(ctx, `SELECT id,user_id,CASE
  WHEN planned_end<=now() AND status='planned' THEN 'missed'
  WHEN planned_end+interval '2 hours'<=now() AND status='active' THEN 'needs_review'
  ELSE 'reminder' END AS action
  FROM volunteer_shifts WHERE
   (status='planned' AND (planned_end<=now() OR (reminded_at IS NULL AND planned_start BETWEEN now() AND now()+interval '1 hour')))
   OR (status='active' AND planned_end+interval '2 hours'<=now())`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, service.RowValues)
}

func applyReview(ctx context.Context, pool *pgxpool.Pool, u rpc.Data, events []rpc.Data) error {
	var query string
	switch u["action"] {
	case "missed":
		query = `UPDATE volunteer_shifts SET status='missed',revision=revision+1,balance_sync_status='pending',events=events||$2::jsonb
   WHERE id=$1 AND status='planned' AND planned_end<=now()`
	case "needs_review":
		query = `UPDATE volunteer_shifts SET status='needs_review',events=events||$2::jsonb WHERE id=$1 AND status='active'`
	default:
		query = `UPDATE volunteer_shifts SET reminded_at=now(),events=events||$2::jsonb
   WHERE id=$1 AND status='planned' AND reminded_at IS NULL AND planned_start BETWEEN now() AND now()+interval '1 hour'`
	}
	_, err := pool.Exec(ctx, query, u["id"], events)
	return err
}
