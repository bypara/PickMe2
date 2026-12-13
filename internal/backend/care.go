package backend

func init() {
	handle("CreateCareTask", "member", func(r *request) (data, error) {
		if err := r.animal(r.id, false); err != nil {
			return nil, err
		}
		if !length(r.get("title"), 1, 200) {
			return nil, invalid("title")
		}
		return r.one("INSERT INTO care_tasks(animal_id,title,description,due_at,created_by) VALUES($1,$2,$3,$4,$5) RETURNING *", r.id, r.get("title"), r.in["description"], r.in["due_at"], r.uid())
	})
	handle("ListCareTasks", "member", func(r *request) (data, error) {
		if err := r.animal(r.id, false); err != nil {
			return nil, err
		}
		filter := ""
		switch r.get("completed") {
		case "true":
			filter = " AND completed_at IS NOT NULL"
		case "false":
			filter = " AND completed_at IS NULL"
		case "":
		default:
			return nil, invalid("completed")
		}
		return r.list("SELECT * FROM care_tasks WHERE animal_id=$1 AND deleted_at IS NULL"+filter, r.id)
	})
	handle("GetCareTask", "member", task)
	handle("UpdateCareTask", "member", func(r *request) (data, error) {
		if _, err := task(r); err != nil {
			return nil, err
		}
		if _, ok := r.in["title"]; ok && !length(r.get("title"), 1, 200) {
			return nil, invalid("title")
		}
		_, due := r.in["due_at"]
		return r.one(`UPDATE care_tasks SET title=coalesce($2,title),description=coalesce($3,description),
   due_at=CASE WHEN $4 THEN $5 ELSE due_at END,updated_at=now() WHERE id=$1 AND deleted_at IS NULL RETURNING *`,
			r.id, r.in["title"], r.in["description"], due, r.in["due_at"])
	})
	handle("DeleteCareTask", "member", func(r *request) (data, error) {
		t, err := task(r)
		if err != nil {
			return nil, err
		}
		if t["created_by"] != r.uid() && !r.admin() {
			return nil, denied()
		}
		return nil, r.exec("UPDATE care_tasks SET deleted_at=now() WHERE id=$1", r.id)
	})
}
func task(r *request) (data, error) {
	t, err := r.one("SELECT * FROM care_tasks WHERE id=$1 AND deleted_at IS NULL", r.id)
	if err != nil {
		return nil, err
	}
	return t, r.animal(text(t, "animal_id"), false)
}
