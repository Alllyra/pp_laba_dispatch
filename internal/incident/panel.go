package incident

import (
	"embed"
	"io/fs"
	"net/http"

	swagger "github.com/swaggo/files"
)

//go:embed web
var web embed.FS

func (s *server) panel() http.Handler {
	mux := s.routes()
	files, _ := fs.Sub(web, "web")
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger", http.FileServer(&swagger.HTTPFS{})))
	mux.Handle("GET /", http.FileServer(http.FS(files)))
	return mux
}
