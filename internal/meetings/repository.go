package meetings

import (
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const meetingFields = "id,user_id,animal_id,preferred_at,scheduled_at,comment,status,created_at"

func findMeeting(db service.Store, id, actorID string, admin bool) (rpc.Data, error) {
	return db.One("SELECT "+meetingFields+" FROM meeting_requests WHERE id=$1 AND (user_id=$2 OR $3)", id, actorID, admin)
}

func findMeetings(db service.Store, actorID string, admin bool, status, animalID string) (rpc.Data, error) {
	return db.List("SELECT "+meetingFields+` FROM meeting_requests WHERE (user_id=$1 OR $2)
    AND ($3='' OR status=$3) AND ($4='' OR animal_id=nullif($4,'')::bigint)`, actorID, admin, status, animalID)
}

func insertMeeting(db service.Store, id, actorID, comment string, preferred time.Time, events []rpc.Data) (rpc.Data, error) {
	return db.One(`INSERT INTO meeting_requests(user_id,animal_id,preferred_at,comment,events)
   VALUES($1,$2,$3,$4,$5) RETURNING `+meetingFields, actorID, id, preferred, comment, events)
}

func updatePreferences(db service.Store, id string, comment any, preferredAt any) (rpc.Data, error) {
	return db.One(`UPDATE meeting_requests SET comment=coalesce($2,comment),preferred_at=coalesce($3,preferred_at)
   WHERE id=$1 AND status='pending' RETURNING `+meetingFields, id, comment, preferredAt)
}

func transition(db service.Store, id string, change statusChange, events []rpc.Data) (rpc.Data, error) {
	return db.One(`UPDATE meeting_requests SET status=$2,scheduled_at=coalesce(nullif($3,'')::timestamptz,scheduled_at),events=events||$4::jsonb
  WHERE id=$1 AND status=$5 RETURNING `+meetingFields, id, change.To, change.ScheduledAt, events, change.From)
}
