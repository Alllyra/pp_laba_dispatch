package model

import (
	"sdn/internal/infra"
)

type Score struct{ Total, Success int }

type Report struct {
	History []infra.Event
	Ranking map[int32]Score
}

func (r *Report) Add(e infra.Event) bool {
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
