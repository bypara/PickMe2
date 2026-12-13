package meetings

import (
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const meetingFields = "id,user_id,animal_id,preferred_at,scheduled_at,comment,status,created_at"

func meeting(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+meetingFields+" FROM meeting_requests WHERE id=$1 AND (user_id=$2 OR $3)", r.ID, r.UserID(), r.Admin())
}

func listMeetingRequests(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+meetingFields+` FROM meeting_requests WHERE (user_id=$1 OR $2)
    AND ($3='' OR status=$3) AND ($4='' OR animal_id=nullif($4,'')::bigint)`, r.UserID(), r.Admin(), r.Get("status"), r.Get("animal_id"))
}

func insertMeeting(r *service.Request, preferred time.Time, events []rpc.Data) (rpc.Data, error) {
	return r.One(`INSERT INTO meeting_requests(user_id,animal_id,preferred_at,comment,events)
   VALUES($1,$2,$3,$4,$5) RETURNING `+meetingFields, r.UserID(), r.ID, preferred, r.Get("comment"), events)
}

func updatePreferences(r *service.Request) (rpc.Data, error) {
	return r.One(`UPDATE meeting_requests SET comment=coalesce($2,comment),preferred_at=coalesce($3,preferred_at)
   WHERE id=$1 AND status='pending' RETURNING `+meetingFields, r.ID, r.Input["comment"], r.Input["preferred_at"])
}

func transition(r *service.Request, change statusChange, events []rpc.Data) (rpc.Data, error) {
	return r.One(`UPDATE meeting_requests SET status=$2,scheduled_at=coalesce(nullif($3,'')::timestamptz,scheduled_at),events=events||$4::jsonb
  WHERE id=$1 AND status=$5 RETURNING `+meetingFields, r.ID, change.To, change.ScheduledAt, events, change.From)
}
