package backend

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/platform"
	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type data = rpc.Data
type app struct {
	db     *pgxpool.Pool
	cache  *redis.Client
	peers  rpc.Clients
	secret []byte
	name   string
}
type request struct {
	context.Context
	*app
	method, id, caller string
	in, user           data
	photo              []byte
}
type operation struct {
	access string
	run    func(*request) (data, error)
}

var methods = map[string]operation{}
var workers = map[string][]func(context.Context, *app){}

func handle(method, access string, run func(*request) (data, error)) {
	if _, ok := methods[method]; ok {
		panic("duplicate: " + method)
	}
	methods[method] = operation{access, run}
}

// Register подключает обработчики выбранного сервиса и запускает его фоновые задачи.
func Register(ctx context.Context, srv *grpc.Server, name string, pool *pgxpool.Pool, cache *redis.Client, peers rpc.Clients) error {
	a := &app{name: name, db: pool, cache: cache, peers: peers}
	if slices.Contains([]string{"sessions", "verification", "email"}, name) {
		key, err := os.ReadFile("/identity/secret")
		if err != nil || len(key) != 32 {
			return errors.New("не задан ключ сервиса")
		}
		a.secret = key
	}
	rpc.Register(srv, name, a.process)
	for _, work := range workers[name] {
		go work(ctx, a)
	}
	return nil
}

func (a *app) process(ctx context.Context, method, id string, in data, photo []byte) (data, error) {
	op, ok := methods[method]
	if !ok {
		return nil, rpc.Fail(503, "Метод ещё не подключён.")
	}
	r := &request{Context: ctx, app: a, method: method, id: id, caller: platform.Caller(ctx), in: in, photo: photo}
	if r.caller == "" {
		return nil, denied()
	}
	if op.access == "member" || op.access == "admin" {
		user, err := r.call("sessions", "ValidateSession", "", nil)
		if err != nil {
			return nil, err
		}
		r.user = user
		if op.access == "admin" && !r.admin() {
			return nil, denied()
		}
	} else if !slices.Contains(strings.Fields(op.access), r.caller) {
		return nil, denied()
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

func (r *request) call(name, method, id string, in data) (data, error) {
	return r.peers.Call(r, name, method, id, in, nil)
}
func (r *request) meta(k string) string {
	v := metadata.ValueFromIncomingContext(r, k)
	if len(v) > 0 {
		return v[0]
	}
	return ""
}
func text(m data, k string) string     { v, _ := m[k].(string); return v }
func number(m data, k string) int64    { v, _ := strconv.ParseInt(fmt.Sprint(m[k]), 10, 64); return v }
func (r *request) get(k string) string { return strings.TrimSpace(text(r.in, k)) }
func (r *request) uid() string         { return text(r.user, "id") }
func (r *request) admin() bool         { return text(r.user, "role") == "admin" }
func denied() error                    { return rpc.Fail(403, "Недостаточно прав.") }
func missing() error                   { return rpc.Fail(404, "Запись не найдена.") }
func conflict() error {
	return rpc.Fail(409, "Действие недоступно в текущем состоянии.")
}
func invalid(field string) error {
	p := rpc.Fail(422, "Проверьте поля формы.")
	p.Fields = map[string]string{field: "Проверьте значение."}
	return p
}
func timestamp(v string) (time.Time, error) {
	return time.Parse(time.RFC3339, v)
}
