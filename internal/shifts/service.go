package shifts

import (
	"time"

	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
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
	return insertShift(r.Store(), uid, interval{Start: start, End: end}, shiftEvent(uid, "Вам назначена смена. Проверьте расписание."))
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
	return queryShifts(r.Store(), r.Get("from"), r.Get("to"), uid)
}

func cancelShift(r *service.Request) (rpc.Data, error) {
	s, err := getShift(r)
	if err != nil {
		return nil, err
	}
	_, err = cancelPlanned(r.Store(), r.ID, shiftEvent(service.Text(s, "user_id"), "Ваша смена отменена."))
	return nil, err
}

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
		s, err = checkIn(r.Store(), r.ID)
	} else {
		if s["status"] == "completed" {
			return s, nil
		}
		if s["status"] != "active" {
			return nil, service.Conflict()
		}
		// Начисление и его версия сохраняются до первого обращения к Balance.
		s, err = checkOut(r.Store(), r.ID, shiftEvent(r.UserID(), "Есть недоработка. Проверьте баланс времени."))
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
		syncOne(r, r.App, s)
	}
	return s, nil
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
		return reschedule(r.Store(), r.ID, interval{Start: start, End: end}, shiftEvent(uid, "Расписание смены изменилось."))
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
	result, err := correctAttendance(r.Store(), r.ID, r.Get("reason"), interval{Start: start, End: end}, s["revision"], shiftEvent(uid, "Администратор исправил время смены."))
	if err == nil {
		syncOne(r, r.App, result)
	}
	return result, err
}

func getShift(r *service.Request) (rpc.Data, error) {
	return findShift(r.Store(), r.ID, r.UserID(), r.Admin())
}

func getAttendanceNotices(r *service.Request) (rpc.Data, error) {
	return listNotices(r.Store(), r.UserID())
}
