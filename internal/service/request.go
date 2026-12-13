package service

import (
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bypara/PickMe2/internal/rpc"
	"google.golang.org/grpc/metadata"
)

// Call вызывает соседний сервис с контекстом исходного запроса.
func (r *Request) Call(name, method, id string, in rpc.Data) (rpc.Data, error) {
	return r.Peers.Call(r, name, method, id, in, nil)
}

// Meta читает значение из входящих метаданных gRPC.
func (r *Request) Meta(k string) string {
	v := metadata.ValueFromIncomingContext(r, k)
	if len(v) > 0 {
		return v[0]
	}
	return ""
}

// Text возвращает строковое поле или пустую строку.
func Text(m rpc.Data, k string) string { v, _ := m[k].(string); return v }

// Number читает целое поле, возвращая ноль при ошибке.
func Number(m rpc.Data, k string) int64 { v, _ := strconv.ParseInt(fmt.Sprint(m[k]), 10, 64); return v }

// Get возвращает строку формы без крайних пробелов.
func (r *Request) Get(k string) string { return strings.TrimSpace(Text(r.Input, k)) }

// UserID возвращает идентификатор из проверенной сессии.
func (r *Request) UserID() string { return Text(r.User, "id") }

// Admin проверяет роль в текущей сессии.
func (r *Request) Admin() bool { return Text(r.User, "role") == "admin" }

// Denied обозначает запрет операции.
func Denied() error { return rpc.Fail(403, "Недостаточно прав.") }

// Missing сообщает об отсутствии записи.
func Missing() error { return rpc.Fail(404, "Запись не найдена.") }

// Conflict сообщает о конфликте состояния.
func Conflict() error {
	return rpc.Fail(409, "Действие недоступно в текущем состоянии.")
}

// Invalid помечает ошибочное поле формы.
func Invalid(field string) error {
	p := rpc.Fail(422, "Проверьте поля формы.")
	p.Fields = map[string]string{field: "Проверьте значение."}
	return p
}

// Timestamp разбирает время в формате RFC 3339.
func Timestamp(v string) (time.Time, error) {
	return time.Parse(time.RFC3339, v)
}

// ValidEmail проверяет одиночный адрес без отображаемого имени.
func ValidEmail(s string) bool {
	address, err := mail.ParseAddress(s)
	return len(s) <= 254 && err == nil && address.Address == s
}

// Length сравнивает число символов с включительными границами.
func Length(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}
