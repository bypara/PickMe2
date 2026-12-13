package backend

import "time"

const meetingFields = "id,user_id,animal_id,preferred_at,scheduled_at,comment,status,created_at"

func init() {
	handle("CreateMeetingRequest", "member", func(r *request) (data, error) {
		preferred, err := timestamp(r.get("preferred_at"))
		if err != nil || !preferred.After(time.Now()) {
			return nil, invalid("preferred_at")
		}
		if err = r.animal(r.id, true); err != nil {
			return nil, err
		}
		return r.one(`INSERT INTO meeting_requests(user_id,animal_id,preferred_at,comment,events)
   VALUES($1,$2,$3,$4,$5) RETURNING `+meetingFields, r.uid(), r.id, preferred, r.get("comment"), meetingEvent(r.uid(), r.id, "pending", ""))
	})
	handle("GetMeetingRequest", "member", meeting)
	handle("ListMeetingRequests", "member", func(r *request) (data, error) {
		return r.list("SELECT "+meetingFields+` FROM meeting_requests WHERE (user_id=$1 OR $2)
    AND ($3='' OR status=$3) AND ($4='' OR animal_id=nullif($4,'')::bigint)`, r.uid(), r.admin(), r.get("status"), r.get("animal_id"))
	})
}

func meeting(r *request) (data, error) {
	return r.one("SELECT "+meetingFields+" FROM meeting_requests WHERE id=$1 AND (user_id=$2 OR $3)", r.id, r.uid(), r.admin())
}
func meetingEvent(uid, id, status, when string) []data {
	label := map[string]string{"pending": "принята к рассмотрению", "approved": "одобрена", "completed": "завершена", "cancelled": "отменена", "rejected": "отклонена"}[status]
	message := "Заявка на знакомство с питомцем № " + id + " " + label + "."
	if when != "" {
		message += " Время встречи (ISO 8601) — " + when
	}
	return event(uid, "meeting_status_changed", "Знакомство с питомцем", message, "")
}
