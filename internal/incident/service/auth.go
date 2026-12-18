package service

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// авторизация
func (s *server) auth(w http.ResponseWriter, r *http.Request) {
	var input struct{ Login, Password string }
	json.NewDecoder(r.Body).Decode(&input)
	name := strings.TrimSpace(input.Login)
	if name == "" || len(name) > 60 || len(input.Password) < 6 || len(input.Password) > 72 {
		http.Error(w, "Укажите логин и пароль от 6 до 72 байт", 400)
		return
	}
	if r.URL.Path == "/api/register" {
		s.registration.Lock()
		defer s.registration.Unlock()
	}
	s.mu.Lock()
	a := s.users[name]
	s.mu.Unlock()
	if r.URL.Path == "/api/register" {
		if a != nil {
			http.Error(w, "Логин уже занят", 409)
			return
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		a = &dispatcher{Account: Account{Hash: hash}}
		if err := s.save(name, a.Account); err != nil {
			http.Error(w, "Не удалось сохранить профиль", 500)
			return
		}
		s.mu.Lock()
		s.users[name] = a
		s.mu.Unlock()
	} else if a == nil || bcrypt.CompareHashAndPassword(a.Hash, []byte(input.Password)) != nil {
		http.Error(w, "Неверный логин или пароль", 401)
		return
	}
	token := uuid.NewString()
	s.mu.Lock()
	s.sessions[token] = name
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "sdn", Value: token, HttpOnly: true, SameSite: http.SameSiteStrictMode, Path: "/"})
	respond(w, name, nil)
}

func (s *server) session(r *http.Request) (string, *dispatcher) {
	cookie, err := r.Cookie("sdn")
	if err != nil {
		return "", nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.sessions[cookie.Value]
	if r.URL.Path == "/api/logout" {
		delete(s.sessions, cookie.Value)
	}
	return name, s.users[name]
}
