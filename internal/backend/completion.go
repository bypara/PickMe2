package backend

func init() {
	handle("CompleteCareTask", "member", func(r *request) (data, error) {
		if _, err := task(r); err != nil {
			return nil, err
		}
		// Конкурирующие отметки не меняют первого исполнителя и время выполнения.
		return r.one(`UPDATE care_tasks SET completed_at=coalesce(completed_at,now()),
    completed_by=coalesce(completed_by,$2),updated_at=CASE WHEN completed_at IS NULL THEN now() ELSE updated_at END
    WHERE id=$1 AND deleted_at IS NULL RETURNING *`, r.id, r.uid())
	})
	handle("ReopenCareTask", "member", func(r *request) (data, error) {
		t, err := task(r)
		if err != nil {
			return nil, err
		}
		if t["completed_at"] == nil {
			return nil, nil
		}
		if t["completed_by"] != r.uid() && !r.admin() {
			return nil, denied()
		}
		return nil, r.exec(`UPDATE care_tasks SET completed_by=NULL,completed_at=NULL,updated_at=now()
    WHERE id=$1 AND deleted_at IS NULL AND (completed_by=$2 OR $3)`, r.id, r.uid(), r.admin())
	})
}
