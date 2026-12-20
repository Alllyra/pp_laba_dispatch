package handler

import (
	"io/fs"
	"net/http"

	swagger "github.com/swaggo/files"

	pb "sdn/api"
	"sdn/internal/incident/service"
)

func New(app *service.Service, heroes pb.HeroesClient, stats string) http.Handler {
	s := server{app: app, heroes: heroes, stats: stats}
	mux := s.routes()
	files, _ := fs.Sub(service.Web, "web")
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger", http.FileServer(&swagger.HTTPFS{})))
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	return mux
}
