package gateway

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bypara/PickMe2/internal/rpc"
)

func TestInputValidation(t *testing.T) {
	for _, tc := range []struct {
		method, body string
		status       int
	}{
		{"Register", `{"full_name":"Test","email":"a@example.test","password":"testing12345","role":"admin"}`, 422},
		{"CreateCareTask", `{"title":"Уход","created_by":"1"}`, 422},
		{"CreateShift", `{"user_id":"5","planned_start":"broken","planned_end":"2026-01-02T10:00:00Z"}`, 422},
		{"ConfirmLogin", `{"code":"012345","challenge_id":"a"}`, 200},
		{"ConfirmLogin", `{"code":123456,"challenge_id":"a"}`, 422},
		{"UpdateUser", `{"email_reminders":false}`, 200},
		{"UpdateUser", `{"role":null}`, 422},
		{"UpdateUser", `{}{}`, 400},
		{"Register", strings.Repeat("x", 17000), 413},
	} {
		t.Run(tc.method, func(t *testing.T) {
			for _, route := range routes {
				if route.rpc != tc.method {
					continue
				}
				req := httptest.NewRequest(route.method, "/", strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
				_, _, err := readInput(httptest.NewRecorder(), req, route)
				code := 200
				if err != nil {
					code = rpc.Public(err).Status
				}
				if code != tc.status {
					t.Fatalf("status %d, want %d", code, tc.status)
				}
				return
			}
			t.Fatal("missing route")
		})
	}
}
