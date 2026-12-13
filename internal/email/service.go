package email

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"time"

	"github.com/bypara/PickMe2/internal/gen/maildb"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/resend/resend-go/v4"
)

func getDeliveryStatus(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT id,status FROM email_messages WHERE id=$1 AND source=$2", r.ID, r.Caller)
}

var templates = map[string][]string{
	"verification": {"email_verification", "login_code", "password_change_code", "password_reset_code", "email_change_code"},
	"users":        {"password_changed", "email_changed"},
	"meetings":     {"meeting_status_changed"},
	"shifts":       {"shift_reminder"},
}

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
	return r.One(`INSERT INTO email_messages(user_id,source,recipient,template,payload,idempotency_key,expires_at)
 VALUES(NULLIF($1,'')::bigint,$2,$3,$4,$5,$6,$7)
 ON CONFLICT(idempotency_key) DO UPDATE SET idempotency_key=excluded.idempotency_key RETURNING id,status`, r.Get("user_id"), r.Caller, address, template, encrypted, key, expires)
}

func listEmailMessages(r *service.Request) (rpc.Data, error) {
	return r.List(`SELECT id,template,status,attempts,created_at,expires_at,sent_at,last_error,next_attempt_at
  FROM email_messages WHERE ($1='' OR status=$1)`, r.Get("status"))
}

func retryEmail(r *service.Request) (rpc.Data, error) {
	m, err := r.One(`UPDATE email_messages SET status='pending',next_attempt_at=now()
    WHERE id=$1 AND status='failed' AND expires_at>now() RETURNING id,status`, r.ID)
	if err != nil && m == nil {
		if _, lookup := r.One("SELECT id FROM email_messages WHERE id=$1", r.ID); lookup != nil {
			return nil, lookup
		}
		return nil, service.Conflict()
	}
	return m, err
}

var subjects = map[string]string{
	"email_verification": "Подтвердите адрес почты", "login_code": "Вход в PickMe2",
	"password_change_code": "Смена пароля", "password_reset_code": "Восстановление пароля",
	"email_change_code": "Смена электронной почты", "password_changed": "Пароль изменён",
	"email_changed": "Адрес почты изменён", "meeting_status_changed": "Заявка на знакомство", "shift_reminder": "Расписание смен",
}

func startDelivery(ctx context.Context, a *service.App) {
	q := maildb.New(a.DB)
	go expireMessages(ctx, q)
	key, from := os.Getenv("RESEND_API_KEY"), os.Getenv("RESEND_FROM_EMAIL")
	if key == "" || from == "" {
		slog.Warn("отправка писем отключена, заполните настройки Resend")
		return
	}
	client := resend.NewCustomClient(&http.Client{Timeout: 12 * time.Second}, key)
	if os.Getenv("MAIL_SANDBOX") == "true" {
		// В тестовом окружении не передаём провайдерский ключ в почтовую заглушку.
		client.ApiKey = "local"
		client.BaseURL, _ = url.Parse("http://mailbox:8025/")
	}
	for range 2 {
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for ctx.Err() == nil {
				msg, err := q.ClaimMessage(ctx)
				if err != nil {
					if !errors.Is(err, pgx.ErrNoRows) && ctx.Err() == nil {
						slog.Warn("не удалось получить задание")
					}
					select {
					case <-ticker.C:
					case <-ctx.Done():
						return
					}
					continue
				}
				deliver(a, ctx, client, from, msg)
			}
		}()
	}
}

// Даже без ключа провайдера не оставляем временные секреты в очереди.
func expireMessages(ctx context.Context, q *maildb.Queries) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := q.ExpireMessages(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("не удалось очистить истёкшие письма")
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

func deliver(a *service.App, ctx context.Context, client *resend.Client, from string, m maildb.ClaimMessageRow) {
	body, err := encryption(a).Open(nil, nil, m.Payload, []byte(m.IdempotencyKey))
	if err == nil {
		var sent *resend.SendEmailResponse
		sent, err = client.Emails.SendWithOptions(ctx, &resend.SendEmailRequest{
			From: from, To: []string{m.Recipient}, Subject: "PickMe2 · " + subjects[m.Template], Text: string(body),
		}, &resend.SendEmailOptions{IdempotencyKey: m.IdempotencyKey})
		if err == nil && sent != nil && sent.Id != "" {
			_, err = a.DB.Exec(ctx, `UPDATE email_messages SET status='sent',sent_at=now(),provider_message_id=$2,payload=NULL,last_error=NULL
    WHERE id=$1 AND attempts=$3 AND status='sending'`, m.ID, sent.Id, m.Attempts)
			if err != nil {
				slog.Warn("не удалось сохранить результат отправки", "id", m.ID)
			}
			return
		}
	}
	// Текст ошибки провайдера может содержать персональные данные.
	_, err = a.DB.Exec(ctx, `UPDATE email_messages SET status=CASE WHEN attempts>=5 THEN 'failed' ELSE 'pending' END,
 next_attempt_at=now()+make_interval(secs=>power(2,least(attempts,8))),last_error='delivery_failed'
 WHERE id=$1 AND attempts=$2 AND status='sending'`, m.ID, m.Attempts)
	if err != nil {
		slog.Warn("не удалось назначить повторную отправку", "id", m.ID)
	}
}
