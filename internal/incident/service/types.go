package service

import (
	pb "sdn/api"
	model "sdn/internal/incident/model"
	"sync"
)

type Story = model.Story
type Template = model.Template
type Call = model.Call
type Shift = model.Shift
type Account = model.Account

type dispatcher struct {
	mu sync.Mutex
	Account
	generating bool
}

var calls = model.Calls

func chance(need [5]int32, team []*pb.Hero) int { return model.Chance(need, team) }
