package photos

import (
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func loadPhoto(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT content_type AS _mime,data AS _photo FROM animal_photos WHERE animal_id=$1", r.ID)
}

func deletePhoto(r *service.Request) error {
	_, err := r.DB.Exec(r, "DELETE FROM animal_photos WHERE animal_id=$1", r.ID)
	return err
}

func storePhoto(r *service.Request, file imageFile, replace bool) (rpc.Data, error) {
	sql := "INSERT INTO animal_photos(animal_id,content_type,data) VALUES($1,$2,$3)"
	if replace {
		sql = "UPDATE animal_photos SET content_type=$2,data=$3 WHERE animal_id=$1"
	}
	return r.One(sql+" RETURNING animal_id,content_type", r.ID, file.ContentType, file.Content)
}
