// Команда service запускает один gRPC-сервис по имени из Compose.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"slices"
	"time"

	"github.com/bypara/PickMe2/internal/platform"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/bypara/PickMe2/internal/service"
	"github.com/bypara/PickMe2/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func main() {
	if len(os.Args) != 2 || !slices.Contains(platform.Services, os.Args[1]) {
		slog.Error("ожидается имя сервиса", "services", platform.Services)
		os.Exit(2)
	}
	ctx, stop := platform.ShutdownContext()
	defer stop()
	if err := run(ctx, os.Args[1]); err != nil {
		slog.Error("ошибка запуска", "service", os.Args[1], "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, name string) error {
	var pool *pgxpool.Pool
	var client *redis.Client
	checks := &healthServer{name: name}
	if name != "sessions" {
		if err := storage.Migrate(ctx, name); err != nil {
			return err
		}
		// У каждого процесса только свой набор PG* из Compose.
		cfg, err := pgxpool.ParseConfig("")
		if err != nil {
			return errors.New("проверьте параметры PostgreSQL")
		}
		cfg.MaxConns = 5
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			return errors.New("не удалось создать пул PostgreSQL")
		}
		defer pool.Close()
		checks.probes = append(checks.probes, pool.Ping)
	}
	if name == "sessions" || name == "verification" {
		client = redis.NewClient(&redis.Options{
			Addr: os.Getenv("REDIS_ADDR"), Username: name, Password: os.Getenv("REDIS_PASSWORD"),
			// Ждём Redis меньше общего срока RPC и не повторяем записи автоматически.
			DisableIdentity: true, ContextTimeoutEnabled: true, MaxRetries: -1,
			DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second,
		})
		defer client.Close()
		checks.probes = append(checks.probes, func(ctx context.Context) error { return client.Ping(ctx).Err() })
	}
	ln, err := net.Listen("tcp", ":9090")
	if err != nil {
		return fmt.Errorf("gRPC: %w", err)
	}
	tlsConfig, err := platform.Identity()
	if err != nil {
		return err
	}
	srv := grpc.NewServer(grpc.Creds(credentials.NewTLS(tlsConfig)), grpc.MaxRecvMsgSize(platform.MaxRPC))
	pb.RegisterHealthServer(srv, checks)
	peers := rpc.Clients{}
	for _, peer := range platform.Services {
		if name == peer {
			continue
		}
		conn, err := platform.Dial(tlsConfig, peer)
		if err != nil {
			return err
		}
		defer conn.Close()
		peers[peer] = conn
	}
	var module service.Module
	modules[name](&module)
	app := &service.App{Name: name, DB: pool, Cache: client, Peers: peers}
	if err := module.Start(ctx, srv, app); err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		timer := time.AfterFunc(5*time.Second, srv.Stop)
		defer timer.Stop()
		srv.GracefulStop()
	}()
	slog.Info("gRPC запущен", "service", name, "addr", ln.Addr().String())
	return srv.Serve(ln)
}

type healthServer struct {
	pb.UnimplementedHealthServer
	name   string
	probes []func(context.Context) error
}

// Check проверяет текущее соединение со всеми хранилищами данного сервиса.
func (h *healthServer) Check(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	if req.Service != "" && req.Service != h.name {
		return nil, status.Error(codes.NotFound, "unknown service")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	for _, ping := range h.probes {
		if err := ping(ctx); err != nil {
			return &pb.HealthCheckResponse{Status: pb.HealthCheckResponse_NOT_SERVING}, nil
		}
	}
	return &pb.HealthCheckResponse{Status: pb.HealthCheckResponse_SERVING}, nil
}
