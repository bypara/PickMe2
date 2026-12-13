package care

import (
	"github.com/bypara/PickMe2/internal/animalclient"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func createCareTask(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	if !service.Length(r.Get("title"), 1, 200) {
		return nil, service.Invalid("title")
	}
	return r.One("INSERT INTO care_tasks(animal_id,title,description,due_at,created_by) VALUES($1,$2,$3,$4,$5) RETURNING *", r.ID, r.Get("title"), r.Input["description"], r.Input["due_at"], r.UserID())
}

func listCareTasks(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	filter := ""
	switch r.Get("completed") {
	case "true":
		filter = " AND completed_at IS NOT NULL"
	case "false":
		filter = " AND completed_at IS NULL"
	case "":
	default:
		return nil, service.Invalid("completed")
	}
	return r.List("SELECT * FROM care_tasks WHERE animal_id=$1 AND deleted_at IS NULL"+filter, r.ID)
}

func updateCareTask(r *service.Request) (rpc.Data, error) {
	if _, err := task(r); err != nil {
		return nil, err
	}
	if _, ok := r.Input["title"]; ok && !service.Length(r.Get("title"), 1, 200) {
		return nil, service.Invalid("title")
	}
	_, due := r.Input["due_at"]
	return r.One(`UPDATE care_tasks SET title=coalesce($2,title),description=coalesce($3,description),
   due_at=CASE WHEN $4 THEN $5 ELSE due_at END,updated_at=now() WHERE id=$1 AND deleted_at IS NULL RETURNING *`,
		r.ID, r.Input["title"], r.Input["description"], due, r.Input["due_at"])
}

func deleteCareTask(r *service.Request) (rpc.Data, error) {
	t, err := task(r)
	if err != nil {
		return nil, err
	}
	if t["created_by"] != r.UserID() && !r.Admin() {
		return nil, service.Denied()
	}
	return nil, r.Exec("UPDATE care_tasks SET deleted_at=now() WHERE id=$1", r.ID)
}

func task(r *service.Request) (rpc.Data, error) {
	t, err := r.One("SELECT * FROM care_tasks WHERE id=$1 AND deleted_at IS NULL", r.ID)
	if err != nil {
		return nil, err
	}
	return t, animalclient.Check(r, service.Text(t, "animal_id"), false)
}

func completeCareTask(r *service.Request) (rpc.Data, error) {
	if _, err := task(r); err != nil {
		return nil, err
	}
	// Конкурирующие отметки не меняют первого исполнителя и время выполнения.
	return r.One(`UPDATE care_tasks SET completed_at=coalesce(completed_at,now()),
    completed_by=coalesce(completed_by,$2),updated_at=CASE WHEN completed_at IS NULL THEN now() ELSE updated_at END
    WHERE id=$1 AND deleted_at IS NULL RETURNING *`, r.ID, r.UserID())
}

func reopenCareTask(r *service.Request) (rpc.Data, error) {
	t, err := task(r)
	if err != nil {
		return nil, err
	}
	if t["completed_at"] == nil {
		return nil, nil
	}
	if t["completed_by"] != r.UserID() && !r.Admin() {
		return nil, service.Denied()
	}
	return nil, r.Exec(`UPDATE care_tasks SET completed_by=NULL,completed_at=NULL,updated_at=now()
    WHERE id=$1 AND deleted_at IS NULL AND (completed_by=$2 OR $3)`, r.ID, r.UserID(), r.Admin())
}
