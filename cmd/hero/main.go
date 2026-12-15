package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "sdn/api"
	"sdn/internal/infra"
)

type Team struct {
	Heroes  []*pb.Hero
	Version int
}

func initial() Team {
	return Team{Heroes: []*pb.Hero{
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

type service struct {
	pb.UnimplementedHeroesServer
	mu    sync.Mutex
	load  func(string) (Team, error)
	save  func(string, Team) error
	cache interface {
		Get(string) []byte
		Put(string, []byte)
	}
	versions map[string]int
	now      func() int64
}

func (s *service) read(owner string) (Team, error) {
	t, err := s.load(owner)
	if len(t.Heroes) == 0 {
		t = initial()
	}
	return t, err
}

func (s *service) write(owner string, t Team) error {
	t.Version++
	err := s.save(owner, t)
	if err == nil {
		s.versions[owner] = t.Version
	}
	return err
}

func (s *service) List(_ context.Context, r *pb.Request) (*pb.Roster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, known := s.versions[r.Owner]
	key := func(version int) string { return fmt.Sprintf("heroes:%s:%d", r.Owner, version) }
	var t Team
	if known && json.Unmarshal(s.cache.Get(key(v)), &t) == nil {
		return &pb.Roster{Heroes: t.Heroes}, nil
	}
	t, err := s.read(r.Owner)
	if err != nil {
		return nil, err
	}
	s.versions[r.Owner] = t.Version
	data, _ := json.Marshal(t)
	s.cache.Put(key(t.Version), data)
	return &pb.Roster{Heroes: t.Heroes}, nil
}

func invalid(msg string) error { return status.Error(codes.InvalidArgument, msg) }

func find(list []*pb.Hero, id int32) (*pb.Hero, error) {
	for _, h := range list {
		if h.Id == id {
			return h, nil
		}
	}
	return nil, invalid("Неизвестный герой")
}

func (s *service) Get(ctx context.Context, r *pb.Request) (*pb.Hero, error) {
	list, err := s.List(ctx, r)
	if err != nil {
		return nil, err
	}
	return find(list.Heroes, r.Id)
}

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

func main() {
	db := infra.Open[Team]("heroes_db")
	s := &service{load: db.Load, save: db.Save, cache: infra.NewCache(), versions: map[string]int{}, now: func() int64 { return time.Now().Unix() }}
	go infra.Consume("heroes", s.finish)
	l, err := net.Listen("tcp", ":50051")
	infra.Must(err)
	server := grpc.NewServer()
	pb.RegisterHeroesServer(server, s)
	infra.Must(server.Serve(l))
}
