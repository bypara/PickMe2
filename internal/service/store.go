package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bypara/PickMe2/internal/rpc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Store предоставляет репозиторию подключения и параметры пагинации
// без полей формы, секретного ключа и клиентов gRPC.
type Store struct {
	context.Context
	DB            *pgxpool.Pool
	Cache         *redis.Client
	limit, cursor string
}

// Store ограничивает зависимости запросов к хранилищам.
func (r *Request) Store() Store {
	return Store{Context: r.Context, DB: r.DB, Cache: r.Cache, limit: r.Get("limit"), cursor: r.Get("cursor")}
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// DBError преобразует известные ошибки PostgreSQL в публичные ошибки API.
func DBError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return Missing()
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505", "23P01", "40001":
			return Conflict()
		case "23514", "22P02", "22007", "22008", "22003", "23502":
			return Invalid("value")
		}
	}
	return err
}

// RowValues читает строку, сохраняя bigint-идентификаторы в строковом формате.
func RowValues(row pgx.CollectableRow) (rpc.Data, error) {
	m, err := pgx.RowToMap(row)
	if err != nil {
		return nil, err
	}
	for _, col := range row.FieldDescriptions() {
		k := col.Name
		if m[k] == nil {
			continue
		}
		if k == "id" || strings.HasSuffix(k, "_id") || k == "created_by" || k == "completed_by" {
			m[k] = fmt.Sprint(m[k])
		}
		if t, ok := m[k].(time.Time); ok {
			if col.DataTypeOID == pgtype.DateOID {
				m[k] = t.Format(time.DateOnly)
			} else {
				m[k] = t.UTC().Format(time.RFC3339Nano)
			}
		}
	}
	return m, nil
}
func one(ctx context.Context, q queryer, sql string, args ...any) (rpc.Data, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, DBError(err)
	}
	m, err := pgx.CollectOneRow(rows, RowValues)
	return m, DBError(err)
}

// One возвращает первую строку или ошибку отсутствия записи.
func (db Store) One(sql string, args ...any) (rpc.Data, error) { return one(db, db.DB, sql, args...) }

// Limit проверяет запрошенный размер страницы.
func (db Store) Limit() (int, error) {
	limit := 25
	if s := db.limit; s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return 0, Invalid("limit")
		}
		limit = n
	}
	return limit, nil
}

// List добавляет курсор и сортировку к запросу с WHERE без ORDER BY.
func (db Store) List(sql string, args ...any) (rpc.Data, error) {
	limit, err := db.Limit()
	if err != nil {
		return nil, err
	}
	if id := db.cursor; id != "" {
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil || n <= 0 {
			return nil, Invalid("cursor")
		}
		args = append(args, n)
		sql += fmt.Sprintf(" AND id < $%d", len(args))
	}
	sql += fmt.Sprintf(" ORDER BY id DESC LIMIT %d", limit+1)
	rows, err := db.DB.Query(db, sql, args...)
	if err != nil {
		return nil, DBError(err)
	}
	items, err := pgx.CollectRows(rows, RowValues)
	if err != nil {
		return nil, DBError(err)
	}
	return Page(items, limit), nil
}

// Page формирует страницу и курсор по дополнительной строке выборки.
func Page(items []rpc.Data, limit int) rpc.Data {
	res := rpc.Data{"next_cursor": nil}
	if len(items) > limit {
		items = items[:limit]
		res["next_cursor"] = items[limit-1]["id"]
	}
	if items == nil {
		items = []rpc.Data{}
	}
	res["items"] = items
	return res
}

// Exec проверяет, что команда изменила хотя бы одну строку.
func (db Store) Exec(sql string, args ...any) error {
	result, err := db.DB.Exec(db, sql, args...)
	if err != nil {
		return DBError(err)
	}
	if result.RowsAffected() == 0 {
		return Missing()
	}
	return nil
}
