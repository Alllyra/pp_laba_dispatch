package service

import (
	"sdn/internal/infra"
	"sdn/internal/statistics/model"
)

type storage interface {
	Load(string) (model.Report, error)
	Save(string, model.Report) error
}

type Service struct{ db storage }

func New(db storage) Service { return Service{db: db} }

// состояние пользователя
func (s Service) Report(owner string) (model.Report, error) { return s.db.Load(owner) }

// добавление события в отчет
func (s Service) Record(e infra.Event) error {
	r, err := s.Report(e.Owner)
	if err != nil || !r.Add(e) {
		return err
	}
	// сохранение состоян пользователя
	return s.db.Save(e.Owner, r)
}
