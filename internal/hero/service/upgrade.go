package service

import (
	"context"

	pb "sdn/api"
)

// повышение навыков
func (s *service) Upgrade(_ context.Context, r *pb.Request) (*pb.Hero, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.read(r.Owner)
	if err != nil {
		return nil, err
	}
	h, err := find(t.Heroes, r.Id)
	if err != nil {
		return nil, err
	}
	if r.Skill < 0 || r.Skill >= 5 || h.Points == 0 || h.Stats[r.Skill] >= 10 {
		return nil, invalid("Нет очков или достигнут предел навыка")
	}
	h.Points--
	h.Stats[r.Skill]++
	return h, s.write(r.Owner, t)
}
