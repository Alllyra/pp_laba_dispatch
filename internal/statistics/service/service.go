package service

import (
	"net/http"

	"sdn/internal/infra"
	statisticsrepo "sdn/internal/statistics/repository"
)

type reportStore struct {
	db interface {
		Load(string) (Report, error)
		Save(string, Report) error
	}
}

// состояние пользователя
func (s reportStore) Load(owner string) (Report, error) {
	return s.db.Load(owner)
}

// сохранение состоян пользователя
func (s reportStore) Save(owner string, report Report) error {
	return s.db.Save(owner, report)
}

func Run() {
	s := stats{reportStore{statisticsrepo.NewReportRepository(infra.Open("statistics_db"))}}
	go infra.Consume("statistics", s.record)
	http.HandleFunc("GET /report", s.report)
	infra.Must(http.ListenAndServe(":8081", nil))
}
