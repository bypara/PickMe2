//go:build e2e

package tests

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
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
	admin.send("DELETE", path, nil, 204)
	guest.send("GET", path, nil, 404)
	require.NotEmpty(t, v.get("me/notifications")["items"])
	admin.send("DELETE", "users/"+v.id, nil, 204)
	v.send("GET", "session", nil, 401)
}
