package service

import (
	pb "sdn/api"
	"sdn/internal/infra"
)

// бронирование выбранных героев
func (s *Service) Reserve(owner, mission string, ids []int32) (*pb.Roster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(ids) < 1 || len(ids) > 3 || mission == "" {
		return nil, invalid("Выберите от 1 до 3 героев")
	}
	t, err := s.read(owner)
	if err != nil {
		return nil, err
	}
	reserved := &pb.Roster{}
	for _, id := range ids {
		h, err := find(t.Heroes, id)
		if err != nil {
			return nil, err
		}
		if h.Mission != "" || h.Ready > s.now() {
			return nil, invalid("Герой занят или уже выбран")
		}
		h.Mission = mission
		reserved.Heroes = append(reserved.Heroes, h)
	}
	return reserved, s.write(owner, t)
}

// освобождение героя после отмена миссии
func (s *Service) Release(owner, mission string) error {
	return s.Finish(infra.Event{Owner: owner, ID: mission, Status: "cancelled"})
}

// освобождает героев после миссии + обновление опыта
func (s *Service) Finish(e infra.Event) error {
	if len(e.Team) == 0 && e.Status == "missed" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.read(e.Owner)
	if err != nil {
		return err
	}
	changed := false
	for _, h := range t.Heroes {
		if h.Mission != e.ID || h.Mission == "" {
			continue
		}
		h.Mission = ""
		changed = true
		if e.Status != "cancelled" {
			h.Ready = s.now() + 15
			old := h.Xp / 100
			h.Xp += int32(e.XP)
			h.Points += h.Xp/100 - old
		}
	}
	if changed {
		return s.write(e.Owner, t)
	}
	return nil
}
