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

// В учебной версии одно состояние на диспетчера. У каждого сервиса своя БД.
type database interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Store struct{ db database }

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
	_, err = db.Exec(bg, "CREATE TABLE IF NOT EXISTS dispatchers (login text PRIMARY KEY, state jsonb NOT NULL)")
	Must(err)
	return &Store{db}
}

func (s *Store) Load(owner string, dest any) error {
	return s.db.QueryRow(bg, "SELECT COALESCE((SELECT state FROM dispatchers WHERE login=$1),'{}'::jsonb)", owner).Scan(dest)
}

func (s *Store) Owners() []string {
	rows, err := s.db.Query(bg, "SELECT login FROM dispatchers")
	Must(err)
	defer rows.Close()
	var list []string
	for rows.Next() {
		var name string
		Must(rows.Scan(&name))
		list = append(list, name)
	}
	Must(rows.Err())
	return list
}

func (s *Store) Save(owner string, v any) error {
	_, err := s.db.Exec(bg, "INSERT INTO dispatchers VALUES($1,$2) ON CONFLICT(login) DO UPDATE SET state=EXCLUDED.state", owner, v)
	return err
}
