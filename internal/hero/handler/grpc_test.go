package handler

import (
	"context"
	"testing"

	pb "sdn/api"
	"sdn/internal/hero/model"
	"sdn/internal/hero/service"
)

type teams map[string]model.Team

func (m teams) Load(name string) (model.Team, error)    { return m[name], nil }
func (m teams) Save(name string, team model.Team) error { m[name] = team; return nil }

type cache map[string][]byte

func (m cache) Get(key string) []byte    { return m[key] }
func (m cache) Put(key string, b []byte) { m[key] = b }
func TestHeroRPC(t *testing.T) {
	ctx := context.Background()
	store := teams{}
	h := Heroes{Team: service.New(store, cache{})}
	req := &pb.Request{Owner: "sam", Id: 2, Ids: []int32{2}, Mission: "rescue", Skill: 1}
	all, err := h.List(ctx, req)
	if err != nil || len(all.Heroes) != 8 {
		t.Fatal(all, err)
	}
	team, err := h.Reserve(ctx, req)
	if err != nil || len(team.Heroes) != 1 || team.Heroes[0].Id != 2 {
		t.Fatal(team, err)
	}
	hero, err := h.Get(ctx, req)
	if err != nil || hero.Mission != "rescue" {
		t.Fatal(hero, err)
	}
	if _, err = h.Release(ctx, req); err != nil {
		t.Fatal(err)
	}
	hero, err = h.Get(ctx, req)
	if err != nil || hero.Mission != "" {
		t.Fatal(hero, err)
	}
	if _, err = h.Upgrade(ctx, req); err == nil {
		t.Fatal("upgrade without points")
	}
	store["sam"].Heroes[1].Points = 1
	before := hero.Stats[1]
	hero, err = h.Upgrade(ctx, req)
	if err != nil || hero.Stats[1] != before+1 || hero.Points != 0 {
		t.Fatal(hero, err)
	}
}
