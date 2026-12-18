package service

import (
	"sdn/internal/infra"
)

type storage interface {
	Load(string) (Report, error)
	Save(string, Report) error
}

type stats struct{ db storage }

// добавление события в отчет
func (s stats) record(e infra.Event) error {
	r, err := s.db.Load(e.Owner)
	if err != nil || !r.Add(e) {
		return err
	}
	return s.db.Save(e.Owner, r)
}
