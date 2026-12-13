// Команда mailbox имитирует HTTP API почты только в отдельном локальном окружении.
package main

import (
	"crypto/rand"
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"time"
)

type letter struct {
	To      []string  `json:"to"`
	Text    string    `json:"text"`
	Subject string    `json:"subject"`
	Expiry  time.Time `json:"-"`
}

func main() {
	var mu sync.Mutex
	box := map[string][]letter{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /emails", func(w http.ResponseWriter, r *http.Request) {
		var m letter
		if r.Header.Get("Authorization") != "Bearer local" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&m) != nil || len(m.To) != 1 {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		m.Expiry = time.Now().Add(10 * time.Minute)
		box[m.To[0]] = append(box[m.To[0]], m)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": rand.Text()})
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// Только тестовые адреса и контур без ключа Resend.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "localhost" && host != "127.0.0.1") {
			w.WriteHeader(403)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		for key, messages := range box {
			for len(messages) > 0 && time.Now().After(messages[0].Expiry) {
				messages[0] = letter{}
				messages = messages[1:]
			}
			if len(messages) == 0 {
				delete(box, key)
			} else {
				box[key] = messages
			}
		}
		_ = json.NewEncoder(w).Encode(box)
	})
	srv := http.Server{Addr: ":8025", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
