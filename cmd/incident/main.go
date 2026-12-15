package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"time"

	swagger "github.com/swaggo/files"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "sdn/api"
	"sdn/internal/infra"
)

//go:embed web
var web embed.FS

func main() {
	db := infra.Open[Account]("incidents_db")
	conn, err := grpc.NewClient("passthrough:///hero:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	infra.Must(err)
	conn.Connect()
	endpoint := "https://api.deepseek.com/chat/completions"
	model := os.Getenv("DEEPSEEK_MODEL")
	if os.Getenv("DEEPSEEK_PROVIDER") == "cheapvibecode" {
		endpoint = "https://cheapvibecode.ru/v1/chat/completions"
		if model == "" {
			model = "deepseek-v4.1-flash-1214"
		}
	} else if model == "" {
		model = "deepseek-flash"
	}
	s := &server{
		users: map[string]*Account{}, sessions: map[string]string{}, generating: map[string]bool{},
		heroes: pb.NewHeroesClient(conn), save: db.Save, publish: infra.Publisher(),
		stats: "http://statistics:8081/report",
		now:   func() int64 { return time.Now().Unix() },
		ai:    generator{endpoint, os.Getenv("DEEPSEEK_API_KEY"), model},
	}
	for _, name := range db.Owners() {
		a, err := db.Load(name)
		infra.Must(err)
		s.users[name] = &a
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

func (s *server) panel() http.Handler {
	mux := s.routes()
	files, _ := fs.Sub(web, "web")
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger", http.FileServer(&swagger.HTTPFS{})))
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	return mux
}
