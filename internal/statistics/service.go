package statistics

import (
	"net/http"

	"sdn/internal/infra"
)

type reportStore struct{ db *infra.Store }

func (s reportStore) Load(owner string) (Report, error) {
	var report Report
	err := s.db.Load(owner, &report)
	return report, err
}

func (s reportStore) Save(owner string, report Report) error {
	return s.db.Save(owner, report)
}

func Run() {
	s := stats{reportStore{infra.Open("statistics_db")}}
	go infra.Consume("statistics", s.record)
	http.HandleFunc("GET /report", s.report)
	infra.Must(http.ListenAndServe(":8081", nil))
}
