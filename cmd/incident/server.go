package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/status"

	pb "sdn/api"
	"sdn/internal/infra"
)

// Состояние загружается из БД при старте одного экземпляра Incident.
type server struct {
	mu         sync.Mutex
	users      map[string]*Account
	sessions   map[string]string
	generating map[string]bool
	heroes     pb.HeroesClient
	save       func(string, Account) error
	publish    func(infra.Event) error
	ai         generator
	stats      string
	now        func() int64
}

func (s *server) auth(w http.ResponseWriter, r *http.Request) {
	var input struct{ Login, Password string }
	json.NewDecoder(r.Body).Decode(&input)
	name := strings.TrimSpace(input.Login)
	if name == "" || len(name) > 60 || len(input.Password) < 6 || len(input.Password) > 72 {
		http.Error(w, "Укажите логин и пароль от 6 до 72 байт", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.users[name]
	if r.URL.Path == "/api/register" {
		if a != nil {
			http.Error(w, "Логин уже занят", 409)
			return
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		a = &Account{Hash: hash}
		if err := s.save(name, *a); err != nil {
			http.Error(w, "Не удалось сохранить профиль", 500)
			return
		}
		s.users[name] = a
	} else if a == nil || bcrypt.CompareHashAndPassword(a.Hash, []byte(input.Password)) != nil {
		http.Error(w, "Неверный логин или пароль", 401)
		return
	}
	token := uuid.NewString()
	s.sessions[token] = name
	http.SetCookie(w, &http.Cookie{Name: "sdn", Value: token, HttpOnly: true, SameSite: http.SameSiteStrictMode, Path: "/"})
	respond(w, name, nil)
}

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
	cookie, _ := r.Cookie("sdn")
	s.mu.Lock()
	defer s.mu.Unlock()
	if cookie == nil || s.sessions[cookie.Value] == "" {
		http.Error(w, "Войдите в систему", 401)
		return
	}
	name := s.sessions[cookie.Value]
	a := s.users[name]
	now := s.now()
	if a.tick(name, now, rand.IntN) {
		if err := s.save(name, *a); err != nil {
			respond(w, nil, err)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	switch r.URL.Path {
	case "/api/logout":
		delete(s.sessions, cookie.Value)
		respond(w, true, nil)
	case "/api/state":
		respond(w, map[string]any{"Login": name, "Shift": a.Shift, "Now": now, "Generating": s.generating[name], "AI": s.ai.key != "", "Exhausted": a.Shift.Exhausted}, nil)
	case "/api/statistics":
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
	default:
		if strings.HasPrefix(r.URL.Path, "/api/heroes") {
			v, err := s.hero(ctx, r, name)
			respond(w, v, err)
			return
		}
		err := s.action(ctx, r, name, a, now)
		if err == nil {
			err = s.save(name, *a)
		}
		respond(w, true, err)
	}
}

func (s *server) hero(ctx context.Context, r *http.Request, name string) (any, error) {
	q := &pb.Request{Owner: name}
	if r.PathValue("hero") == "" {
		return s.heroes.List(ctx, q)
	}
	n, err := strconv.Atoi(r.PathValue("hero"))
	if err != nil || n < 1 || n > 8 {
		return nil, errors.New("Неверный номер героя")
	}
	q.Id = int32(n)
	if r.Method == "GET" {
		return s.heroes.Get(ctx, q)
	}
	var in struct{ Skill *int32 }
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.Skill == nil {
		return nil, errors.New("Выберите навык")
	}
	q.Skill = *in.Skill
	return s.heroes.Upgrade(ctx, q)
}

func (s *server) action(ctx context.Context, r *http.Request, name string, a *Account, now int64) error {
	shift := &a.Shift
	switch r.URL.Path {
	case "/api/shift/end":
		return a.end(name, now)
	case "/api/shift/start", "/api/shift/pause", "/api/shift/resume":
		err := shift.change(strings.TrimPrefix(r.URL.Path, "/api/shift/"), now)
		if err == nil && shift.Next <= now && shift.Status == "active" {
			s.generate(name, shift)
		}
		return err
	}
	if shift.Status != "active" {
		return errors.New("Смена не активна")
	}
	if r.URL.Path == "/api/calls" {
		if !s.generate(name, shift) {
			return errors.New("Вызов уже создаётся или все сюжеты смены использованы")
		}
		return nil
	}
	for _, c := range shift.Calls {
		if c.ID != r.PathValue("call") {
			continue
		}
		q := &pb.Request{Owner: name, Mission: c.ID}
		if strings.HasSuffix(r.URL.Path, "/cancel") && (c.Status == "running" || c.Status == "new") {
			if c.Status == "running" {
				if _, err := s.heroes.Release(ctx, q); err != nil {
					return err
				}
			}
			a.finish(name, c, "cancelled")
			return nil
		}
		if c.Status != "new" {
			break
		}
		var data struct{ IDs []int32 }
		if json.NewDecoder(r.Body).Decode(&data) != nil {
			return errors.New("Укажите команду")
		}
		q.Ids = data.IDs
		team, err := s.heroes.Reserve(ctx, q)
		if err != nil {
			return err
		}
		c.Team = data.IDs
		c.Chance = chance(c.Need, team.Heroes)
		c.Status = "running"
		c.Until = now + int64(10*c.Level+10)
		return nil
	}
	return errors.New("Вызов уже обработан или не найден")
}

// Сеть не держит блокировку на семь секунд, пока модель сочиняет текст.
func (s *server) generate(name string, shift *Shift) bool {
	t, ok := shift.choose()
	if !ok {
		shift.Exhausted = true
		return false
	}
	if s.generating[name] {
		return false
	}
	if s.ai.key == "" {
		shift.add(t, false, s.now())
		return true
	}
	s.generating[name] = true
	number := shift.Number
	go func() {
		story, ai := s.ai.story(t)
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.generating, name)
		if shift.Number != number || shift.Status != "active" {
			return
		}
		ai = ai && !shift.has(story.Title)
		if ai {
			t.Story = story
		}
		shift.add(t, ai, s.now())
		if err := s.save(name, *s.users[name]); err != nil {
			log.Print(err)
		}
	}()
	return true
}

func (s *server) step() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for name, a := range s.users {
		changed := a.tick(name, now, rand.IntN)
		if a.Shift.Status == "active" && !a.Shift.Exhausted && a.Shift.Next <= now {
			changed = s.generate(name, &a.Shift) || changed
		}
		if changed {
			if err := s.save(name, *a); err != nil {
				log.Print(err)
			}
		}
	}
}

// Событие остаётся в сохранённой очереди, пока Kafka не подтвердит запись.
func (s *server) flush() {
	s.mu.Lock()
	var events []infra.Event
	for _, a := range s.users {
		events = append(events, a.Pending...)
	}
	s.mu.Unlock()
	for _, e := range events {
		if err := s.publish(e); err != nil {
			log.Print(err)
			return
		}
		s.mu.Lock()
		a := s.users[e.Owner]
		a.Pending = a.Pending[1:]
		if err := s.save(e.Owner, *a); err != nil {
			log.Print(err)
		}
		s.mu.Unlock()
	}
}
