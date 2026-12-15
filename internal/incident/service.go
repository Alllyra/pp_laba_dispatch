package incident

import (
	"net/http"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "sdn/api"
	"sdn/internal/infra"
)

// Состояние загружается из БД при старте одного экземпляра Incident.
type server struct {
	mu           sync.Mutex // Только доступ к картам пользователей и сессий.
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
	conn, err := grpc.NewClient("passthrough:///hero:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	infra.Must(err)
	conn.Connect()
	s := &server{
		users: map[string]*dispatcher{}, sessions: map[string]string{},
		heroes:  pb.NewHeroesClient(conn),
		save:    func(name string, a Account) error { return db.Save(name, a) },
		publish: infra.NewProducer().Publish,
		stats:   "http://statistics:8081/report",
		now:     func() int64 { return time.Now().Unix() },
		ai:      newGenerator(),
	}
	for _, name := range db.Owners() {
		d := &dispatcher{}
		infra.Must(db.Load(name, &d.Account))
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
