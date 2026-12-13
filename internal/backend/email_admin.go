package backend

func init() {
	handle("ListEmailMessages", "admin", func(r *request) (data, error) {
		return r.list(`SELECT id,template,status,attempts,created_at,expires_at,sent_at,last_error,next_attempt_at
  FROM email_messages WHERE ($1='' OR status=$1)`, r.get("status"))
	})
	handle("RetryEmail", "admin", func(r *request) (data, error) {
		m, err := r.one(`UPDATE email_messages SET status='pending',next_attempt_at=now()
    WHERE id=$1 AND status='failed' AND expires_at>now() RETURNING id,status`, r.id)
		if err != nil && m == nil {
			if _, lookup := r.one("SELECT id FROM email_messages WHERE id=$1", r.id); lookup != nil {
				return nil, lookup
			}
			return nil, conflict()
		}
		return m, err
	})
}
