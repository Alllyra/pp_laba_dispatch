package main

import (
	"encoding/json"
	"net/http"

	"sdn/internal/infra"
)

type Score struct{ Total, Success int }

type Report struct {
	History []infra.Event
	Ranking map[int32]Score
}

func (r *Report) add(e infra.Event) bool {
	for _, old := range r.History {
		if old.ID == e.ID {
			return false
		}
	}
	r.History = append(r.History, e)
	if r.Ranking == nil {
		r.Ranking = map[int32]Score{}
	}
	if e.Status == "cancelled" {
		return true
	}
	for _, id := range e.Team {
		score := r.Ranking[id]
		score.Total++
		if e.Status == "completed" {
			score.Success++
		}
		r.Ranking[id] = score
	}
	return true
}

type storage interface {
	Load(string) (Report, error)
	Save(string, Report) error
}

type stats struct{ db storage }

func (s stats) record(e infra.Event) error {
	r, err := s.db.Load(e.Owner)
	if err != nil || !r.add(e) {
		return err
	}
	return s.db.Save(e.Owner, r)
}

func (s stats) report(w http.ResponseWriter, r *http.Request) {
	report, err := s.db.Load(r.URL.Query().Get("owner"))
	if err != nil {
		http.Error(w, "Ошибка статистики", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}

func main() {
	s := stats{infra.Open[Report]("statistics_db")}
	go infra.Consume("statistics", s.record)
	http.HandleFunc("GET /report", s.report)
	infra.Must(http.ListenAndServe(":8081", nil))
}
