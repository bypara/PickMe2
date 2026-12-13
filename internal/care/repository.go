package care

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func insertTask(db service.Store, id, actorID string, task newTask) (rpc.Data, error) {
	return db.One("INSERT INTO care_tasks(animal_id,title,description,due_at,created_by) VALUES($1,$2,$3,$4,$5) RETURNING *", id, task.Title, task.Description, task.DueAt, actorID)
}

func findTask(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT * FROM care_tasks WHERE id=$1 AND deleted_at IS NULL", id)
}

func hideTask(db service.Store, id string) error {
	return db.Exec("UPDATE care_tasks SET deleted_at=now() WHERE id=$1", id)
}

func markComplete(db service.Store, id, actorID string) (rpc.Data, error) {
	return db.One(`UPDATE care_tasks SET completed_at=coalesce(completed_at,now()),
    completed_by=coalesce(completed_by,$2),updated_at=CASE WHEN completed_at IS NULL THEN now() ELSE updated_at END
    WHERE id=$1 AND deleted_at IS NULL RETURNING *`, id, actorID)
}

func clearCompletion(db service.Store, id, actorID string, admin bool) error {
	return db.Exec(`UPDATE care_tasks SET completed_by=NULL,completed_at=NULL,updated_at=now()
    WHERE id=$1 AND deleted_at IS NULL AND (completed_by=$2 OR $3)`, id, actorID, admin)
}

func editTask(db service.Store, id string, patch taskPatch) (rpc.Data, error) {
	return db.One(`UPDATE care_tasks SET title=coalesce($2,title),description=coalesce($3,description),
   due_at=CASE WHEN $4 THEN $5 ELSE due_at END,updated_at=now() WHERE id=$1 AND deleted_at IS NULL RETURNING *`,
		id, patch.Title, patch.Description, patch.ChangeDue, patch.DueAt)
}

func queryTasks(db service.Store, id, completed string) (rpc.Data, error) {
	filter := ""
	switch completed {
	case "true":
		filter = " AND completed_at IS NOT NULL"
	case "false":
		filter = " AND completed_at IS NULL"
	case "":
	default:
		return nil, service.Invalid("completed")
	}
	return db.List("SELECT * FROM care_tasks WHERE animal_id=$1 AND deleted_at IS NULL"+filter, id)
}
