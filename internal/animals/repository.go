package animals

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

const animalFields = "id,name,breed,found_location,status,created_at"

func searchAnimals(db service.Store, query, status string) (rpc.Data, error) {
	return db.List("SELECT "+animalFields+` FROM animals WHERE archived_at IS NULL
   AND ($1='' OR strpos(lower(name||' '||breed||' '||found_location),lower($1))>0)
   AND ($2='' OR status=$2)`, query, status)
}

func animalStatus(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT id,status FROM animals WHERE id=$1 AND archived_at IS NULL", id)
}

func archiveByID(db service.Store, id string) (rpc.Data, error) {
	return nil, db.Exec("UPDATE animals SET archived_at=coalesce(archived_at,now()) WHERE id=$1", id)
}

func findAnimal(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT "+animalFields+" FROM animals WHERE id=$1 AND archived_at IS NULL", id)
}

func insertAnimal(db service.Store, actorID string, input animalInput) (rpc.Data, error) {
	return db.One("INSERT INTO animals(name,breed,found_location,created_by) VALUES($1,$2,$3,$4) RETURNING "+animalFields, input.Name, input.Breed, input.Location, actorID)
}

func updateAnimal(db service.Store, id string, input animalInput) (rpc.Data, error) {
	return db.One(`UPDATE animals SET name=coalesce(nullif($2,''),name), breed=coalesce(nullif($3,''),breed),
 found_location=coalesce(nullif($4,''),found_location),status=coalesce(nullif($5,''),status)
 WHERE id=$1 AND archived_at IS NULL RETURNING `+animalFields, id, input.Name, input.Breed, input.Location, input.Status)
}
