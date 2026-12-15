package hero

import (
	"context"

	pb "sdn/api"
	"sdn/internal/infra"
)

// Один экземпляр сервиса. Под блокировкой проверяем и сохраняем всю команду за раз.
func (s *service) Reserve(_ context.Context, r *pb.Request) (*pb.Roster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(r.Ids) < 1 || len(r.Ids) > 3 || r.Mission == "" {
		return nil, invalid("Выберите от 1 до 3 героев")
	}
	t, err := s.read(r.Owner)
	if err != nil {
		return nil, err
	}
	result := &pb.Roster{}
	for _, id := range r.Ids {
		h, err := find(t.Heroes, id)
		if err != nil {
			return nil, err
		}
		if h.Mission != "" || h.Ready > s.now() {
			return nil, invalid("Герой занят или уже выбран")
		}
		h.Mission = r.Mission
		result.Heroes = append(result.Heroes, h)
	}
	return result, s.write(r.Owner, t)
}

func (s *service) Release(_ context.Context, r *pb.Request) (*pb.Roster, error) {
	return &pb.Roster{}, s.finish(infra.Event{Owner: r.Owner, ID: r.Mission, Status: "cancelled"})
}

func (s *service) finish(e infra.Event) error {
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
		// Повтор события старой миссии не влияет на новую.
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
