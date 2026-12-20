package service

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"

	pb "sdn/api"
	"sdn/internal/incident/model"
)

type Command struct {
	Action, CallID string
	IDs            []int32
	InvalidTeam    bool
}

func (s *Service) HandleShift(ctx context.Context, name string, cmd Command) (any, error) {
	s.mu.Lock()
	d := s.users[name]
	s.mu.Unlock()
	d.mu.Lock()
	defer d.mu.Unlock()
	now := s.now()
	if d.Tick(name, now, rand.IntN) {
		if err := s.save(name, d.Account); err != nil {
			return nil, err
		}
	}
	if cmd.Action == "state" {
		shift := d.Shift
		shift.Calls = slices.Clone(shift.Calls)
		for j, call := range shift.Calls {
			copyCall := *call
			shift.Calls[j] = &copyCall
		}
		return map[string]any{
			"Login": name, "Shift": shift, "Now": now,
			"Generating": d.generating, "AI": s.ai.key != "", "Exhausted": shift.Exhausted,
		}, nil
	}
	if err := s.action(ctx, cmd, name, d, now); err != nil {
		return nil, err
	}
	return true, s.save(name, d.Account)
}

// выбор действия
func (s *Service) action(ctx context.Context, cmd Command, name string, a *dispatcher, now int64) error {
	shift := &a.Shift
	switch cmd.Action {
	case "end":
		return a.End(name, now)
	case "start", "pause", "resume":
		err := shift.Change(cmd.Action, now)
		if err == nil && shift.Next <= now && shift.Status == "active" {
			s.generate(name, a)
		}
		return err
	}
	if shift.Status != "active" {
		return errors.New("Смена не активна")
	}
	if cmd.Action == "calls" {
		if !s.generate(name, a) {
			return errors.New("Вызов уже создаётся или все сюжеты смены использованы")
		}
		return nil
	}
	return s.updateCall(ctx, cmd, name, &a.Account, now)
}

// назначение героев и отмена вызова
func (s *Service) updateCall(ctx context.Context, cmd Command, name string, a *model.Account, now int64) error {
	for _, c := range a.Shift.Calls {
		if c.ID != cmd.CallID {
			continue
		}
		q := &pb.Request{Owner: name, Mission: c.ID}
		if cmd.Action == "cancel" && (c.Status == "running" || c.Status == "new") {
			if c.Status == "running" {
				if _, err := s.heroes.Release(ctx, q); err != nil {
					return err
				}
			}
			a.Finish(name, c, "cancelled")
			return nil
		}
		if c.Status != "new" {
			break
		}
		if cmd.InvalidTeam {
			return errors.New("Укажите команду")
		}
		q.Ids = cmd.IDs
		team, err := s.heroes.Reserve(ctx, q)
		if err != nil {
			return err
		}
		c.Team = cmd.IDs
		c.Chance = model.Chance(c.Need, team.Heroes)
		c.Status = "running"
		c.Until = now + int64(10*c.Level+10)
		return nil
	}
	return errors.New("Вызов уже обработан или не найден")
}
