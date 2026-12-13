package animals

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const animalFields = "id,name,breed,found_location,status,created_at"

func listAnimals(r *service.Request) (rpc.Data, error) {
	return r.List("SELECT "+animalFields+` FROM animals WHERE archived_at IS NULL
   AND ($1='' OR strpos(lower(name||' '||breed||' '||found_location),lower($1))>0)
   AND ($2='' OR status=$2)`, r.Get("q"), r.Get("status"))
}

func checkAnimal(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT id,status FROM animals WHERE id=$1 AND archived_at IS NULL", r.ID)
}

func archiveAnimal(r *service.Request) (rpc.Data, error) {
	return nil, r.Exec("UPDATE animals SET archived_at=coalesce(archived_at,now()) WHERE id=$1", r.ID)
}

func findAnimal(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT "+animalFields+" FROM animals WHERE id=$1 AND archived_at IS NULL", r.ID)
}

func insertAnimal(r *service.Request, input animalInput) (rpc.Data, error) {
	return r.One("INSERT INTO animals(name,breed,found_location,created_by) VALUES($1,$2,$3,$4) RETURNING "+animalFields, input.Name, input.Breed, input.Location, r.UserID())
}

func updateAnimal(r *service.Request, input animalInput) (rpc.Data, error) {
	return r.One(`UPDATE animals SET name=coalesce(nullif($2,''),name), breed=coalesce(nullif($3,''),breed),
 found_location=coalesce(nullif($4,''),found_location),status=coalesce(nullif($5,''),status)
 WHERE id=$1 AND archived_at IS NULL RETURNING `+animalFields, r.ID, input.Name, input.Breed, input.Location, input.Status)
}
