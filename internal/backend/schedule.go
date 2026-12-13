package backend

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"time"
)

const shiftFields = `id,user_id,planned_start,planned_end,checked_in_at,checked_out_at,status,reason,revision,balance_sync_status,
 floor(extract(epoch from planned_end-planned_start)/60)::int AS planned_minutes,
 coalesce(floor(extract(epoch from checked_out_at-checked_in_at)/60),0)::int AS worked_minutes`

func shiftEvent(uid, body string) []data {
	return event(uid, "shift_reminder", "Смены в приюте", body, "")
}

func init() {
	handle("CreateShift", "admin", func(r *request) (data, error) {
		uid := r.get("user_id")
		u, err := r.call("users", "GetAccessContext", uid, nil)
		if err != nil {
			return nil, err
		}
		if u["active"] != true || u["role"] != "volunteer" || u["email_verified_at"] == nil {
			return nil, invalid("user_id")
		}
		start, end, err := planned(r.get("planned_start"), r.get("planned_end"))
		if err != nil {
			return nil, err
		}
		return r.one("INSERT INTO volunteer_shifts(user_id,planned_start,planned_end,events) VALUES($1,$2,$3,$4) RETURNING "+shiftFields, uid, start, end, shiftEvent(uid, "Вам назначена смена. Проверьте расписание."))
	})
	handle("GetShift", "member", getShift)
	handle("ListShifts", "member", func(r *request) (data, error) {
		uid := r.get("user_id")
		if !r.admin() {
			if uid != "" && uid != r.uid() {
				return nil, denied()
			}
			uid = r.uid()
		}
		for _, field := range []string{"from", "to"} {
			if s := r.get(field); s != "" {
				if _, err := timestamp(s); err != nil {
					return nil, invalid(field)
				}
			}
		}
		return r.list("SELECT "+shiftFields+` FROM volunteer_shifts WHERE ($1='' OR user_id=nullif($1,'')::bigint)
   AND ($2='' OR planned_end>nullif($2,'')::timestamptz)
   AND ($3='' OR planned_start<nullif($3,'')::timestamptz)`, uid, r.get("from"), r.get("to"))
	})
	handle("CancelShift", "admin", func(r *request) (data, error) {
		s, err := getShift(r)
		if err != nil {
			return nil, err
		}
		_, err = changeShift(r, `UPDATE volunteer_shifts SET status='cancelled',events=events||$2::jsonb
    WHERE id=$1 AND status='planned' AND planned_start>now()`, r.id, shiftEvent(text(s, "user_id"), "Ваша смена отменена."))
		return nil, err
	})
}

func planned(start, end string) (time.Time, time.Time, error) {
	a, e1 := timestamp(start)
	b, e2 := timestamp(end)
	if e1 != nil || !a.After(time.Now()) {
		return a, b, invalid("planned_start")
	}
	if e2 != nil || b.Sub(a) < time.Minute {
		return a, b, invalid("planned_end")
	}
	return a, b, nil
}

func getShift(r *request) (data, error) {
	return r.one("SELECT "+shiftFields+" FROM volunteer_shifts WHERE id=$1 AND (user_id=$2 OR $3)", r.id, r.uid(), r.admin())
}
func changeShift(r *request, sql string, args ...any) (data, error) {
	result, err := r.one(sql+" RETURNING "+shiftFields, args...)
	if err != nil && rpc.Public(err).Status == 404 {
		return nil, conflict()
	}
	return result, err
}
