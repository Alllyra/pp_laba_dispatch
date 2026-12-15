package incident

import (
	"log"
	"maps"
	"math/rand/v2"
)

// Копируем указатели, чтобы не держать общую блокировку во время работы с БД.
func (s *server) dispatchers() map[string]*dispatcher {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.users)
}

func (s *server) step() {
	now := s.now()
	for name, d := range s.dispatchers() {
		if !d.mu.TryLock() {
			continue
		}
		changed := d.tick(name, now, rand.IntN)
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

// Один отправитель. Пока Kafka отвечает, новые события добавляются в конец очереди.
func (s *server) flush() {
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
