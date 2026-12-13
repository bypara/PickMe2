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
	return insertTask(r.Store(), r.ID, r.UserID(), newTask{Title: r.Get("title"), Description: r.Input["description"], DueAt: r.Input["due_at"]})
}

func listCareTasks(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	return queryTasks(r.Store(), r.ID, r.Get("completed"))
}

func updateCareTask(r *service.Request) (rpc.Data, error) {
	if _, err := task(r); err != nil {
		return nil, err
	}
	if _, ok := r.Input["title"]; ok && !service.Length(r.Get("title"), 1, 200) {
		return nil, service.Invalid("title")
	}
	due, changeDue := r.Input["due_at"]
	patch := taskPatch{Title: r.Input["title"], Description: r.Input["description"], ChangeDue: changeDue, DueAt: due}
	return editTask(r.Store(), r.ID, patch)
}

func deleteCareTask(r *service.Request) (rpc.Data, error) {
	t, err := task(r)
	if err != nil {
		return nil, err
	}
	if t["created_by"] != r.UserID() && !r.Admin() {
		return nil, service.Denied()
	}
	return nil, hideTask(r.Store(), r.ID)
}

func task(r *service.Request) (rpc.Data, error) {
	t, err := findTask(r.Store(), r.ID)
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
	return markComplete(r.Store(), r.ID, r.UserID())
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
	return nil, clearCompletion(r.Store(), r.ID, r.UserID(), r.Admin())
}
