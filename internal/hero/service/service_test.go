package service

import (
	"encoding/json"
	"errors"

	"testing"

	pb "sdn/api"
	"sdn/internal/hero/model"
	"sdn/internal/infra"
)

type memory map[string][]byte

func (m memory) Get(k string) []byte { return m[k] }

func (m memory) Put(k string, b []byte) { m[k] = b }

func (m memory) Load(owner string) (model.Team, error) {
	var team model.Team
	if data := m[owner]; data != nil {
		err := json.Unmarshal(data, &team)
		return team, err
	}
	return team, nil
}

func (m memory) Save(owner string, team model.Team) error {
	data, err := json.Marshal(team)
	m[owner] = data
	return err
}

func fake() *Service {
	s := New(memory{}, memory{})
	s.now = func() int64 { return 100 }
	return s
}

type offline struct {
	memory
	err error
}

func (o offline) Load(string) (model.Team, error) { return model.Team{}, o.err }

func TestRoster(t *testing.T) {
	s := fake()

	q := &pb.Request{Owner: "a", Id: 1, Mission: "A", Ids: []int32{1, 2}}
	list, err := s.List(q.Owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Heroes) != 8 {
		t.Fatal(list)
	}
	for _, ids := range [][]int32{nil, {9}, {1, 1}, {1, 2, 3, 4}} {
		if _, err := s.Reserve("a", "x", ids); err == nil {
			t.Fatal(ids)
		}
	}
	h, err := s.Get(q.Owner, q.Id)
	if err != nil {
		t.Fatal(err)
	}
	if h.Mission != "" {
		t.Fatal(h)
	}
	if _, err := s.Upgrade(q.Owner, q.Id, q.Skill); err == nil {
		t.Fatal("zero points")
	}
	if _, err := s.Reserve(q.Owner, q.Mission, q.Ids); err != nil {
		t.Fatal(err)
	}
	h, err = s.Get(q.Owner, q.Id)
	if err != nil {
		t.Fatal(err)
	}
	if h.Mission != "A" {
		t.Fatal("stale cache")
	}
	q.Owner = "b"
	h, err = s.Get(q.Owner, q.Id)
	if err != nil {
		t.Fatal(err)
	}
	if h.Mission != "" {
		t.Fatal("cross account")
	}
	q.Owner = "a"
	if err := s.Release(q.Owner, q.Mission); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reserve(q.Owner, q.Mission, q.Ids); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.Finish(infra.Event{ID: "A", Owner: "a", XP: 150, Status: "completed"}); err != nil {
			t.Fatal(err)
		}
	}
	h, err = s.Get(q.Owner, q.Id)
	if err != nil {
		t.Fatal(err)
	}
	if h.Ready != 115 || h.Xp != 150 || h.Points != 1 {
		t.Fatal(h)
	}
	if _, err := s.Reserve(q.Owner, q.Mission, q.Ids); err == nil {
		t.Fatal("cooldown")
	}
	h, err = s.Upgrade(q.Owner, q.Id, q.Skill)
	if err != nil || h.Stats[0] != 4 || h.Points != 0 {
		t.Fatal(h)
	}
	q.Id = 90
	if _, err = s.Upgrade(q.Owner, q.Id, q.Skill); err == nil {
		t.Fatal("bad id")
	}
	if err := s.Finish(infra.Event{Status: "missed"}); err != nil {
		t.Fatal(err)
	}
}

func TestOverlappingTeamsReserveOnlyOneMission(t *testing.T) {
	s := fake()
	results := make(chan error, 2)
	for mission, ids := range map[string][]int32{"rescue": {1, 2}, "fire": {3, 2}} {
		go func() { _, err := s.Reserve("sam", mission, ids); results <- err }()
	}
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("expected one reservation, got %v and %v", first, second)
	}
	team, err := s.read("sam")
	if err != nil {
		t.Fatal(err)
	}
	shared := team.Heroes[1].Mission
	if shared == "" {
		t.Fatal("shared hero was not reserved")
	}
	for _, hero := range team.Heroes {
		expected := ""
		if hero.Id == 2 || hero.Id == 1 && shared == "rescue" || hero.Id == 3 && shared == "fire" {
			expected = shared
		}
		if hero.Mission != expected {
			t.Fatalf("hero %d: got %q, want %q", hero.Id, hero.Mission, expected)
		}
	}
}

func TestStorageOffline(t *testing.T) {
	s := fake()
	fail := errors.New("offline")
	s.repo = offline{err: fail}
	q := &pb.Request{Mission: "a", Ids: []int32{1}}

	_, a := s.Get(q.Owner, q.Id)
	_, b := s.Upgrade(q.Owner, q.Id, q.Skill)
	_, c := s.Reserve(q.Owner, q.Mission, q.Ids)
	d := s.Release(q.Owner, q.Mission)
	for _, e := range []error{a, b, c, d} {
		if e != fail {
			t.Fatal(e)
		}
	}
}
