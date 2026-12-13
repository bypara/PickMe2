package outbox

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/jackc/pgx/v5"
)

// Event создаёт сообщения для сохранения в той же транзакции, что и изменение исходной записи.
// Каналы независимы, поэтому сбой почты не задерживает уведомление на сайте.
func Event(userID, template, title, content, address string) []rpc.Data {
	key := rand.Text()
	var messages []rpc.Data
	for _, channel := range []string{"notifications", "email"} {
		messages = append(messages, rpc.Data{"key": key, "channel": channel, "user_id": userID, "template": template, "title": title, "content": content, "recipient": address})
	}
	return messages
}

// Relay доставляет сохранённые события по независимым каналам.
func Relay(ctx context.Context, a *service.App) {
	table := map[string]string{"users": "users", "meetings": "meeting_requests", "shifts": "volunteer_shifts"}[a.Name]
	timer := time.NewTicker(2 * time.Second)
	defer timer.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		rows, err := a.DB.Query(ctx, "SELECT id::text AS id,events FROM "+table+" WHERE events<>'[]'::jsonb ORDER BY id")
		if err != nil {
			continue
		}
		batch, err := pgx.CollectRows(rows, pgx.RowToStructByName[struct {
			ID     string
			Events []rpc.Data
		}])
		if err != nil {
			continue
		}
		for _, row := range batch {
			for _, e := range row.Events {
				if ctx.Err() != nil {
					return
				}
				if sendEvent(ctx, a, row.ID, e) != nil {
					continue
				}
				// Удаляем только подтверждённое событие, сохраняя добавленные параллельно.
				_, _ = a.DB.Exec(ctx, "UPDATE "+table+" SET events=COALESCE((SELECT jsonb_agg(x) FROM jsonb_array_elements(events) x WHERE NOT (x->>'key'=$2 AND x->>'channel'=$3)),'[]') WHERE id=$1", row.ID, e["key"], e["channel"])
			}
		}
	}
}

func sendEvent(ctx context.Context, a *service.App, id string, e rpc.Data) error {
	e["type"] = a.Name
	if e["channel"] == "notifications" {
		_, err := a.Peers.Call(ctx, "notifications", "CreateNotification", id, e, nil)
		return err
	}
	if e["recipient"] == "" {
		user, err := a.Peers.Call(ctx, "users", "GetAccessContext", service.Text(e, "user_id"), nil, nil)
		if err != nil {
			return err
		}
		if user["email_reminders"] != true || user["active"] != true {
			return nil
		}
		e["recipient"] = user["email"]
	}
	_, err := a.Peers.Call(ctx, "email", "EnqueueEmail", id, e, nil)
	return err
}
