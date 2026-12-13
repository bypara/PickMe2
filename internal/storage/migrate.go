// Package storage применяет миграции только к базе запущенного сервиса.
package storage

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*/*.sql
var migrations embed.FS

// Migrate использует ту же конфигурацию PG*, что и основной пул.
func Migrate(ctx context.Context, service string) error {
	dir, err := fs.Sub(migrations, "migrations/"+service)
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", "")
	if err != nil {
		return err
	}
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, dir)
	if err != nil {
		return err
	}
	if _, err = provider.Up(ctx); err != nil {
		return fmt.Errorf("миграции %s: %w", service, err)
	}
	return nil
}
