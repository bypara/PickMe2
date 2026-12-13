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
	"github.com/bypara/PickMe2/internal/rpc"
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
	tlsConfig, err := platform.Identity()
	if err != nil {
		return err
	}
	peers := rpc.Clients{}
	clients := make(map[string]pb.HealthClient)
	for _, name := range platform.Services {
		conn, err := platform.Dial(tlsConfig, name)
		if err != nil {
			return err
		}
		defer conn.Close()
		peers[name] = conn
		clients[name] = pb.NewHealthClient(conn)
	}
	srv := &http.Server{
		Addr: ":8080", Handler: gateway.New(clients, peers),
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
