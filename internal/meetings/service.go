package meetings

import (
	"time"

	"github.com/bypara/PickMe2/internal/animalclient"
	"github.com/bypara/PickMe2/internal/outbox"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func createMeetingRequest(r *service.Request) (rpc.Data, error) {
	preferred, err := service.Timestamp(r.Get("preferred_at"))
	if err != nil || !preferred.After(time.Now()) {
		return nil, service.Invalid("preferred_at")
	}
	if err = animalclient.Check(r, r.ID, true); err != nil {
		return nil, err
	}
	return r.One(`INSERT INTO meeting_requests(user_id,animal_id,preferred_at,comment,events)
   VALUES($1,$2,$3,$4,$5) RETURNING `+meetingFields, r.UserID(), r.ID, preferred, r.Get("comment"), meetingEvent(r.UserID(), r.ID, "pending", ""))
}

func listMeetingRequests(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+meetingFields+` FROM meeting_requests WHERE (user_id=$1 OR $2)
    AND ($3='' OR status=$3) AND ($4='' OR animal_id=nullif($4,'')::bigint)`, r.UserID(), r.Admin(), r.Get("status"), r.Get("animal_id"))
}

const meetingFields = "id,user_id,animal_id,preferred_at,scheduled_at,comment,status,created_at"

func meeting(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+meetingFields+" FROM meeting_requests WHERE id=$1 AND (user_id=$2 OR $3)", r.ID, r.UserID(), r.Admin())
}
func meetingEvent(uid, id, status, when string) []rpc.Data {
	label := map[string]string{"pending": "принята к рассмотрению", "approved": "одобрена", "completed": "завершена", "cancelled": "отменена", "rejected": "отклонена"}[status]
	message := "Заявка на знакомство с питомцем № " + id + " " + label + "."
	if when != "" {
		message += " Время встречи (ISO 8601) — " + when
	}
	return outbox.Event(uid, "meeting_status_changed", "Знакомство с питомцем", message, "")
}

func editMeeting(r *service.Request) (rpc.Data, error) {
	m, err := meeting(r)
	if err != nil {
		return nil, err
	}
	from, to := service.Text(m, "status"), r.Get("status")
	when := r.Get("scheduled_at")
	switch {
	case r.Method == "CancelMeetingRequest":
		if from != "approved" && from != "pending" {
			return nil, service.Conflict()
		}
		to = "cancelled"
	case to != "" || when != "":
		if !r.Admin() {
			return nil, service.Denied()
		}
		if when != "" && to == "" {
			to = "approved"
		}
		if !(from == "pending" && (to == "approved" || to == "rejected") || from == "approved" && (to == "completed" || to == "approved")) {
			return nil, service.Conflict()
		}
		if to == "approved" {
			scheduled, err := service.Timestamp(when)
			if err != nil || !scheduled.After(time.Now()) {
				return nil, service.Invalid("scheduled_at")
			}
			if err = animalclient.Check(r, service.Text(m, "animal_id"), true); err != nil {
				return nil, err
			}
		} else if when != "" {
			return nil, service.Invalid("scheduled_at")
		}
	default:
		if m["user_id"] != r.UserID() {
			return nil, service.Denied()
		}
		if from != "pending" {
			return nil, service.Conflict()
		}
		if _, ok := r.Input["preferred_at"]; ok {
			t, err := service.Timestamp(r.Get("preferred_at"))
			if err != nil || !t.After(time.Now()) {
				return nil, service.Invalid("preferred_at")
			}
		}
		return r.One(`UPDATE meeting_requests SET comment=coalesce($2,comment),preferred_at=coalesce($3,preferred_at)
   WHERE id=$1 AND status='pending' RETURNING `+meetingFields, r.ID, r.Input["comment"], r.Input["preferred_at"])
	}
	result, err := r.One(`UPDATE meeting_requests SET status=$2,scheduled_at=coalesce(nullif($3,'')::timestamptz,scheduled_at),events=events||$4::jsonb
  WHERE id=$1 AND status=$5 RETURNING `+meetingFields, r.ID, to, when, meetingEvent(service.Text(m, "user_id"), service.Text(m, "animal_id"), to, when), from)
	if err != nil && rpc.Public(err).Status == 404 {
		return nil, service.Conflict()
	}
	return result, err
}
