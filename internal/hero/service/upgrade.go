package service

import pb "sdn/api"

// повышение навыков
func (s *Service) Upgrade(owner string, id, skill int32) (*pb.Hero, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.read(owner)
	if err != nil {
		return nil, err
	}
	h, err := find(t.Heroes, id)
	if err != nil {
		return nil, err
	}
	if skill < 0 || skill >= 5 || h.Points == 0 || h.Stats[skill] >= 10 {
		return nil, invalid("Нет очков или достигнут предел навыка")
	}
	h.Points--
	h.Stats[skill]++
	return h, s.write(owner, t)
}
