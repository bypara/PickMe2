package photos

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/bypara/PickMe2/internal/animalclient"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func verifyPhoto(raw []byte) (string, error) {
	if len(raw) > 5<<20 {
		return "", rpc.Fail(413, "Допустимы фотографии до 5 МиБ.")
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(raw))
	// Сначала ограничиваем объём распакованных пикселей, затем декодируем полностью.
	if err != nil || (kind != "jpeg" && kind != "png") || cfg.Height <= 0 || cfg.Width <= 0 || cfg.Width > 16000000/cfg.Height {
		return "", service.Invalid("photo")
	}
	if _, _, err = image.Decode(bytes.NewReader(raw)); err != nil {
		return "", service.Invalid("photo")
	}
	return "image/" + kind, nil
}

func photo(r *service.Request) (rpc.Data, error) {
	if err := animalclient.Check(r, r.ID, false); err != nil {
		return nil, err
	}
	switch r.Method {
	case "GetPhoto":
		return r.One("SELECT content_type AS _mime,data AS _photo FROM animal_photos WHERE animal_id=$1", r.ID)
	case "DeletePhoto":
		_, err := r.DB.Exec(r, "DELETE FROM animal_photos WHERE animal_id=$1", r.ID)
		return nil, err
	}
	mime, err := verifyPhoto(r.Photo)
	if err != nil {
		return nil, err
	}
	sql := "INSERT INTO animal_photos(animal_id,content_type,data) VALUES($1,$2,$3)"
	if r.Method == "ReplacePhoto" {
		sql = "UPDATE animal_photos SET content_type=$2,data=$3 WHERE animal_id=$1"
	}
	return r.One(sql+" RETURNING animal_id,content_type", r.ID, mime, r.Photo)
}
