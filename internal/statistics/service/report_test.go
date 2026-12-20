package service

import (
	"errors"
	"sdn/internal/infra"
	"sdn/internal/statistics/model"
	"testing"
)

type reports map[string]model.Report

func (r reports) Load(owner string) (model.Report, error) {
	if owner == "" {
		return model.Report{}, errors.New("missing owner")
	}
	return r[owner], nil
}
func (r reports) Save(owner string, v model.Report) error { r[owner] = v; return nil }
func TestEventIsolation(t *testing.T) {
	s := New(reports{})
	e := infra.Event{ID: "one", Team: []int32{1}, Status: "completed"}
	if s.Record(e) == nil {
		t.Fatal("load error ignored")
	}
	for _, owner := range []string{"alice", "alice", "bob"} {
		e.Owner = owner
		if err := s.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	for _, owner := range []string{"alice", "bob"} {
		r, err := s.Report(owner)
		if err != nil || len(r.History) != 1 || r.History[0].Owner != owner || r.Ranking[1].Total != 1 {
			t.Fatal(r, err)
		}
	}
}
