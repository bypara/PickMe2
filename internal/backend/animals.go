package backend

import (
	"github.com/bypara/PickMe2/internal/rpc"
)

const animalFields = "id,name,breed,found_location,status,created_at"

func init() {
	handle("ListAnimals", "gateway", func(r *request) (data, error) {
		return r.list("SELECT "+animalFields+` FROM animals WHERE archived_at IS NULL
   AND ($1='' OR strpos(lower(name||' '||breed||' '||found_location),lower($1))>0)
   AND ($2='' OR status=$2)`, r.get("q"), r.get("status"))
	})
	handle("CheckAnimal", "medical photos care meetings", func(r *request) (data, error) {
		return r.one("SELECT id,status FROM animals WHERE id=$1 AND archived_at IS NULL", r.id)
	})
	handle("GetAnimal", "gateway medical", func(r *request) (data, error) {
		a, err := r.one("SELECT "+animalFields+" FROM animals WHERE id=$1 AND archived_at IS NULL", r.id)
		if err != nil {
			return nil, err
		}
		if r.caller == "gateway" {
			med, err := r.call("medical", "HasMedicalBook", r.id, nil)
			if err != nil {
				a["has_medical_book"] = nil
			} else {
				a["has_medical_book"] = med["exists"]
			}
		}
		return a, nil
	})
}

func (r *request) animal(id string, available bool) error {
	a, err := r.call("animals", "CheckAnimal", id, nil)
	if err != nil {
		return err
	}
	if available && a["status"] != "available" {
		return rpc.Fail(409, "Питомец сейчас недоступен для встречи.")
	}
	return nil
}
