package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// HMAC подписывает значение ключом текущего сервиса.
func HMAC(key []byte, s string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
