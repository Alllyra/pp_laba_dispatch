package repository

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"

	"sdn/api"
	"sdn/internal/hero/model"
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

func TestTeam(t *testing.T) {
	db, r := setup(t)
	db.ExpectQuery("FROM heroes").
		WithArgs("sam").
		WillReturnRows(pgxmock.NewRows(strings.Fields("id name bravery strength mobility charisma intelligence bonus power mission ready xp points version")).
			AddRow(int32(1), "Leo", int32(1), int32(2), int32(3), int32(4), int32(5), int32(2), "Fly", "abc", int64(10), int32(15), int32(0), 4))
	team, err := r.Load("sam")
	if err != nil || team.Version != 4 || len(team.Heroes) != 1 {
		t.Fatal(team, err)
	}
	h := team.Heroes[0]
	if h.Mission != "abc" || !slices.Equal(h.Stats, []int32{1, 2, 3, 4, 5}) {
		t.Fatal(h)
	}
	db.ExpectBegin()
	db.ExpectExec("DELETE FROM heroes").
		WithArgs("sam").
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	db.ExpectExec("INSERT INTO heroes").
		WithArgs("sam", h.Id, h.Name, h.Stats[0], h.Stats[1], h.Stats[2], h.Stats[3], h.Stats[4], h.Bonus, h.Power, h.Mission, h.Ready, h.Xp, h.Points, 4).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	db.ExpectCommit()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	if err := r.Save("sam", team); err != nil {
		t.Fatal(err)
	}
}

func TestTeamRollback(t *testing.T) {
	db, r := setup(t)
	db.ExpectBegin()
	db.ExpectExec("DELETE FROM heroes").
		WithArgs("sam").
		WillReturnResult(pgxmock.NewResult("DELETE", 8))
	fail := errors.New("duplicate hero")
	h := &api.Hero{Id: 1, Stats: make([]int32, 5)}
	db.ExpectExec("INSERT INTO heroes").
		WithArgs("sam", h.Id, h.Name, h.Stats[0], h.Stats[1], h.Stats[2], h.Stats[3], h.Stats[4], h.Bonus, h.Power, h.Mission, h.Ready, h.Xp, h.Points, 0).
		WillReturnError(fail)
	db.ExpectRollback()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	if err := r.Save("sam", model.Team{Heroes: []*api.Hero{h}}); !errors.Is(err, fail) {
		t.Fatal(err)
	}
}
