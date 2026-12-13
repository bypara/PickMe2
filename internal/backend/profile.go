package backend

func init() {
	handle("GetUser", "member", func(r *request) (data, error) {
		if r.id == "" {
			r.id = r.uid()
		}
		if r.id != r.uid() && !r.admin() {
			return nil, denied()
		}
		return r.one("SELECT "+publicUser+" FROM users WHERE id=$1", r.id)
	})
	handle("ListUsers", "admin", func(r *request) (data, error) {
		return r.list("SELECT "+publicUser+" FROM users WHERE ($1='' OR role=$1)", r.get("role"))
	})
	handle("UpdateUser", "member", updateUser)
	handle("DeactivateUser", "admin", func(r *request) (data, error) {
		if r.uid() == r.id {
			return nil, conflict()
		}
		return nil, r.exec("UPDATE users SET active=false WHERE id=$1", r.id)
	})
}

func updateUser(r *request) (data, error) {
	if _, ok := r.in["role"]; ok {
		if !r.admin() {
			return nil, denied()
		}
		if r.uid() == r.id || len(r.in) != 1 {
			return nil, conflict()
		}
		return r.one("UPDATE users SET role=$2 WHERE id=$1 RETURNING "+publicUser, r.id, r.get("role"))
	}
	if r.uid() != r.id {
		return nil, denied()
	}
	if _, ok := r.in["full_name"]; ok && !length(r.get("full_name"), 2, 100) {
		return nil, invalid("full_name")
	}
	return r.one("UPDATE users SET full_name=coalesce(nullif($2,''),full_name),email_reminders=coalesce($3,email_reminders) WHERE id=$1 RETURNING "+publicUser, r.id, r.get("full_name"), r.in["email_reminders"])
}
