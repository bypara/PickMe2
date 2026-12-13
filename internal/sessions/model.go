package sessions

import (
	"time"
)

// Имена JSON сохраняют совместимость с действующими сессиями Redis.
type sessionState struct {
	ID        string    `json:"id"`
	Version   int64     `json:"version"`
	Operation string    `json:"issued_by_operation_id"`
	ExpiresAt time.Time `json:"expires_at"`
}
