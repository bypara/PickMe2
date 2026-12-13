package backend

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"time"
)

func init() {
	handle("UpdateMeetingRequest", "member", editMeeting)
	handle("CancelMeetingRequest", "member", editMeeting)
}

func editMeeting(r *request) (data, error) {
	m, err := meeting(r)
	if err != nil {
		return nil, err
	}
	from, to := text(m, "status"), r.get("status")
	when := r.get("scheduled_at")
	switch {
	case r.method == "CancelMeetingRequest":
		if from != "approved" && from != "pending" {
			return nil, conflict()
		}
		to = "cancelled"
	case to != "" || when != "":
		if !r.admin() {
			return nil, denied()
		}
		if when != "" && to == "" {
			to = "approved"
		}
		if !(from == "pending" && (to == "approved" || to == "rejected") || from == "approved" && (to == "completed" || to == "approved")) {
			return nil, conflict()
		}
		if to == "approved" {
			scheduled, err := timestamp(when)
			if err != nil || !scheduled.After(time.Now()) {
				return nil, invalid("scheduled_at")
			}
			if err = r.animal(text(m, "animal_id"), true); err != nil {
				return nil, err
			}
		} else if when != "" {
			return nil, invalid("scheduled_at")
		}
	default:
		if m["user_id"] != r.uid() {
			return nil, denied()
		}
		if from != "pending" {
			return nil, conflict()
		}
		if _, ok := r.in["preferred_at"]; ok {
			t, err := timestamp(r.get("preferred_at"))
			if err != nil || !t.After(time.Now()) {
				return nil, invalid("preferred_at")
			}
		}
		return r.one(`UPDATE meeting_requests SET comment=coalesce($2,comment),preferred_at=coalesce($3,preferred_at)
   WHERE id=$1 AND status='pending' RETURNING `+meetingFields, r.id, r.in["comment"], r.in["preferred_at"])
	}
	result, err := r.one(`UPDATE meeting_requests SET status=$2,scheduled_at=coalesce(nullif($3,'')::timestamptz,scheduled_at),events=events||$4::jsonb
  WHERE id=$1 AND status=$5 RETURNING `+meetingFields, r.id, to, when, meetingEvent(text(m, "user_id"), text(m, "animal_id"), to, when), from)
	if err != nil && rpc.Public(err).Status == 404 {
		return nil, conflict()
	}
	return result, err
}
