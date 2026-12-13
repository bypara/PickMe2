-- name: ClaimMessage :one
-- Аренда позволяет другому воркеру продолжить после аварии отправителя.
UPDATE email_messages
SET status='sending', attempts=attempts+1, next_attempt_at=now()+interval '60 seconds'
WHERE id=(
 SELECT id FROM email_messages WHERE status IN ('pending','sending')
 AND next_attempt_at<=now() AND expires_at>now() ORDER BY next_attempt_at,id
 FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING id, recipient, template, payload, idempotency_key, attempts;

-- name: ExpireMessages :exec
UPDATE email_messages SET status='expired', payload=NULL
WHERE expires_at<=now() AND status IN ('pending','sending','failed');
