package service

import (
	"sync"
	"time"

	pb "sdn/api"
	"sdn/internal/incident/model"
	"sdn/internal/infra"
)

type Service struct {
	mu           sync.Mutex
	registration sync.Mutex
	users        map[string]*dispatcher
	sessions     map[string]string

	heroes  pb.HeroesClient
	save    func(string, model.Account) error
	publish func(infra.Event) error
	ai      generator
	now     func() int64
}

func New(heroes pb.HeroesClient, save func(string, model.Account) error, publish func(infra.Event) error) *Service {
	return &Service{
		users:    make(map[string]*dispatcher),
		sessions: make(map[string]string),
		heroes:   heroes,
		save:     save,
		publish:  publish,
		ai:       newGenerator(),
		now:      func() int64 { return time.Now().Unix() },
	}
}

func (s *Service) Restore(name string, a model.Account) { s.users[name] = &dispatcher{Account: a} }

func (s *Service) Run() {
	go func() {
		for range time.Tick(time.Second) {
			s.flush()
		}
	}()
	for range time.Tick(time.Second) {
		s.step()
	}
}

type dispatcher struct {
	mu sync.Mutex
	model.Account
	generating bool
}
