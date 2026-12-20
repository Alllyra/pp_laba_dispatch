package infra

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgxpool"
)

var bg = context.Background()

func Must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type Store interface {
	Begin(context.Context) (pgx.Tx, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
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

func Open(name string) *pgxpool.Pool {
	db, err := pgxpool.NewWithConfig(bg, poolConfig(name))
	Must(err)
	return db
}
