package hero

import (
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"

	pb "sdn/api"
	"sdn/internal/infra"
)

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

func Run() {
	db := infra.Open("heroes_db")
	s := &service{
		load: func(owner string) (Team, error) {
			var team Team
			err := db.Load(owner, &team)
			return team, err
		},
		save:  func(owner string, team Team) error { return db.Save(owner, team) },
		cache: infra.NewCache(), versions: map[string]int{},
		now: func() int64 { return time.Now().Unix() },
	}
	go infra.Consume("heroes", s.finish)
	l, err := net.Listen("tcp", ":50051")
	infra.Must(err)
	server := grpc.NewServer()
	pb.RegisterHeroesServer(server, s)
	infra.Must(server.Serve(l))
}
