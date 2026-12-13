// Package email реализует gRPC-сервис email.
package email

import (
	"github.com/bypara/PickMe2/internal/service"
)

// Register подключает методы сервиса email и задаёт права вызова.
func Register(m *service.Module) {
	m.Handle("EnqueueEmail", "verification users shifts meetings", enqueueEmail)
	m.Handle("GetDeliveryStatus", "verification users shifts meetings", getDeliveryStatus)
	m.Handle("ListEmailMessages", "admin", listEmailMessages)
	m.Handle("RetryEmail", "admin", retryEmail)
	m.Worker(startDelivery)
}
