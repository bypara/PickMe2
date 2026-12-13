package email

import (
	"context"

	"github.com/bypara/PickMe2/internal/gen/maildb"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
)

func getDeliveryStatus(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT id,status FROM email_messages WHERE id=$1 AND source=$2", r.ID, r.Caller)
}

func listEmailMessages(r *service.Request) (rpc.Data, error) {
	return r.List(`SELECT id,template,status,attempts,created_at,expires_at,sent_at,last_error,next_attempt_at
  FROM email_messages WHERE ($1='' OR status=$1)`, r.Get("status"))
}

func scheduleRetry(r *service.Request) (rpc.Data, error) {
	return r.One(`UPDATE email_messages SET status='pending',next_attempt_at=now()
    WHERE id=$1 AND status='failed' AND expires_at>now() RETURNING id,status`, r.ID)
}

func findMessage(r *service.Request) (rpc.Data, error) {
	return r.One("SELECT id FROM email_messages WHERE id=$1", r.ID)
}

func insertMessage(r *service.Request, job queuedMessage) (rpc.Data, error) {
	return r.One(`INSERT INTO email_messages(user_id,source,recipient,template,payload,idempotency_key,expires_at)
 VALUES(NULLIF($1,'')::bigint,$2,$3,$4,$5,$6,$7)
 ON CONFLICT(idempotency_key) DO UPDATE SET idempotency_key=excluded.idempotency_key RETURNING id,status`, job.UserID, job.Source, job.Recipient, job.Template, job.Payload, job.Key, job.ExpiresAt)
}

func markSent(ctx context.Context, a *service.App, m maildb.ClaimMessageRow, providerID string) error {
	_, err := a.DB.Exec(ctx, `UPDATE email_messages SET status='sent',sent_at=now(),provider_message_id=$2,payload=NULL,last_error=NULL
    WHERE id=$1 AND attempts=$3 AND status='sending'`, m.ID, providerID, m.Attempts)
	return err
}

func markFailure(ctx context.Context, a *service.App, m maildb.ClaimMessageRow) error {
	_, err := a.DB.Exec(ctx, `UPDATE email_messages SET status=CASE WHEN attempts>=5 THEN 'failed' ELSE 'pending' END,
 next_attempt_at=now()+make_interval(secs=>power(2,least(attempts,8))),last_error='delivery_failed'
 WHERE id=$1 AND attempts=$2 AND status='sending'`, m.ID, m.Attempts)
	return err
}
