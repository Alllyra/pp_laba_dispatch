package infra

import (
	"context"
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/segmentio/kafka-go"
)

func TestStore(t *testing.T) {
	cfg := poolConfig("heroes_db")
	if cfg.ConnConfig.Database != "heroes_db" || cfg.ConnConfig.Host != "postgres" {
		t.Fatal("config")
	}
	db, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Store{db}
	db.ExpectQuery("SELECT login").WillReturnRows(pgxmock.NewRows([]string{"login"}).AddRow("me"))
	if names := s.Owners(); len(names) != 1 || names[0] != "me" {
		t.Fatal(names)
	}
	event := Event{ID: "11", Owner: "me"}
	db.ExpectExec("INSERT INTO dispatchers").WithArgs("me", event).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	if err = s.Save("me", event); err != nil {
		t.Fatal(err)
	}
	db.ExpectQuery("SELECT COALESCE").WithArgs("me").WillReturnRows(pgxmock.NewRows([]string{"state"}).AddRow(event))
	var v Event
	err = s.Load("me", &v)
	if err != nil || v.ID != "11" {
		t.Fatal(v, err)
	}
	if err = db.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type fakeBroker struct {
	m       kafka.Message
	err     error
	commits int
}

func (b *fakeBroker) FetchMessage(context.Context) (kafka.Message, error) { return b.m, b.err }

func (b *fakeBroker) CommitMessages(context.Context, ...kafka.Message) error { b.commits++; return nil }

func TestDelivery(t *testing.T) {
	b := &fakeBroker{}
	b.m = message(Event{Owner: "alex", Status: "completed", ID: "33"})
	if string(b.m.Key) != "33" || b.m.Topic != "mission.completed" {
		t.Fatal("wrong key or topic")
	}
	attempts := 0
	err := receive(b, func(e Event) error {
		if e.Owner != "alex" || b.commits > 0 {
			t.Fatal(e)
		}
		attempts++
		if attempts == 1 {
			return errors.New("temporary failure")
		}
		return nil
	})
	if err != nil || b.commits != 1 || attempts != 2 {
		t.Fatal(err)
	}
	b.m.Value = []byte("invalid")
	receive(b, nil)
	b.err = errors.New("fetch")
	if receive(b, nil) == nil || b.commits != 2 {
		t.Fatal("unexpected commit")
	}
}
