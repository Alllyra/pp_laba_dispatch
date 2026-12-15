// Package infra содержит только адаптеры PostgreSQL, Redis и Kafka.
package infra

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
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

type Store[T any] struct{ db database }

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

func Open[T any](name string) *Store[T] {
	db, err := pgxpool.NewWithConfig(bg, poolConfig(name))
	Must(err)
	_, err = db.Exec(bg, "CREATE TABLE IF NOT EXISTS dispatchers (login text PRIMARY KEY, state jsonb NOT NULL)")
	Must(err)
	return &Store[T]{db}
}

func (s *Store[T]) Load(owner string) (T, error) {
	var v T
	err := s.db.QueryRow(bg, "SELECT COALESCE((SELECT state FROM dispatchers WHERE login=$1),'{}'::jsonb)", owner).Scan(&v)
	return v, err
}

func (s *Store[T]) Owners() []string {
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

func (s *Store[T]) Save(owner string, v T) error {
	_, err := s.db.Exec(bg, "INSERT INTO dispatchers VALUES($1,$2) ON CONFLICT(login) DO UPDATE SET state=EXCLUDED.state", owner, v)
	return err
}

type Cache struct{ client *redis.Client }

func NewCache() Cache {
	return Cache{redis.NewClient(&redis.Options{Addr: "redis:6379", DialTimeout: 300 * time.Millisecond, MaxRetries: -1})}
}

func (c Cache) Get(key string) []byte { b, _ := c.client.Get(bg, key).Bytes(); return b }

func (c Cache) Put(key string, b []byte) { c.client.Set(bg, key, b, time.Minute) }

type Event struct {
	Owner, ID, Title, Status string
	Team                     []int32
	XP, Shift                int
}

var topics = []string{"mission.completed", "mission.failed", "mission.cancelled"}

func (e Event) Topic() string {
	switch e.Status {
	case "completed":
		return topics[0]
	case "failed":
		return topics[1]
	default:
		return topics[2]
	}
}

const broker = "kafka:29092"

func Publisher() func(Event) error {
	w := &kafka.Writer{Addr: kafka.TCP(broker), RequiredAcks: kafka.RequireAll, BatchTimeout: 10 * time.Millisecond}
	return publisher(w.WriteMessages)
}

func publisher(write func(context.Context, ...kafka.Message) error) func(Event) error {
	return func(e Event) error {
		b, _ := json.Marshal(e)
		return write(bg, kafka.Message{Topic: e.Topic(), Key: []byte(e.ID), Value: b})
	}
}

// Коммит после успешной записи в БД. Повторную доставку учитывают обработчики.
func Consume(group string, handle func(Event) error) {
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, GroupID: group, GroupTopics: topics, MaxWait: time.Second})
	for {
		if err := receive(r, handle); err != nil {
			log.Print(err)
			time.Sleep(time.Second)
		}
	}
}

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

func receive(r reader, handle func(Event) error) error {
	m, err := r.FetchMessage(bg)
	if err != nil {
		return err
	}
	var e Event
	if json.Unmarshal(m.Value, &e) == nil && e.ID != "" {
		for {
			err = handle(e)
			if err == nil {
				break
			}
			log.Print(err)
			time.Sleep(time.Second)
		}
	}
	return r.CommitMessages(bg, m)
}
