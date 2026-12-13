package care

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func insertTask(r *service.Request) (rpc.Data, error) {
	return r.One("INSERT INTO care_tasks(animal_id,title,description,due_at,created_by) VALUES($1,$2,$3,$4,$5) RETURNING *", r.ID, r.Get("title"), r.Input["description"], r.Input["due_at"], r.UserID())
}

func findTask(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT * FROM care_tasks WHERE id=$1 AND deleted_at IS NULL", r.ID)
}

func hideTask(r *service.Request) error {
	return r.Exec("UPDATE care_tasks SET deleted_at=now() WHERE id=$1", r.ID)
}

func markComplete(r *service.Request) (rpc.Data, error) {
	return r.One(`UPDATE care_tasks SET completed_at=coalesce(completed_at,now()),
    completed_by=coalesce(completed_by,$2),updated_at=CASE WHEN completed_at IS NULL THEN now() ELSE updated_at END
    WHERE id=$1 AND deleted_at IS NULL RETURNING *`, r.ID, r.UserID())
}

func clearCompletion(r *service.Request) error {
	return r.Exec(`UPDATE care_tasks SET completed_by=NULL,completed_at=NULL,updated_at=now()
    WHERE id=$1 AND deleted_at IS NULL AND (completed_by=$2 OR $3)`, r.ID, r.UserID(), r.Admin())
}

func editTask(r *service.Request, patch taskPatch) (rpc.Data, error) {
	return r.One(`UPDATE care_tasks SET title=coalesce($2,title),description=coalesce($3,description),
   due_at=CASE WHEN $4 THEN $5 ELSE due_at END,updated_at=now() WHERE id=$1 AND deleted_at IS NULL RETURNING *`,
		r.ID, patch.Title, patch.Description, patch.ChangeDue, patch.DueAt)
}

func queryTasks(r *service.Request) (rpc.Data, error) {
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
