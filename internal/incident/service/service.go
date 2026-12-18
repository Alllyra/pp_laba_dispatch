package service

import (
	"net/http"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "sdn/api"
	incidentrepo "sdn/internal/incident/repository"
	"sdn/internal/infra"
)

type server struct {
	mu           sync.Mutex
	registration sync.Mutex
	users        map[string]*dispatcher
	sessions     map[string]string

	heroes  pb.HeroesClient
	save    func(string, Account) error
	publish func(infra.Event) error
	ai      generator
	stats   string
	now     func() int64
}

func Run() {
	db := infra.Open("incidents_db")
	repo := incidentrepo.NewIncidentRepository(db)
	conn, err := grpc.NewClient("passthrough:///hero:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	infra.Must(err)
	conn.Connect()
	s := &server{
		users: map[string]*dispatcher{}, sessions: map[string]string{},
		heroes:  pb.NewHeroesClient(conn),
		save:    func(name string, a Account) error { return repo.Save(name, a) },
		publish: infra.NewProducer().Publish,
		stats:   "http://statistics:8081/report",
		now:     func() int64 { return time.Now().Unix() },
		ai:      newGenerator(),
	}
	owners, err := repo.Owners()
	infra.Must(err)
	for _, name := range owners {
		d := &dispatcher{}
		loaded, err := repo.Load(name)
		infra.Must(err)
		d.Account = loaded
		s.users[name] = d
	}
	go func() {
		for range time.Tick(time.Second) {
			s.step()
		}
	}()
	go func() {
		for range time.Tick(time.Second) {
			s.flush()
		}
	}()
	infra.Must(http.ListenAndServe(":8080", s.panel()))
}
