package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	pb "sdn/api"
	model "sdn/internal/incident/model"
)

// выбор действия
func (s *server) action(ctx context.Context, r *http.Request, name string, a *dispatcher, now int64) error {
	shift := &a.Shift
	switch r.URL.Path {
	case "/api/shift/end":
		return a.End(name, now)
	case "/api/shift/start", "/api/shift/pause", "/api/shift/resume":
		err := shift.Change(strings.TrimPrefix(r.URL.Path, "/api/shift/"), now)
		if err == nil && shift.Next <= now && shift.Status == "active" {
			s.generate(name, a)
		}
		return err
	}
	if shift.Status != "active" {
		return errors.New("Смена не активна")
	}
	if r.URL.Path == "/api/calls" {
		if !s.generate(name, a) {
			return errors.New("Вызов уже создаётся или все сюжеты смены использованы")
		}
		return nil
	}
	return s.updateCall(ctx, r, name, &a.Account, now)
}

// назначение героев и отмена вызова
func (s *server) updateCall(ctx context.Context, r *http.Request, name string, a *Account, now int64) error {
	for _, c := range a.Shift.Calls {
		if c.ID != r.PathValue("call") {
			continue
		}
		q := &pb.Request{Owner: name, Mission: c.ID}
		if strings.HasSuffix(r.URL.Path, "/cancel") && (c.Status == "running" || c.Status == "new") {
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
		var data struct{ IDs []int32 }
		if json.NewDecoder(r.Body).Decode(&data) != nil {
			return errors.New("Укажите команду")
		}
		q.Ids = data.IDs
		team, err := s.heroes.Reserve(ctx, q)
		if err != nil {
			return err
		}
		c.Team = data.IDs
		c.Chance = model.Chance(c.Need, team.Heroes)
		c.Status = "running"
		c.Until = now + int64(10*c.Level+10)
		return nil
	}
	return errors.New("Вызов уже обработан или не найден")
}
