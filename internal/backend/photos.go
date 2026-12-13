package backend

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/bypara/PickMe2/internal/rpc"
)

func init() {
	handle("GetPhoto", "gateway", photo)
	handle("CreatePhoto", "member", photo)
	handle("ReplacePhoto", "member", photo)
	handle("DeletePhoto", "member", photo)
}

func verifyPhoto(raw []byte) (string, error) {
	if len(raw) > 5<<20 {
		return "", rpc.Fail(413, "Допустимы фотографии до 5 МиБ.")
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(raw))
	// Сначала ограничиваем объём распакованных пикселей, затем декодируем полностью.
	if err != nil || (kind != "jpeg" && kind != "png") || cfg.Height <= 0 || cfg.Width <= 0 || cfg.Width > 16000000/cfg.Height {
		return "", invalid("photo")
	}
	if _, _, err = image.Decode(bytes.NewReader(raw)); err != nil {
		return "", invalid("photo")
	}
	return "image/" + kind, nil
}

func photo(r *request) (data, error) {
	if err := r.animal(r.id, false); err != nil {
		return nil, err
	}
	switch r.method {
	case "GetPhoto":
		return r.one("SELECT content_type AS _mime,data AS _photo FROM animal_photos WHERE animal_id=$1", r.id)
	case "DeletePhoto":
		_, err := r.db.Exec(r, "DELETE FROM animal_photos WHERE animal_id=$1", r.id)
		return nil, err
	}
	mime, err := verifyPhoto(r.photo)
	if err != nil {
		return nil, err
	}
	sql := "INSERT INTO animal_photos(animal_id,content_type,data) VALUES($1,$2,$3)"
	if r.method == "ReplacePhoto" {
		sql = "UPDATE animal_photos SET content_type=$2,data=$3 WHERE animal_id=$1"
	}
	return r.one(sql+" RETURNING animal_id,content_type", r.id, mime, r.photo)
}
