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
		return loadPhoto(r.Store(), r.ID)
	case "DeletePhoto":
		err := deletePhoto(r.Store(), r.ID)
		return nil, err
	}
	mime, err := verifyPhoto(r.Photo)
	if err != nil {
		return nil, err
	}
	return storePhoto(r.Store(), r.ID, imageFile{ContentType: mime, Content: r.Photo}, r.Method == "ReplacePhoto")
}
