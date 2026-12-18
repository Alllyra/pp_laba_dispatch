package infra

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var bg = context.Background()

func Must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type database interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Store struct{ db database }

func (s *Store) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return s.db.Exec(ctx, query, args...)
}

func (s *Store) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return s.db.Query(ctx, query, args...)
}

func (s *Store) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return s.db.QueryRow(ctx, query, args...)
}

func poolConfig(database string) *pgxpool.Config {
	cfg, err := pgxpool.ParseConfig("")
	Must(err)
	cfg.ConnConfig.Host = "postgres"
	cfg.ConnConfig.User = "sdn_admin"
	cfg.ConnConfig.Password = os.Getenv("POSTGRES_PASSWORD")
	cfg.ConnConfig.Database = database
	cfg.ConnConfig.TLSConfig = nil
	cfg.ConnConfig.Fallbacks = nil
	return cfg
}

func Open(name string) *Store {
	db, err := pgxpool.NewWithConfig(bg, poolConfig(name))
	Must(err)
	return &Store{db}
}
