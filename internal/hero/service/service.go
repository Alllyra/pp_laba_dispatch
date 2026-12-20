package service

import (
	"sync"
	"time"

	"sdn/internal/hero/model"
)

type Service struct {
	mu       sync.Mutex
	repo     Repository
	cache    Cache
	versions map[string]int
	now      func() int64
}

// создание начального состава суперов
func (s *Service) read(owner string) (model.Team, error) {
	t, err := s.repo.Load(owner)
	if len(t.Heroes) == 0 {
		t = initial()
	}
	return t, err
}

// сохранение команды
func (s *Service) write(owner string, t model.Team) error {
	t.Version++
	err := s.repo.Save(owner, t)
	if err == nil {
		s.versions[owner] = t.Version
	}
	return err
}

type Cache interface {
	Get(string) []byte
	Put(string, []byte)
}

type Repository interface {
	Load(string) (model.Team, error)
	Save(string, model.Team) error
}

func New(repo Repository, cache Cache) *Service {
	return &Service{repo: repo, cache: cache, versions: map[string]int{}, now: func() int64 { return time.Now().Unix() }}
}
