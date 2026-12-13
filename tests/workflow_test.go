//go:build e2e

package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func at(minute int) string {
	return time.Now().UTC().Truncate(time.Minute).Add(time.Duration(minute) * time.Minute).Format(time.RFC3339)
}

func TestShelter(t *testing.T) {
	s := newStack(t)
	guest, v, admin := s.browser("guest"), s.browser("volunteer"), s.browser("admin")
	t.Log("Очередь во время сбоя провайдера")
	id := v.register()
	require.Eventually(t, func() bool {
		return s.sql("email", "SELECT count(*) FROM email_messages WHERE attempts>0 AND last_error IS NOT NULL AND payload IS NOT NULL") == "1"
	}, 15*time.Second, time.Second)
	s.docker("up", "-d", "--no-deps", "mailbox")
	s.mailbox = "http://" + s.docker("port", "mailbox", "8025") + "/"
	v.confirmRegistration(id)
	v.send("GET", "users", nil, 403)
	admin.confirmRegistration(admin.register())
	s.sql("users", "UPDATE users SET role='admin' WHERE email='admin@example.test'")
	admin.get("users")
	require.Equal(t, "0", s.sql("email", "SELECT count(*) FROM email_messages WHERE status='sent' AND payload IS NOT NULL"))

	t.Log("Публичная карточка и личные данные")
	pet := v.send("POST", "animals", obj{"name": "Ирис", "breed": "Метис", "found_location": "Парк"}, 201)
	path := "animals/" + pet["id"].(string)
	v.send("PUT", path+"/medical-book/profile", obj{"species": "Кошка", "microchip_number": "012345678901234"}, 204)
	record := v.send("POST", path+"/medical-book/records", obj{"occurred_on": "2025-01-01", "title": "Осмотр", "record_type": "note"}, 201)
	v.send("DELETE", "medical-records/"+record["id"].(string), nil, 403)
	public := guest.get(path + "/details")
	require.Equal(t, true, public["has_medical_book"])
	require.NotContains(t, public, "medical_book")
	guest.send("GET", path+"/medical-book", nil, 401)
	require.NotNil(t, v.get(path + "/details")["medical_book"])
	task := v.send("POST", path+"/care-tasks", obj{"title": "Покормить"}, 201)
	completion := "care-tasks/" + task["id"].(string) + "/completion"
	mark := v.send("PUT", completion, nil, 200)
	require.Equal(t, mark, admin.send("PUT", completion, nil, 200))
	v.send("DELETE", completion, nil, 204)

	t.Log("Повторная проверка доступности при согласовании встречи")
	meeting := v.send("POST", path+"/meeting-requests", obj{"preferred_at": at(180)}, 201)
	route := "meeting-requests/" + meeting["id"].(string)
	admin.send("PATCH", path, obj{"status": "adopted"}, 200)
	approve := obj{"status": "approved", "scheduled_at": at(200)}
	admin.send("PATCH", route, approve, 409)
	admin.send("PATCH", path, obj{"status": "available"}, 200)
	admin.send("PATCH", route, approve, 200)
	v.send("DELETE", route, nil, 204)

	t.Log("Смена, потеря соединения и повторная синхронизация")
	plan := obj{"user_id": v.id, "planned_start": at(10), "planned_end": at(250)}
	shift := admin.send("POST", "shifts", plan, 201)
	admin.send("POST", "shifts", plan, 409)
	key := "shifts/" + shift["id"].(string)
	v.send("POST", key+"/check-out", nil, 409)
	first := v.send("POST", key+"/check-in", nil, 200)
	require.Equal(t, first["checked_in_at"], v.send("POST", key+"/check-in", nil, 200)["checked_in_at"])
	s.docker("pause", "balance")
	func() {
		defer s.docker("unpause", "balance")
		require.Equal(t, "pending", v.send("POST", key+"/check-out", nil, 200)["balance_sync_status"])
	}()
	require.Eventually(t, func() bool { return v.get(key)["balance_sync_status"] == "synced" }, 25*time.Second, time.Second)
	v.send("POST", key+"/check-out", nil, 200)
	admin.send("PATCH", key, obj{"checked_in_at": at(-185), "checked_out_at": at(-5), "reason": "Исправление времени"}, 200)
	require.Equal(t, float64(-60), v.get("me/time-balance")["balance_minutes"])
	require.Len(t, v.get("me/time-adjustments")["items"], 1)
	t.Log("Пропуск, незакрытая смена и очистка просроченного письма")
	s.sql("shifts", fmt.Sprintf(`INSERT INTO volunteer_shifts(user_id,planned_start,planned_end)
 VALUES(%s,now()-interval '10 hours',now()-interval '9 hours');
 INSERT INTO volunteer_shifts(user_id,planned_start,planned_end,checked_in_at,status)
 VALUES(%s,now()-interval '6 hours',now()-interval '4 hours',now()-interval '6 hours','active')`, v.id, v.id))
	s.sql("email", `INSERT INTO email_messages(source,recipient,template,payload,idempotency_key,expires_at)
 VALUES('verification','expired@example.test','login_code',decode('00','hex'),'expired',now()-interval '1 minute')`)
	require.Eventually(t, func() bool {
		return s.sql("shifts", "SELECT count(*) FROM volunteer_shifts WHERE status IN ('missed','needs_review')") == "2" &&
			s.sql("email", "SELECT count(*) FROM email_messages WHERE idempotency_key='expired' AND status='expired' AND payload IS NULL AND attempts=0") == "1" &&
			v.get("me/time-balance")["balance_minutes"] == float64(-120)
	}, 35*time.Second, time.Second)
	require.Len(t, v.get("me/attendance-notices")["items"], 3)

	t.Log("При недоступности Redis каталог остаётся публичным, а приватные данные закрыты")
	s.docker("pause", "redis")
	func() {
		defer s.docker("unpause", "redis")
		v.send("GET", "me", nil, 503)
		guest.get("animals")
	}()
	v.get("me")
	t.Log("Сессия, карточка и баланс после перезапуска хранилищ")
	s.docker("restart", "postgres", "redis")
	require.Eventually(t, func() bool {
		res, err := guest.client.Get(s.api + "ready")
		if err != nil {
			return false
		}
		defer res.Body.Close()
		return res.StatusCode == 200
	}, 45*time.Second, time.Second)
	require.NotContains(t, s.docker("logs", "redis"), "CRITICAL")
	require.Equal(t, v.id, v.get("me")["id"])
	require.Equal(t, "Ирис", v.get(path)["name"])
	require.Equal(t, float64(-120), v.get("me/time-balance")["balance_minutes"])
	admin.send("DELETE", path, nil, 204)
	guest.send("GET", path, nil, 404)
	require.NotEmpty(t, v.get("me/notifications")["items"])
	t.Log("Восстановление пароля отзывает действующую сессию")
	reset := guest.send("POST", "password-reset", obj{"email": v.email}, 202)["challenge_id"].(string)
	v.waitDelivery(reset)
	args := obj{"challenge_id": reset, "code": v.code(), "new_password": v.password + "new"}
	v.send("POST", "password-reset/confirm", args, 422)
	guest.send("POST", "password-reset/confirm", args, 200)
	v.send("GET", "session", nil, 401)
	guest.send("GET", "session", nil, 401)
	v.password += "new"
	v.login()
	admin.send("DELETE", "users/"+v.id, nil, 204)
	v.send("GET", "session", nil, 401)
}
