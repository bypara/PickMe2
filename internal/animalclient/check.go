package animalclient

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

// Check проверяет наличие питомца и при необходимости доступность для встречи.
func Check(r *service.Request, id string, available bool) error {
	a, err := r.Call("animals", "CheckAnimal", id, nil)
	if err != nil {
		return err
	}
	if available && a["status"] != "available" {
		return rpc.Fail(409, "Питомец сейчас недоступен для встречи.")
	}
	return nil
}
