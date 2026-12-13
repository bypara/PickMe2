// Команда gateway обслуживает публичное HTTP API за Nginx.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/bypara/PickMe2/internal/gateway"
	"github.com/bypara/PickMe2/internal/platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	ctx, stop := platform.ShutdownContext()
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("ошибка Gateway", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	clients := make(map[string]pb.HealthClient)
	for _, name := range platform.Services {
		// Незашифрованный транспорт предназначен только для локальной сети Compose.
		conn, err := grpc.NewClient(name+":9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return err
		}
		defer conn.Close()
		clients[name] = pb.NewHealthClient(conn)
	}
	srv := &http.Server{
		Addr: ":8080", Handler: gateway.New(clients),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: time.Minute,
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(timeout); err != nil {
			_ = srv.Close()
		}
	}()
	slog.Info("Gateway запущен", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-done
	return nil
}
