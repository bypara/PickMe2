package email

import (
	"time"
)

// Payload содержит зашифрованное тело письма. Key связывает его с конкретным заданием.
type queuedMessage struct {
	UserID, Source, Recipient, Template, Key string
	Payload                                  []byte
	ExpiresAt                                time.Time
}

var templates = map[string][]string{
	"verification": {"email_verification", "login_code", "password_change_code", "password_reset_code", "email_change_code"},
	"users":        {"password_changed", "email_changed"},
	"meetings":     {"meeting_status_changed"},
	"shifts":       {"shift_reminder"},
}

var subjects = map[string]string{
	"email_verification": "Подтвердите адрес почты", "login_code": "Вход в PickMe2",
	"password_change_code": "Смена пароля", "password_reset_code": "Восстановление пароля",
	"email_change_code": "Смена электронной почты", "password_changed": "Пароль изменён",
	"email_changed": "Адрес почты изменён", "meeting_status_changed": "Заявка на знакомство", "shift_reminder": "Расписание смен",
}
