package service

import (
	"log"
)

// создание нового вызова
func (s *server) generate(name string, d *dispatcher) bool {
	shift := &d.Shift
	t, ok := shift.Choose()
	if !ok {
		shift.Exhausted = true
		return false
	}
	if d.generating {
		return false
	}
	if s.ai.key == "" {
		shift.Add(t, false, s.now())
		return true
	}
	d.generating = true
	number := shift.Number
	go func() {
		story, ai := s.ai.story(t)
		d.mu.Lock()
		defer d.mu.Unlock()
		d.generating = false
		if shift.Number != number || shift.Status != "active" {
			return
		}
		ai = ai && !shift.Has(story.Title)
		if ai {
			t.Story = story
		}
		shift.Add(t, ai, s.now())
		if err := s.save(name, d.Account); err != nil {
			log.Print(err)
		}
	}()
	return true
}
