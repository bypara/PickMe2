package email

import (
	"crypto/aes"
	"crypto/cipher"
	"net/mail"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func encryption(a *service.App) cipher.AEAD {
	block, err := aes.NewCipher(a.Secret)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return gcm
}

func enqueueEmail(r *service.Request) (rpc.Data, error) {
	address, key, template := r.Get("recipient"), r.Get("key"), r.Get("template")
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address || key == "" {
		return nil, service.Invalid("recipient")
	}
	allowed := false
	for _, t := range templates[r.Caller] {
		if t == template {
			allowed = true
		}
	}
	if !allowed {
		return nil, service.Denied()
	}
	expires := time.Now().Add(24 * time.Hour)
	if r.Caller == "verification" {
		expires, err = service.Timestamp(r.Get("expires_at"))
		if err != nil || !expires.After(time.Now()) {
			return nil, service.Conflict()
		}
	}
	key = r.Caller + "/" + key
	encrypted := encryption(r.App).Seal(nil, nil, []byte(r.Get("content")), []byte(key))
	job := queuedMessage{UserID: r.Get("user_id"), Source: r.Caller, Recipient: address, Template: template, Payload: encrypted, Key: key, ExpiresAt: expires}
	return insertMessage(r, job)
}

func retryEmail(r *service.Request) (rpc.Data, error) {
	m, err := scheduleRetry(r)
	if err != nil && m == nil {
		if _, lookup := findMessage(r); lookup != nil {
			return nil, lookup
		}
		return nil, service.Conflict()
	}
	return m, err
}
