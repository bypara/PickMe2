// Package gateway связывает HTTP-маршруты с внутренними gRPC-сервисами.
package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/bypara/PickMe2/internal/rpc"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
	pb "google.golang.org/grpc/health/grpc_health_v1"
)

// New создаёт HTTP API с проверкой источника запросов на изменение данных.
func New(clients map[string]pb.HealthClient, backends ...rpc.Clients) http.Handler {
	mux := http.NewServeMux()
	if len(backends) > 0 {
		api{backends[0]}.register(mux)
	}
	mux.HandleFunc("GET /api/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, spec())
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/ready", func(w http.ResponseWriter, r *http.Request) {
		// Один общий срок ограничивает ожидание даже при отказе нескольких сервисов.
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		group, ctx := errgroup.WithContext(ctx)
		for name, client := range clients {
			group.Go(func() error {
				resp, err := client.Check(ctx, &pb.HealthCheckRequest{Service: name})
				if err != nil {
					return err
				}
				if resp.GetStatus() != pb.HealthCheckResponse_SERVING {
					return errors.New("service not serving")
				}
				return nil
			})
		}
		if err := group.Wait(); err != nil || len(clients) == 0 {
			writeError(w, http.StatusServiceUnavailable, "not_ready", "Сервисы временно недоступны.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Маршрут не найден.")
	})
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusForbidden, "cross_origin", "Источник запроса отклонён.")
	}))
	return protection.Handler(mux)
}

func writeError(w http.ResponseWriter, code int, key, message string) {
	writeJSON(w, code, map[string]any{"error": map[string]string{"code": key, "message": message}})
}

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
