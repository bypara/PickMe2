// Package service предоставляет общий контекст и регистрацию gRPC-методов.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/bypara/PickMe2/internal/platform"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

// App содержит подключения и настройки одного запущенного сервиса.
type App struct {
	DB     *pgxpool.Pool
	Cache  *redis.Client
	Peers  rpc.Clients
	Secret []byte
	Name   string
}

// Request передаёт контекст вызова и проверенные сервером данные об авторе.
type Request struct {
	context.Context
	*App
	Method, ID, Caller string
	Input, User        rpc.Data
	Photo              []byte
}

type operation struct {
	access string
	run    func(*Request) (rpc.Data, error)
}

// Module хранит только методы и фоновые задачи одного gRPC-сервиса.
type Module struct {
	methods map[string]operation
	workers []func(context.Context, *App)
}

// Handle связывает RPC с политикой доступа и обработчиком.
func (m *Module) Handle(method, access string, run func(*Request) (rpc.Data, error)) {
	if m.methods == nil {
		m.methods = make(map[string]operation)
	}
	if _, ok := m.methods[method]; ok || access == "" || run == nil {
		panic("invalid RPC: " + method)
	}
	m.methods[method] = operation{access, run}
}

// Worker добавляет задачу на время работы сервиса.
func (m *Module) Worker(work func(context.Context, *App)) {
	m.workers = append(m.workers, work)
}

// Methods возвращает копию политик доступа для проверки контракта.
func (m *Module) Methods() map[string]string {
	result := make(map[string]string, len(m.methods))
	for name, op := range m.methods {
		result[name] = op.access
	}
	return result
}

// Start подключает модуль к gRPC и запускает его фоновые задачи.
func (m *Module) Start(ctx context.Context, srv *grpc.Server, a *App) error {
	if slices.Contains([]string{"sessions", "verification", "email"}, a.Name) {
		key, err := os.ReadFile("/identity/secret")
		if err != nil || len(key) != 32 {
			return errors.New("не задан ключ сервиса")
		}
		a.Secret = key
	}
	rpc.Register(srv, a.Name, m.handler(a))
	for _, work := range m.workers {
		go work(ctx, a)
	}
	return nil
}

func (m *Module) handler(a *App) rpc.Handler {
	return func(ctx context.Context, method, id string, in rpc.Data, photo []byte) (rpc.Data, error) {
		op, ok := m.methods[method]
		if !ok {
			return nil, rpc.Fail(503, "Метод ещё не подключён.")
		}
		r := &Request{Context: ctx, App: a, Method: method, ID: id, Caller: platform.Caller(ctx), Input: in, Photo: photo}
		if r.Caller == "" {
			return nil, Denied()
		}
		if op.access == "member" || op.access == "admin" {
			user, err := r.Call("sessions", "ValidateSession", "", nil)
			if err != nil {
				return nil, err
			}
			r.User = user
			if op.access == "admin" && !r.Admin() {
				return nil, Denied()
			}
		} else if !slices.Contains(strings.Fields(op.access), r.Caller) {
			return nil, Denied()
		}
		result, err := op.run(r)
		if err != nil {
			var prob *rpc.Problem
			if !errors.As(err, &prob) {
				slog.Warn("ошибка операции", "method", method, "type", fmt.Sprintf("%T", err))
			}
		}
		return result, err
	}
}
