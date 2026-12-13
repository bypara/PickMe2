package backend

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/bypara/PickMe2/internal/gen/maildb"
	"github.com/jackc/pgx/v5"
	"github.com/resend/resend-go/v4"
)

func init() { workers["email"] = append(workers["email"], startDelivery) }

var subjects = map[string]string{
	"email_verification": "Подтвердите адрес почты", "login_code": "Вход в PickMe2",
	"password_change_code": "Смена пароля", "password_reset_code": "Восстановление пароля",
	"email_change_code": "Смена электронной почты", "password_changed": "Пароль изменён",
	"email_changed": "Адрес почты изменён", "meeting_status_changed": "Заявка на знакомство", "shift_reminder": "Расписание смен",
}

func startDelivery(ctx context.Context, a *app) {
	q := maildb.New(a.db)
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
				a.deliver(ctx, client, from, msg)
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

func (a *app) deliver(ctx context.Context, client *resend.Client, from string, m maildb.ClaimMessageRow) {
	body, err := a.encryption().Open(nil, nil, m.Payload, []byte(m.IdempotencyKey))
	if err == nil {
		var sent *resend.SendEmailResponse
		sent, err = client.Emails.SendWithOptions(ctx, &resend.SendEmailRequest{
			From: from, To: []string{m.Recipient}, Subject: "PickMe2 · " + subjects[m.Template], Text: string(body),
		}, &resend.SendEmailOptions{IdempotencyKey: m.IdempotencyKey})
		if err == nil && sent != nil && sent.Id != "" {
			_, err = a.db.Exec(ctx, `UPDATE email_messages SET status='sent',sent_at=now(),provider_message_id=$2,payload=NULL,last_error=NULL
    WHERE id=$1 AND attempts=$3 AND status='sending'`, m.ID, sent.Id, m.Attempts)
			if err != nil {
				slog.Warn("не удалось сохранить результат отправки", "id", m.ID)
			}
			return
		}
	}
	// Текст ошибки провайдера может содержать персональные данные.
	_, err = a.db.Exec(ctx, `UPDATE email_messages SET status=CASE WHEN attempts>=5 THEN 'failed' ELSE 'pending' END,
 next_attempt_at=now()+make_interval(secs=>power(2,least(attempts,8))),last_error='delivery_failed'
 WHERE id=$1 AND attempts=$2 AND status='sending'`, m.ID, m.Attempts)
	if err != nil {
		slog.Warn("не удалось назначить повторную отправку", "id", m.ID)
	}
}
