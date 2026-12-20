package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	pb "sdn/api"
	"sdn/internal/incident/model"
	"sdn/internal/incident/service"
)

type stub struct{ err error }

func (stub) List(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Roster, error) {
	return &pb.Roster{}, nil
}

func (stub) Get(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Hero, error) {
	return &pb.Hero{}, nil
}

func (stub) Upgrade(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Hero, error) {
	return &pb.Hero{}, nil
}

func (f *stub) Reserve(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Roster, error) {
	return &pb.Roster{Heroes: []*pb.Hero{{Stats: []int32{2, 1, 3, 4, 0}}}}, f.err
}

func (f *stub) Release(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Roster, error) {
	return &pb.Roster{}, f.err
}

func TestDispatcherShiftHTTP(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "")
	heroes := &stub{}
	var saved model.Account
	var saveErr error
	app := service.New(heroes, func(_ string, a model.Account) error { saved = a; return saveErr }, nil)
	s := &server{app: app, heroes: heroes}
	mux := s.routes()
	var cookie *http.Cookie
	req := func(path, body string, code int) string {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		r := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s got %d %s", path, w.Code, w.Body.String())
		}
		if c := w.Result().Cookies(); len(c) > 0 {
			cookie = c[0]
		}
		return w.Body.String()
	}
	const user = `{"login":"a","password":"123456"}`
	req("state", "", 401)
	req("register", "{}", 400)
	req("register", `{"login":"a","password":"123456","login":false}`, 400)
	req("login", user, 401)
	req("register", user, 200)
	req("register", user, 409)
	req("logout", "{}", 200)
	req("state", "", 401)
	req("login", user, 200)
	req("heroes", "", 200)
	req("heroes/1", "", 200)
	req("heroes/xx", "", 400)
	req("heroes/1/upgrade", "{}", 400)
	req("heroes/1/upgrade", `{"skill":0}`, 200)
	req("shift/end", "{}", 400)
	req("calls", "{}", 400)
	req("shift/start", "{}", 200)
	a := &saved
	c := a.Shift.Calls[0]
	path := "calls/" + c.ID
	req("shift/start", "{}", 400)
	req("shift/pause", "{}", 200)
	req("shift/resume", "{}", 200)
	req(path+"/assign", "bad", 400)
	heroes.err = errors.New("busy")
	req(path+"/assign", "{}", 400)
	heroes.err = nil
	req(path+"/assign", `{"ids":[1]}`, 200)
	req(path+"/assign", "{}", 400)
	heroes.err = errors.New("offline")
	req(path+"/cancel", "{}", 400)
	heroes.err = nil
	req(path+"/cancel", "{}", 200)
	req("calls", "{}", 200)
	req("shift/pause", "{}", 200)
	req("shift/end", "{}", 200)
	if len(a.Pending) != 2 || a.Shift.Status != "closed" {
		t.Fatal(a)
	}
	req("shift/start", "{}", 200)
	for len(a.Shift.Calls) < 15 {
		req("calls", "{}", 200)
	}
	if !a.Shift.Exhausted {
		t.Fatal("last local call should stop the countdown")
	}
	req("calls", "{}", 400)
	req("state", "", 200)
	firstID := a.Shift.Calls[0].ID
	req("register", `{"login":"b","password":"123456"}`, 200)
	if strings.Contains(req("state", "", 200), firstID) {
		t.Fatal("data leaked")
	}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.URL.Query().Get("owner"))) }))
	s.stats = remote.URL
	if req("statistics", "", 200) != "b" {
		t.Fatal("stats")
	}
	remote.Close()
	req("statistics", "", 503)
	s.stats = "://broken"
	req("statistics", "", 503)
	saveErr = errors.New("db")
	req("register", `{"login":"c","password":"123456"}`, 500)
}

func TestIndependentDispatchers(t *testing.T) {
	app := service.New(nil, func(string, model.Account) error { return nil }, nil)
	s := &server{app: app}
	tokens := map[string]string{}
	for _, name := range []string{"alice", "bob"} {
		token, err := app.Register(name, "password")
		if err != nil {
			t.Fatal(err)
		}
		tokens[name] = token
	}
	started := make(chan struct{})
	release := make(chan struct{})
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.Write([]byte("{}"))
	}))
	defer remote.Close()
	defer close(release)
	s.stats = remote.URL
	mux := s.routes()
	request := func(name, path string) int {
		r := httptest.NewRequest("GET", "/api/"+path, nil)
		r.AddCookie(&http.Cookie{Name: "sdn", Value: tokens[name]})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}
	go request("alice", "statistics")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("statistics request did not start")
	}
	result := make(chan int, 1)
	go func() { result <- request("bob", "state") }()
	select {
	case code := <-result:
		if code != 200 {
			t.Fatal(code)
		}
	case <-time.After(time.Second):
		t.Fatal("another dispatcher blocked by statistics")
	}
}
