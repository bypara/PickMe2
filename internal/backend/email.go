package backend

import (
	"crypto/aes"
	"crypto/cipher"
	"net/mail"
	"time"
)

var templates = map[string][]string{
	"verification": {"email_verification", "login_code", "password_change_code", "password_reset_code", "email_change_code"},
	"users":        {"password_changed", "email_changed"},
	"meetings":     {"meeting_status_changed"},
	"shifts":       {"shift_reminder"},
}

func init() {
	handle("EnqueueEmail", "verification users shifts meetings", enqueueEmail)
	handle("GetDeliveryStatus", "verification users shifts meetings", func(r *request) (data, error) {
		return r.one("SELECT id,status FROM email_messages WHERE id=$1 AND source=$2", r.id, r.caller)
	})
}

func (a *app) encryption() cipher.AEAD {
	block, err := aes.NewCipher(a.secret)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return gcm
}

func enqueueEmail(r *request) (data, error) {
	address, key, template := r.get("recipient"), r.get("key"), r.get("template")
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address || key == "" {
		return nil, invalid("recipient")
	}
	allowed := false
	for _, t := range templates[r.caller] {
		if t == template {
			allowed = true
		}
	}
	if !allowed {
		return nil, denied()
	}
	expires := time.Now().Add(24 * time.Hour)
	if r.caller == "verification" {
		expires, err = timestamp(r.get("expires_at"))
		if err != nil || !expires.After(time.Now()) {
			return nil, conflict()
		}
	}
	key = r.caller + "/" + key
	encrypted := r.encryption().Seal(nil, nil, []byte(r.get("content")), []byte(key))
	return r.one(`INSERT INTO email_messages(user_id,source,recipient,template,payload,idempotency_key,expires_at)
 VALUES(NULLIF($1,'')::bigint,$2,$3,$4,$5,$6,$7)
 ON CONFLICT(idempotency_key) DO UPDATE SET idempotency_key=excluded.idempotency_key RETURNING id,status`, r.get("user_id"), r.caller, address, template, encrypted, key, expires)
}
