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
	return insertMeeting(r.Store(), r.ID, r.UserID(), r.Get("comment"), preferred, meetingEvent(r.UserID(), r.ID, "pending", ""))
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
		if !canReview(from, to) {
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
		return updatePreferences(r.Store(), r.ID, r.Input["comment"], r.Input["preferred_at"])
	}
	change := statusChange{From: from, To: to, ScheduledAt: when}
	result, err := transition(r.Store(), r.ID, change, meetingEvent(service.Text(m, "user_id"), service.Text(m, "animal_id"), to, when))
	if err != nil && rpc.Public(err).Status == 404 {
		return nil, service.Conflict()
	}
	return result, err
}

func meeting(r *service.Request) (rpc.Data, error) {
	return findMeeting(r.Store(), r.ID, r.UserID(), r.Admin())
}

func listMeetingRequests(r *service.Request) (rpc.Data, error) {
	return findMeetings(r.Store(), r.UserID(), r.Admin(), r.Get("status"), r.Get("animal_id"))
}
