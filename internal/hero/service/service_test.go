package service

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	pb "sdn/api"
	"sdn/internal/infra"
)

type memory map[string][]byte

func (m memory) Get(k string) []byte { return m[k] }

func (m memory) Put(k string, b []byte) { m[k] = b }

func fake() *service {
	data := memory{}
	return &service{cache: memory{}, versions: map[string]int{}, now: func() int64 { return 100 },
		save: func(k string, t Team) error { data[k], _ = json.Marshal(t); return nil },
		load: func(k string) (Team, error) {
			var v Team
			if data[k] != nil {
				json.Unmarshal(data[k], &v)
			}
			return v, nil
		}}
}

func TestRoster(t *testing.T) {
	s := fake()
	ctx := context.Background()
	q := &pb.Request{Owner: "a", Id: 1, Mission: "A", Ids: []int32{1, 2}}
	list, _ := s.List(ctx, q)
	if len(list.Heroes) != 8 {
		t.Fatal(list)
	}
	for _, ids := range [][]int32{nil, {9}, {1, 1}, {1, 2, 3, 4}} {
		if _, err := s.Reserve(ctx, &pb.Request{Ids: ids, Mission: "x", Owner: "a"}); err == nil {
			t.Fatal(ids)
		}
	}
	h, _ := s.Get(ctx, q)
	if h.Mission != "" {
		t.Fatal(h)
	}
	if _, err := s.Upgrade(ctx, q); err == nil {
		t.Fatal("zero points")
	}
	if _, err := s.Reserve(ctx, q); err != nil {
		t.Fatal(err)
	}
	h, _ = s.Get(ctx, q)
	if h.Mission != "A" {
		t.Fatal("stale cache")
	}
	q.Owner = "b"
	h, _ = s.Get(ctx, q)
	if h.Mission != "" {
		t.Fatal("cross account")
	}
	q.Owner = "a"
	s.Release(ctx, q)
	if _, err := s.Reserve(ctx, q); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		s.finish(infra.Event{ID: "A", Owner: "a", XP: 150, Status: "completed"})
	}
	h, _ = s.Get(ctx, q)
	if h.Ready != 115 || h.Xp != 150 || h.Points != 1 {
		t.Fatal(h)
	}
	if _, err := s.Reserve(ctx, q); err == nil {
		t.Fatal("cooldown")
	}
	h, err := s.Upgrade(ctx, q)
	if err != nil || h.Stats[0] != 4 || h.Points != 0 {
		t.Fatal(h)
	}
	q.Id = 90
	if _, err = s.Upgrade(ctx, q); err == nil {
		t.Fatal("bad id")
	}
	s.finish(infra.Event{Status: "missed"})
}

func TestOverlap(t *testing.T) {
	s := fake()
	var wg sync.WaitGroup
	for _, ids := range [][]int32{{1, 2}, {3, 2}} {
		wg.Add(1)
		go func() { defer wg.Done(); s.Reserve(context.Background(), &pb.Request{Ids: ids, Mission: "abc"}) }()
	}
	wg.Wait()
	team, _ := s.read("")
	n := 0
	for _, h := range team.Heroes {
		if h.Mission != "" {
			n++
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
}

func TestStorageOffline(t *testing.T) {
	s := fake()
	fail := errors.New("offline")
	s.load = func(string) (Team, error) { return Team{}, fail }
	q := &pb.Request{Mission: "a", Ids: []int32{1}}
	ctx := context.Background()
	_, a := s.Get(ctx, q)
	_, b := s.Upgrade(ctx, q)
	_, c := s.Reserve(ctx, q)
	_, d := s.Release(ctx, q)
	for _, e := range []error{a, b, c, d} {
		if e != fail {
			t.Fatal(e)
		}
	}
}
