package main

import (
	"github.com/bypara/PickMe2/internal/animals"
	"github.com/bypara/PickMe2/internal/balance"
	"github.com/bypara/PickMe2/internal/care"
	"github.com/bypara/PickMe2/internal/email"
	"github.com/bypara/PickMe2/internal/medical"
	"github.com/bypara/PickMe2/internal/meetings"
	"github.com/bypara/PickMe2/internal/notifications"
	"github.com/bypara/PickMe2/internal/photos"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/bypara/PickMe2/internal/sessions"
	"github.com/bypara/PickMe2/internal/shifts"
	"github.com/bypara/PickMe2/internal/users"
	"github.com/bypara/PickMe2/internal/verification"
)

// Подключаем только модуль, выбранный командой запуска контейнера.
var modules = map[string]func(*service.Module){
	"users":         users.Register,
	"animals":       animals.Register,
	"photos":        photos.Register,
	"medical":       medical.Register,
	"care":          care.Register,
	"meetings":      meetings.Register,
	"notifications": notifications.Register,
	"balance":       balance.Register,
	"shifts":        shifts.Register,
	"email":         email.Register,
	"sessions":      sessions.Register,
	"verification":  verification.Register,
}
