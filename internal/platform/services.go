// Package platform описывает общие настройки локального окружения PickMe2.
package platform

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Services перечисляет DNS-имена gRPC-сервисов в сети Compose.
var Services = []string{
	"users", "sessions", "verification", "animals", "photos", "medical",
	"care", "meetings", "shifts", "balance", "notifications", "email",
}

// ShutdownContext отменяет контекст при остановке контейнера или нажатии Ctrl+C.
func ShutdownContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
