//go:build e2e

// Package tests запускает тестовый проект с отдельными томами и случайными портами.
package tests

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type obj = map[string]any

type stack struct {
	t                  *testing.T
	name, api, mailbox string
}

func (s *stack) command(args ...string) *exec.Cmd {
	base := []string{"compose", "-p", s.name, "-f", "compose.yaml", "-f", "compose.dev.yaml"}
	cmd := exec.Command("docker", append(base, args...)...)
	cmd.Dir = ".."
	cmd.Env = append(os.Environ(), "WEB_PORT=0", "MAILBOX_PORT=0", "COOKIE_SECURE=false")
	return cmd
}

func (s *stack) docker(args ...string) string {
	s.t.Helper()
	b, err := s.command(args...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			s.t.Log(string(exit.Stderr))
		}
		s.t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func (s *stack) sql(db, query string) string {
	s.t.Helper()
	return s.docker("exec", "-T", "postgres", "psql", "-U", "postgres", "-d", db+"_db", "-At", "-v", "ON_ERROR_STOP=1", "-c", query)
}

func newStack(t *testing.T) *stack {
	t.Helper()
	s := &stack{t: t, name: "pickme2test" + strings.ToLower(rand.Text()[:10])}
	// Очистка касается только проекта со случайным именем, созданного этим тестом.
	t.Cleanup(func() { s.docker("down", "--volumes", "--remove-orphans", "--rmi", "local") })
	s.docker("up", "--build", "--wait", "--wait-timeout", "120", "--scale", "mailbox=0")
	s.api = "http://" + s.docker("port", "web", "80") + "/api/"
	return s
}

type browser struct {
	*stack
	client              *http.Client
	email, password, id string
}

func (s *stack) browser(label string) *browser {
	jar, err := cookiejar.New(nil)
	require.NoError(s.t, err)
	return &browser{stack: s, client: &http.Client{Jar: jar, Timeout: 12 * time.Second}, email: label + "@example.test", password: rand.Text()}
}

func (b *browser) send(method, path string, body obj, want int) obj {
	b.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(b.t, err)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, b.api+path, reader)
	require.NoError(b.t, err)
	req.Header.Set("Content-Type", "application/json")
	response, err := b.client.Do(req)
	require.NoError(b.t, err)
	defer response.Body.Close()
	require.Equal(b.t, want, response.StatusCode, "%s %s", method, path)
	if want == 204 {
		return nil
	}
	var result obj
	require.NoError(b.t, json.NewDecoder(response.Body).Decode(&result))
	return result
}
func (b *browser) get(path string) obj { b.t.Helper(); return b.send("GET", path, nil, 200) }

func (b *browser) code() string {
	b.t.Helper()

	var value string
	require.Eventually(b.t, func() bool {
		res, err := b.client.Get(b.mailbox)
		if err != nil {
			return false
		}
		defer res.Body.Close()
		var letters map[string][]struct{ Text string }
		if json.NewDecoder(res.Body).Decode(&letters) != nil {
			return false
		}
		list := letters[b.email]
		for i := len(list) - 1; i >= 0; i-- {
			if v := regexp.MustCompile(`[0-9]{6}`).FindString(list[i].Text); v != "" {
				value = v
				return true
			}
		}
		return false
	}, 20*time.Second, time.Millisecond*250, "не получено письмо")

	return value
}

func (b *browser) register() string {
	u := b.send("POST", "register", obj{"email": b.email, "password": b.password, "full_name": "Test Volunteer"}, 201)
	require.Equal(b.t, "volunteer", u["role"])
	b.id = u["id"].(string)
	return u["challenge_id"].(string)
}

func (b *browser) confirmRegistration(id string) {
	code := b.code()
	b.send("POST", "email-verification/confirm", obj{"challenge_id": id, "code": code}, 200)
	b.send("GET", "me", nil, 401)
	b.login()
}

func (b *browser) login() {
	b.t.Helper()
	id := b.send("POST", "login", obj{"email": b.email, "password": b.password}, 202)["challenge_id"].(string)
	b.waitDelivery(id)
	args := obj{"challenge_id": id, "code": b.code()}
	b.send("POST", "login/confirm", args, 200)
	require.Equal(b.t, b.id, b.get("me")["id"])
	b.send("POST", "login/confirm", args, 422)
}

func (b *browser) waitDelivery(id string) {
	b.t.Helper()
	// Ждём именно новое письмо, даже если в ящике остались предыдущие коды.
	require.Eventually(b.t, func() bool {
		return b.sql("email", fmt.Sprintf("SELECT count(*) FROM email_messages WHERE idempotency_key='verification/verification:code:%s:1' AND status='sent'", id)) == "1"
	}, 15*time.Second, 500*time.Millisecond)
}
