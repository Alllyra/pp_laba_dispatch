package incident

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	pb "sdn/api"
	"sdn/internal/infra"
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

func (f stub) Reserve(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Roster, error) {
	return &pb.Roster{Heroes: []*pb.Hero{{Stats: []int32{2, 1, 3, 4, 0}}}}, f.err
}

func (f stub) Release(context.Context, *pb.Request, ...grpc.CallOption) (*pb.Roster, error) {
	return &pb.Roster{}, f.err
}

func mockServer() *server {
	return &server{users: map[string]*dispatcher{}, sessions: map[string]string{}, heroes: stub{}, now: func() int64 { return 100 }, save: func(string, Account) error { return nil }, publish: func(infra.Event) error { return nil }}
}

func TestWeb(t *testing.T) {
	s := mockServer()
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
	a := s.users["a"]
	c := a.Shift.Calls[0]
	path := "calls/" + c.ID
	req("shift/start", "{}", 400)
	req("shift/pause", "{}", 200)
	req("shift/resume", "{}", 200)
	req(path+"/assign", "bad", 400)
	s.heroes = stub{errors.New("busy")}
	req(path+"/assign", "{}", 400)
	s.heroes = stub{}
	req(path+"/assign", `{"ids":[1]}`, 200)
	req(path+"/assign", "{}", 400)
	s.heroes = stub{errors.New("offline")}
	req(path+"/cancel", "{}", 400)
	s.heroes = stub{}
	req(path+"/cancel", "{}", 200)
	req("calls", "{}", 200)
	req("shift/pause", "{}", 200)
	req("shift/end", "{}", 200)
	if len(a.Pending) != 2 || a.Shift.Status != "closed" {
		t.Fatal(a)
	}
	s.publish = func(infra.Event) error { return errors.New("offline") }
	s.flush()
	if len(a.Pending) != 2 {
		t.Fatal("lost events")
	}
	s.publish = func(infra.Event) error { return nil }
	s.flush()
	if len(a.Pending) != 0 {
		t.Fatal("pending")
	}
	req("shift/start", "{}", 200)
	a.Shift.Next = 90
	s.step()
	if len(a.Shift.Calls) != 2 {
		t.Fatal("auto")
	}
	for len(a.Shift.Calls) < 15 {
		req("calls", "{}", 200)
	}
	if !a.Shift.Exhausted {
		t.Fatal("last local call should stop the countdown")
	}
	req("calls", "{}", 400)
	s.now = func() int64 { return 160 }
	req("state", "", 200)
	if len(a.Pending) != 15 {
		t.Fatal("timeout")
	}
	req("register", `{"login":"b","password":"123456"}`, 200)
	if strings.Contains(req("state", "", 200), a.Shift.Calls[0].ID) {
		t.Fatal("data leaked")
	}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.URL.Query().Get("owner"))) }))
	s.stats = remote.URL
	if req("statistics", "", 200) != "b" {
		t.Fatal("stats")
	}
	remote.Close()
	req("statistics", "", 503)
	s.save = func(string, Account) error { return errors.New("db") }
	req("register", `{"login":"c","password":"123456"}`, 500)
}

func TestClock(t *testing.T) {
	for _, roll := range []int{0, 99} {
		a := Account{}
		s := &a.Shift
		s.change("start", 1)
		s.add(calls[0], true, 1)
		c := s.Calls[0]
		c.Status = "running"
		c.Chance = 50
		s.change("pause", 4)
		if a.tick("a", 100, nil) {
			t.Fatal("paused")
		}
		s.change("resume", 104)
		if c.Until != 161 {
			t.Fatal(c)
		}
		a.end("a", 105)
		if s.Status != "closing" {
			t.Fatal(s)
		}
		a.tick("a", 161, func(int) int { return roll })
		if (c.Status == "completed") != (roll == 0) || s.Status != "closed" {
			t.Fatal(s)
		}
	}
	if chance([5]int32{4, 0, 0, 0, 0}, []*pb.Hero{{Bonus: 0}}) != 50 {
		t.Fatal("bonus")
	}
}

func TestGenerator(t *testing.T) {
	if _, ok := (generator{}).story(calls[0]); ok {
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
		if _, ok := g.story(calls[0]); ok {
			t.Fatal(path)
		}
	}
	done := make(chan bool, 2)
	s.save = func(string, Account) error { done <- true; return nil }
	a := &dispatcher{}
	s.users["a"] = a
	a.Shift.change("start", 1)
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
	if _, ok := s.ai.story(calls[0]); ok {
		t.Fatal("offline")
	}
}

func TestIndependentDispatchers(t *testing.T) {
	s := mockServer()
	for _, name := range []string{"alice", "bob"} {
		s.users[name] = &dispatcher{}
		s.sessions[name] = name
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
		r.AddCookie(&http.Cookie{Name: "sdn", Value: name})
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
