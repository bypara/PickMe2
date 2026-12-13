package backend

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/jackc/pgx/v5"
)

func init() {
	for _, source := range []string{"users", "meetings", "shifts"} {
		workers[source] = append(workers[source], relay)
	}
}

// Событие пишется в той же транзакции, что и изменение исходной записи.
// Каналы независимы, поэтому сбой почты не задерживает уведомление на сайте.
func event(userID, template, title, content, address string) []data {
	key := rand.Text()
	var messages []data
	for _, channel := range []string{"notifications", "email"} {
		messages = append(messages, data{"key": key, "channel": channel, "user_id": userID, "template": template, "title": title, "content": content, "recipient": address})
	}
	return messages
}

func relay(ctx context.Context, a *app) {
	table := map[string]string{"users": "users", "meetings": "meeting_requests", "shifts": "volunteer_shifts"}[a.name]
	timer := time.NewTicker(2 * time.Second)
	defer timer.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		rows, err := a.db.Query(ctx, "SELECT id::text AS id,events FROM "+table+" WHERE events<>'[]'::jsonb ORDER BY id")
		if err != nil {
			continue
		}
		batch, err := pgx.CollectRows(rows, pgx.RowToStructByName[struct {
			ID     string
			Events []data
		}])
		if err != nil {
			continue
		}
		for _, row := range batch {
			for _, e := range row.Events {
				if ctx.Err() != nil {
					return
				}
				if a.sendEvent(ctx, row.ID, e) != nil {
					continue
				}
				// Удаляем только подтверждённое событие, сохраняя добавленные параллельно.
				_, _ = a.db.Exec(ctx, "UPDATE "+table+" SET events=COALESCE((SELECT jsonb_agg(x) FROM jsonb_array_elements(events) x WHERE NOT (x->>'key'=$2 AND x->>'channel'=$3)),'[]') WHERE id=$1", row.ID, e["key"], e["channel"])
			}
		}
	}
}

func (a *app) sendEvent(ctx context.Context, id string, e data) error {
	e["type"] = a.name
	if e["channel"] == "notifications" {
		_, err := a.peers.Call(ctx, "notifications", "CreateNotification", id, e, nil)
		return err
	}
	if e["recipient"] == "" {
		user, err := a.peers.Call(ctx, "users", "GetAccessContext", text(e, "user_id"), nil, nil)
		if err != nil {
			return err
		}
		if user["email_reminders"] != true || user["active"] != true {
			return nil
		}
		e["recipient"] = user["email"]
	}
	_, err := a.peers.Call(ctx, "email", "EnqueueEmail", id, e, nil)
	return err
}
