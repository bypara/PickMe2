package photos

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func loadPhoto(db service.Store, id string) (rpc.Data, error) {
	return db.One("SELECT content_type AS _mime,data AS _photo FROM animal_photos WHERE animal_id=$1", id)
}

func deletePhoto(db service.Store, id string) error {
	_, err := db.DB.Exec(db, "DELETE FROM animal_photos WHERE animal_id=$1", id)
	return err
}

func storePhoto(db service.Store, id string, file imageFile, replace bool) (rpc.Data, error) {
	sql := "INSERT INTO animal_photos(animal_id,content_type,data) VALUES($1,$2,$3)"
	if replace {
		sql = "UPDATE animal_photos SET content_type=$2,data=$3 WHERE animal_id=$1"
	}
	return db.One(sql+" RETURNING animal_id,content_type", id, file.ContentType, file.Content)
}
