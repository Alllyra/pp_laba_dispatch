package repository

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"

	"sdn/internal/infra"
	"sdn/internal/statistics/model"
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

func TestReport(t *testing.T) {
	db, r := setup(t)
	db.ExpectQuery("FROM mission_events").
		WithArgs("sam").
		WillReturnRows(pgxmock.NewRows(strings.Fields("id title status xp shift team")).
			AddRow("abc", "Cat", "completed", 50, 1, []int32{2}))
	db.ExpectQuery("FROM hero_ratings").
		WithArgs("sam").
		WillReturnRows(pgxmock.NewRows(strings.Fields("id total success")).
			AddRow(int32(2), 1, 1))
	report, err := r.Load("sam")
	if err != nil || len(report.History) != 1 || !slices.Equal(report.History[0].Team, []int32{2}) || report.Ranking[2].Success != 1 {
		t.Fatal(report, err)
	}
	db.ExpectBegin()
	db.ExpectExec("INSERT INTO mission_events").
		WithArgs("sam", "abc", "Cat", "completed", 50, 1).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectExec("INSERT INTO event_heroes").
		WithArgs("sam", "abc", int32(2)).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectExec("INSERT INTO hero_ratings").
		WithArgs("sam", int32(2), 1, 1).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectCommit()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	if err := r.Save("sam", report); err != nil {
		t.Fatal(err)
	}
}

func TestReportRollback(t *testing.T) {
	db, r := setup(t)
	var report model.Report
	report.Add(infra.Event{Owner: "sam", ID: "abc", Title: "Cat", Status: "completed", XP: 50, Shift: 1, Team: []int32{2}})
	db.ExpectBegin()
	db.ExpectExec("INSERT INTO mission_events").
		WithArgs("sam", "abc", "Cat", "completed", 50, 1).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectExec("INSERT INTO event_heroes").
		WithArgs("sam", "abc", int32(2)).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	fail := errors.New("rating update failed")
	db.ExpectExec("INSERT INTO hero_ratings").WithArgs("sam", int32(2), 1, 1).WillReturnError(fail)
	db.ExpectRollback()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	if err := r.Save("sam", report); !errors.Is(err, fail) {
		t.Fatal(err)
	}
}
