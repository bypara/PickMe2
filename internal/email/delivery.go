package email

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/bypara/PickMe2/internal/gen/maildb"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/resend/resend-go/v4"
)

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
				deliver(ctx, a, client, from, msg)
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

func deliver(ctx context.Context, a *service.App, client *resend.Client, from string, m maildb.ClaimMessageRow) {
	body, err := encryption(a).Open(nil, nil, m.Payload, []byte(m.IdempotencyKey))
	if err == nil {
		var sent *resend.SendEmailResponse
		sent, err = client.Emails.SendWithOptions(ctx, &resend.SendEmailRequest{
			From: from, To: []string{m.Recipient}, Subject: "PickMe2 · " + subjects[m.Template], Text: string(body),
		}, &resend.SendEmailOptions{IdempotencyKey: m.IdempotencyKey})
		if err == nil && sent != nil && sent.Id != "" {
			err = markSent(ctx, a.DB, m, sent.Id)
			if err != nil {
				slog.Warn("не удалось сохранить результат отправки", "id", m.ID)
			}
			return
		}
	}
	// Текст ошибки провайдера может содержать персональные данные.
	err = markFailure(ctx, a.DB, m)
	if err != nil {
		slog.Warn("не удалось назначить повторную отправку", "id", m.ID)
	}
}
