package repository

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"

	"sdn/internal/incident/model"
	"sdn/internal/infra"
)

func setup(t *testing.T) (pgxmock.PgxPoolIface, Repository) {
	t.Helper()
	db, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer db.Close()
		if err := db.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})
	return db, New(db)
}

func TestLoadOffline(t *testing.T) {
	db, r := setup(t)
	offline := errors.New("offline")
	db.ExpectQuery("SELECT").WithArgs("sam").WillReturnError(offline)
	if _, err := r.Load("sam"); !errors.Is(err, offline) {
		t.Fatal(err)
	}
}

func TestAccount(t *testing.T) {
	db, r := setup(t)
	db.ExpectQuery("SELECT login").WillReturnRows(pgxmock.NewRows([]string{"login"}).AddRow("sam"))
	names, err := r.Owners()
	if err != nil || !slices.Equal(names, []string{"sam"}) {
		t.Fatal(names, err)
	}
	db.ExpectQuery("FROM dispatchers JOIN shifts").
		WithArgs("sam").
		WillReturnRows(pgxmock.NewRows(strings.Fields("hash id number status paused next exhausted")).
			AddRow([]byte("hash"), int64(5), 2, "active", int64(0), int64(80), false))
	db.ExpectQuery("FROM calls").
		WithArgs(int64(5)).
		WillReturnRows(pgxmock.NewRows(strings.Fields("id title text district level status source until chance xp b s m c i team")).
			AddRow("abc", "Cat", "Tree", "Park", 1, "running", "local", int64(70), 80, 0, int32(1), int32(2), int32(3), int32(4), int32(5), []int32{3}))
	db.ExpectQuery("FROM pending_events").
		WithArgs("sam").
		WillReturnRows(pgxmock.NewRows(strings.Fields("id title status xp shift team")).
			AddRow("xyz", "Dog", "completed", 50, 1, []int32{2}))
	a, err := r.Load("sam")
	if err != nil || a.Shift.Number != 2 || len(a.Shift.Calls) != 1 || len(a.Pending) != 1 {
		t.Fatal(a, err)
	}
	call := a.Shift.Calls[0]
	if !slices.Equal(call.Team, []int32{3}) || call.Need != [5]int32{1, 2, 3, 4, 5} || a.Pending[0].Owner != "sam" {
		t.Fatal(call, a.Pending)
	}
	db.ExpectBegin()
	db.ExpectExec("INSERT INTO dispatchers").
		WithArgs("sam", a.Hash).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectQuery("INSERT INTO shifts").
		WithArgs("sam", 2, "active", int64(0), int64(80), false).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).
			AddRow(int64(5)))
	db.ExpectExec("DELETE FROM calls").
		WithArgs(int64(5)).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	db.ExpectExec("INSERT INTO calls").
		WithArgs("abc", int64(5), "Cat", "Tree", "Park", 1, "running", "local", int64(70), 80, 0, int32(1), int32(2), int32(3), int32(4), int32(5)).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectExec("INSERT INTO call_heroes").
		WithArgs("abc", int32(3)).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectExec("DELETE FROM pending_events").
		WithArgs("sam").
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	db.ExpectExec("INSERT INTO pending_events").
		WithArgs("xyz", "sam", "Dog", "completed", 50, 1, []int32{2}).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	a.Pending = append(a.Pending, infra.Event{ID: "empty", Status: "cancelled", Shift: 2})
	db.ExpectExec("INSERT INTO pending_events").
		WithArgs("empty", "sam", "", "cancelled", 0, 2, []int32{}).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectCommit()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	if err := r.Save("sam", a); err != nil {
		t.Fatal(err)
	}
}

func TestShiftRollback(t *testing.T) {
	db, r := setup(t)
	db.ExpectBegin()
	hash := []byte("original")
	db.ExpectExec("INSERT INTO dispatchers").
		WithArgs("sam", hash).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectQuery("INSERT INTO shifts").
		WithArgs("sam", 0, "", int64(0), int64(0), false).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).
			AddRow(int64(5)))
	db.ExpectExec("DELETE FROM calls").
		WithArgs(int64(5)).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	fail := errors.New("cannot save pending events")
	db.ExpectExec("DELETE FROM pending_events").WithArgs("sam").WillReturnError(fail)
	db.ExpectRollback()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	if err := r.Save("sam", model.Account{Hash: hash}); !errors.Is(err, fail) {
		t.Fatal(err)
	}
}
