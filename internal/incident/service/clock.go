package service

import (
	"log"
	"maps"
	"math/rand/v2"
)

func (s *Service) dispatchers() map[string]*dispatcher {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.users)
}

// сроки прошлых вызовов + создание новых
func (s *Service) step() {
	now := s.now()
	for name, d := range s.dispatchers() {
		if !d.mu.TryLock() {
			continue
		}
		changed := d.Tick(name, now, rand.IntN)
		if d.Shift.Status == "active" && !d.Shift.Exhausted && d.Shift.Next <= now {
			changed = s.generate(name, d) || changed
		}
		if changed {
			if err := s.save(name, d.Account); err != nil {
				log.Print(err)
			}
		}
		d.mu.Unlock()
	}
}

// отправляет накопленные события в Kafka
func (s *Service) flush() {
	for name, d := range s.dispatchers() {
		if !d.mu.TryLock() {
			continue
		}
		pending := d.Pending
		d.mu.Unlock()
		for _, event := range pending {
			if err := s.publish(event); err != nil {
				log.Print(err)
				return
			}
			d.mu.Lock()
			d.Pending = d.Pending[1:]
			if err := s.save(name, d.Account); err != nil {
				log.Print(err)
			}
			d.mu.Unlock()
		}
	}
}
