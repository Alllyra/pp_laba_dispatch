package incident

import (
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"

	"google.golang.org/grpc/status"
)

func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		http.Error(w, status.Convert(err).Message(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", s.auth)
	mux.HandleFunc("POST /api/login", s.auth)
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
	name, d := s.session(r)
	if d == nil {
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
		s.shiftRequest(ctx, w, r, name, d)
	}
}

func (s *server) statistics(ctx context.Context, w http.ResponseWriter, name string) {
	req, _ := http.NewRequestWithContext(ctx, "GET", s.stats+"?owner="+url.QueryEscape(name), nil)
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

func (s *server) shiftRequest(ctx context.Context, w http.ResponseWriter, r *http.Request, name string, d *dispatcher) {
	// Одновременно менять одну смену нельзя. Другие диспетчеры работают независимо.
	d.mu.Lock()
	defer d.mu.Unlock()
	now := s.now()
	if d.tick(name, now, rand.IntN) {
		if err := s.save(name, d.Account); err != nil {
			respond(w, nil, err)
			return
		}
	}
	if r.URL.Path == "/api/state" {
		respond(w, map[string]any{
			"Login": name, "Shift": d.Shift, "Now": now,
			"Generating": d.generating, "AI": s.ai.key != "", "Exhausted": d.Shift.Exhausted,
		}, nil)
		return
	}
	err := s.action(ctx, r, name, d, now)
	if err == nil {
		err = s.save(name, d.Account)
	}
	respond(w, true, err)
}
