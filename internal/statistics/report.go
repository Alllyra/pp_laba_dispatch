package statistics

import (
	"sdn/internal/infra"
)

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
