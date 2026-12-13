package animals

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func listAnimals(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+animalFields+` FROM animals WHERE archived_at IS NULL
   AND ($1='' OR strpos(lower(name||' '||breed||' '||found_location),lower($1))>0)
   AND ($2='' OR status=$2)`, r.Get("q"), r.Get("status"))
}

func checkAnimal(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT id,status FROM animals WHERE id=$1 AND archived_at IS NULL", r.ID)
}

func getAnimal(r *service.Request) (rpc.Data, error) {
	a, err := r.One("SELECT "+animalFields+" FROM animals WHERE id=$1 AND archived_at IS NULL", r.ID)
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

const animalFields = "id,name,breed,found_location,status,created_at"

func archiveAnimal(r *service.Request) (rpc.Data, error) {
	return nil, r.Exec("UPDATE animals SET archived_at=coalesce(archived_at,now()) WHERE id=$1", r.ID)
}

func saveAnimal(r *service.Request) (rpc.Data, error) {
	for field, max := range map[string]int{"name": 100, "breed": 100, "found_location": 255, "status": 20} {
		if _, ok := r.Input[field]; ok && !service.Length(r.Get(field), 1, max) {
			return nil, service.Invalid(field)
		}
	}
	if r.ID == "" {
		return r.One("INSERT INTO animals(name,breed,found_location,created_by) VALUES($1,$2,$3,$4) RETURNING "+animalFields, r.Get("name"), r.Get("breed"), r.Get("found_location"), r.UserID())
	}
	return r.One(`UPDATE animals SET name=coalesce(nullif($2,''),name), breed=coalesce(nullif($3,''),breed),
 found_location=coalesce(nullif($4,''),found_location),status=coalesce(nullif($5,''),status)
 WHERE id=$1 AND archived_at IS NULL RETURNING `+animalFields, r.ID, r.Get("name"), r.Get("breed"), r.Get("found_location"), r.Get("status"))
}
