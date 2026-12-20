package service

import (
	"encoding/json"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "sdn/api"
	"sdn/internal/hero/model"
)

// стартовые герои и их характеристики
func initial() model.Team {
	return model.Team{Heroes: []*pb.Hero{
		{Id: 1, Name: "Сквозняк", Stats: []int32{3, 2, 3, 0, 2}, Bonus: 2, Power: "Попутный ветер"},
		{Id: 2, Name: "Кипяток", Stats: []int32{4, 2, 3, 2, 0}, Bonus: 0, Power: "Паровой удар"},
		{Id: 3, Name: "Радионочь", Stats: []int32{2, 0, 2, 3, 4}, Bonus: 4, Power: "Чтение частот"},
		{Id: 4, Name: "Тётя Гром", Stats: []int32{3, 2, 2, 3, 2}, Bonus: 3, Power: "Родительский тон"},
		{Id: 5, Name: "Неон", Stats: []int32{4, 0, 0, 4, 2}, Bonus: 3, Power: "Световое шоу"},
		{Id: 6, Name: "Пружина", Stats: []int32{3, 4, 0, 3, 0}, Bonus: 2, Power: "Двойной прыжок"},
		{Id: 7, Name: "Бетоныч", Stats: []int32{3, 4, 2, 2, 0}, Bonus: 1, Power: "Арматура"},
		{Id: 8, Name: "Полночь", Stats: []int32{4, 0, 3, 0, 3}, Bonus: 0, Power: "Скрытый выпад"},
	}}
}

// вернуть список героев
func (s *Service) List(owner string) (*pb.Roster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, known := s.versions[owner]
	key := func(version int) string { return fmt.Sprintf("heroes:%s:%d", owner, version) }
	var t model.Team
	if known && json.Unmarshal(s.cache.Get(key(v)), &t) == nil {
		return &pb.Roster{Heroes: t.Heroes}, nil
	}
	t, err := s.read(owner)
	if err != nil {
		return nil, err
	}
	s.versions[owner] = t.Version
	if encoded, err := json.Marshal(t); err == nil {
		s.cache.Put(key(t.Version), encoded)
	}
	return &pb.Roster{Heroes: t.Heroes}, nil
}

// возврат ошибки при некорректном запросе
func invalid(msg string) error { return status.Error(codes.InvalidArgument, msg) }

// поиск героя по ид
func find(list []*pb.Hero, id int32) (*pb.Hero, error) {
	for _, h := range list {
		if h.Id == id {
			return h, nil
		}
	}
	return nil, invalid("Неизвестный герой")
}

// возврат из кеша редиски
func (s *Service) Get(owner string, id int32) (*pb.Hero, error) {
	list, err := s.List(owner)
	if err != nil {
		return nil, err
	}
	return find(list.Heroes, id)
}
