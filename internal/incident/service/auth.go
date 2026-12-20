package service

import (
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"sdn/internal/incident/model"
)

var ErrTaken = errors.New("Логин уже занят")
var ErrCredentials = errors.New("Неверный логин или пароль")

func (s *Service) Register(name, password string) (string, error) {
	s.registration.Lock()
	defer s.registration.Unlock()
	s.mu.Lock()
	taken := s.users[name] != nil
	s.mu.Unlock()
	if taken {
		return "", ErrTaken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	account := model.Account{Hash: hash}
	if err := s.save(name, account); err != nil {
		return "", err
	}
	s.mu.Lock()
	s.users[name] = &dispatcher{Account: account}
	s.mu.Unlock()
	return s.startSession(name), nil
}

func (s *Service) Login(name, password string) (string, error) {
	s.mu.Lock()
	user := s.users[name]
	s.mu.Unlock()
	if user == nil || bcrypt.CompareHashAndPassword(user.Hash, []byte(password)) != nil {
		return "", ErrCredentials
	}
	return s.startSession(name), nil
}

func (s *Service) startSession(name string) string {
	token := uuid.NewString()
	s.mu.Lock()
	s.sessions[token] = name
	s.mu.Unlock()
	return token
}

func (s *Service) SessionOwner(token string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[token]
}

func (s *Service) Logout(token string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := s.sessions[token]
	delete(s.sessions, token)
	return owner
}
