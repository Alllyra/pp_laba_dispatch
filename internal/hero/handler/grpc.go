package handler

import (
	"context"

	pb "sdn/api"
	"sdn/internal/hero/service"
)

type Heroes struct {
	pb.UnimplementedHeroesServer
	Team *service.Service
}

func (h *Heroes) List(_ context.Context, r *pb.Request) (*pb.Roster, error) {
	return h.Team.List(r.Owner)
}

func (h *Heroes) Get(_ context.Context, r *pb.Request) (*pb.Hero, error) {
	return h.Team.Get(r.Owner, r.Id)
}

func (h *Heroes) Upgrade(_ context.Context, r *pb.Request) (*pb.Hero, error) {
	return h.Team.Upgrade(r.Owner, r.Id, r.Skill)
}

func (h *Heroes) Reserve(_ context.Context, r *pb.Request) (*pb.Roster, error) {
	return h.Team.Reserve(r.Owner, r.Mission, r.Ids)
}

func (h *Heroes) Release(_ context.Context, r *pb.Request) (*pb.Roster, error) {
	return &pb.Roster{}, h.Team.Release(r.Owner, r.Mission)
}
