package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sdn/internal/incident/model"
	"sdn/internal/infra"
)

func mockServer() *Service {
	s := New(nil, func(string, model.Account) error { return nil }, func(infra.Event) error { return nil })
	s.ai = generator{}
	s.now = func() int64 { return 100 }
	return s
}

func TestPendingAndTimeout(t *testing.T) {
	s := mockServer()
	s.Restore("a", model.Account{})
	a := s.users["a"]
	a.Shift.Change("start", 1)
	s.step()
	if len(a.Shift.Calls) != 1 {
		t.Fatal("auto")
	}
	a.Shift.Next = 200
	s.now = func() int64 { return 160 }
	if _, err := s.HandleShift(context.Background(), "a", Command{Action: "state"}); err != nil {
		t.Fatal(err)
	}
	if len(a.Pending) != 1 || a.Pending[0].Status != "missed" {
		t.Fatal(a.Pending)
	}
	s.publish = func(infra.Event) error { return errors.New("offline") }
	s.flush()
	if len(a.Pending) != 1 {
		t.Fatal("lost events")
	}
	s.publish = func(infra.Event) error { return nil }
	s.flush()
	if len(a.Pending) != 0 {
		t.Fatal("pending")
	}
}

func TestGenerator(t *testing.T) {
	if _, ok := (generator{}).story(model.Calls[0]); ok {
		t.Fatal("missing key")
	}
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer demo" {
			t.Error("auth")
		}
		if r.URL.Path == "/bad" {
			w.WriteHeader(429)
			return
		}
		msg := `{"Title":"Стол","Text":"Танцует","District":"Юг"}`
		if r.URL.Path == "/blank" {
			msg = "{}"
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": msg}}}})
	}))
	defer fake.Close()
	s := mockServer()
	s.ai = generator{fake.URL, "demo", "test"}
	for _, path := range []string{"/bad", "/blank"} {
		g := s.ai
		g.url += path
		if _, ok := g.story(model.Calls[0]); ok {
			t.Fatal(path)
		}
	}
	done := make(chan bool, 2)
	s.save = func(string, model.Account) error { done <- true; return nil }
	a := &dispatcher{}
	s.users["a"] = a
	a.Shift.Change("start", 1)
	for range 2 {
		a.mu.Lock()
		s.generate("a", a)
		a.mu.Unlock()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("timeout")
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Shift.Calls[0].Source != "DeepSeek" || a.Shift.Calls[1].Source != "Локальный" {
		t.Fatal("fallback")
	}
	fake.Close()
	if _, ok := s.ai.story(model.Calls[0]); ok {
		t.Fatal("offline")
	}
}

func TestGeneratorSettings(t *testing.T) {
	t.Setenv("DEEPSEEK_MODEL", "")
	t.Setenv("DEEPSEEK_PROVIDER", "deepseek")
	if newGenerator().model != "deepseek-flash" {
		t.Fatal("default model")
	}
	t.Setenv("DEEPSEEK_PROVIDER", "cheapvibecode")
	if newGenerator().model != "deepseek-v4.1-flash-1214" {
		t.Fatal("provider model")
	}
	t.Setenv("DEEPSEEK_MODEL", "custom")
	if newGenerator().model != "custom" {
		t.Fatal("configured model")
	}
}

func TestSessions(t *testing.T) {
	s := mockServer()
	first, err := s.Register("sam", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Register("sam", "other!"); err != ErrTaken {
		t.Fatal(err)
	}
	if _, err = s.Login("sam", "wrong!"); err != ErrCredentials {
		t.Fatal(err)
	}
	second, err := s.Login("sam", "secret")
	if err != nil || second == first {
		t.Fatal("login", err)
	}
	if s.Logout(first) != "sam" || s.SessionOwner(first) != "" || s.SessionOwner(second) != "sam" {
		t.Fatal("session isolation")
	}
	fail := errors.New("storage")
	s.save = func(string, model.Account) error { return fail }
	if _, err = s.Register("lee", "secret"); err != fail || s.users["lee"] != nil {
		t.Fatal(err)
	}
}

func TestBrokenGeneratorURL(t *testing.T) {
	g := generator{url: "://broken", key: "test"}
	if _, ok := g.story(model.Calls[0]); ok {
		t.Fatal("invalid endpoint accepted")
	}
}

func TestRegistrationRejectsOversizedPassword(t *testing.T) {
	s := mockServer()
	token, err := s.Register("sam", string(make([]byte, 73)))
	if err == nil || token != "" || s.users["sam"] != nil {
		t.Fatal("account created without a valid password hash")
	}
}
