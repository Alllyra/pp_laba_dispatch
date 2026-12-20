package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"google.golang.org/grpc/status"

	pb "sdn/api"
	"sdn/internal/incident/service"
)

type server struct {
	app    *service.Service
	heroes pb.HeroesClient
	stats  string
}

// возврат ответа
func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		http.Error(w, status.Convert(err).Message(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// регистра рест
func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", auth(s.app.Register))
	mux.HandleFunc("POST /api/login", auth(s.app.Login))
	mux.HandleFunc("GET /api/state", s.handle)
	mux.HandleFunc("POST /api/logout", s.handle)
	mux.HandleFunc("POST /api/shift/start", s.handle)
	mux.HandleFunc("POST /api/shift/pause", s.handle)
	mux.HandleFunc("POST /api/shift/resume", s.handle)
	mux.HandleFunc("POST /api/shift/end", s.handle)
	mux.HandleFunc("POST /api/calls", s.handle)
	mux.HandleFunc("POST /api/calls/{call}/assign", s.handle)
	mux.HandleFunc("POST /api/calls/{call}/cancel", s.handle)
	mux.HandleFunc("GET /api/heroes", s.handle)
	mux.HandleFunc("GET /api/heroes/{hero}", s.handle)
	mux.HandleFunc("POST /api/heroes/{hero}/upgrade", s.handle)
	mux.HandleFunc("GET /api/statistics", s.handle)
	return mux
}

func (s *server) handle(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("sdn")
	var name string
	if err == nil {
		if r.URL.Path == "/api/logout" {
			name = s.app.Logout(cookie.Value)
		} else {
			name = s.app.SessionOwner(cookie.Value)
		}
	}
	if name == "" {
		http.Error(w, "Войдите в систему", 401)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	switch {
	case r.URL.Path == "/api/logout":
		respond(w, true, nil)
	case r.URL.Path == "/api/statistics":
		s.statistics(ctx, w, name)
	case strings.HasPrefix(r.URL.Path, "/api/heroes"):
		value, err := s.hero(ctx, r, name)
		respond(w, value, err)
	default:
		cmd := service.Command{Action: path.Base(r.URL.Path), CallID: r.PathValue("call")}
		if cmd.Action == "assign" {
			var team struct{ IDs []int32 }
			cmd.InvalidTeam = json.NewDecoder(r.Body).Decode(&team) != nil
			cmd.IDs = team.IDs
		}
		value, err := s.app.HandleShift(ctx, name, cmd)
		respond(w, value, err)
	}
}

// отчет статистики
func (s *server) statistics(ctx context.Context, w http.ResponseWriter, name string) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.stats+"?owner="+url.QueryEscape(name), nil)
	if err != nil {
		http.Error(w, "Статистика недоступна", 503)
		return
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Статистика недоступна", 503)
		return
	}
	defer res.Body.Close()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body)
}
