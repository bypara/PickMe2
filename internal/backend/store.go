package backend

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func dbError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return missing()
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505", "23P01", "40001":
			return conflict()
		case "23514", "22P02", "22007", "22008", "22003", "23502":
			return invalid("value")
		}
	}
	return err
}

// Идентификаторы bigint всегда возвращаем строками, включая поля связей.
func rowValues(row pgx.CollectableRow) (data, error) {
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
func one(ctx context.Context, q queryer, sql string, args ...any) (data, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, dbError(err)
	}
	m, err := pgx.CollectOneRow(rows, rowValues)
	return m, dbError(err)
}
func (r *request) one(sql string, args ...any) (data, error) { return one(r, r.db, sql, args...) }

func (r *request) limit() (int, error) {
	limit := 25
	if s := r.get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return 0, invalid("limit")
		}
		limit = n
	}
	return limit, nil
}

// Базовый запрос заканчивается WHERE с условием без ORDER BY.
func (r *request) list(sql string, args ...any) (data, error) {
	limit, err := r.limit()
	if err != nil {
		return nil, err
	}
	if id := r.get("cursor"); id != "" {
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil || n <= 0 {
			return nil, invalid("cursor")
		}
		args = append(args, n)
		sql += fmt.Sprintf(" AND id < $%d", len(args))
	}
	sql += fmt.Sprintf(" ORDER BY id DESC LIMIT %d", limit+1)
	rows, err := r.db.Query(r, sql, args...)
	if err != nil {
		return nil, dbError(err)
	}
	items, err := pgx.CollectRows(rows, rowValues)
	if err != nil {
		return nil, dbError(err)
	}
	return page(items, limit), nil
}
func page(items []data, limit int) data {
	res := data{"next_cursor": nil}
	if len(items) > limit {
		items = items[:limit]
		res["next_cursor"] = items[limit-1]["id"]
	}
	if items == nil {
		items = []data{}
	}
	res["items"] = items
	return res
}
func (r *request) exec(sql string, args ...any) error {
	result, err := r.db.Exec(r, sql, args...)
	if err != nil {
		return dbError(err)
	}
	if result.RowsAffected() == 0 {
		return missing()
	}
	return nil
}
