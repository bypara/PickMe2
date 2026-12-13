package animals

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func getAnimal(r *service.Request) (rpc.Data, error) {
	a, err := findAnimal(r)
	if err != nil {
		return nil, err
	}
	if r.Caller == "gateway" {
		med, err := r.Call("medical", "HasMedicalBook", r.ID, nil)
		if err != nil {
			a["has_medical_book"] = nil
		} else {
			a["has_medical_book"] = med["exists"]
		}
	}
	return a, nil
}

func saveAnimal(r *service.Request) (rpc.Data, error) {
	for field, max := range map[string]int{"name": 100, "breed": 100, "found_location": 255, "status": 20} {
		if _, ok := r.Input[field]; ok && !service.Length(r.Get(field), 1, max) {
			return nil, service.Invalid(field)
		}
	}
	input := animalInput{Name: r.Get("name"), Breed: r.Get("breed"), Location: r.Get("found_location"), Status: r.Get("status")}
	if r.ID == "" {
		return insertAnimal(r, input)
	}
	return updateAnimal(r, input)
}
