package main

import (
	"errors"
	"math/rand/v2"

	"github.com/google/uuid"

	pb "sdn/api"
	"sdn/internal/infra"
)

type Call struct {
	Template
	ID, Status, Source string
	Until              int64
	Team               []int32
	Chance, XP         int
}

type Shift struct {
	Exhausted      bool
	Number         int
	Status         string
	PausedAt, Next int64
	Calls          []*Call
}

type Account struct {
	Hash    []byte
	Shift   Shift
	Pending []infra.Event
}

func (s *Shift) change(action string, now int64) error {
	switch {
	case action == "start" && (s.Status == "" || s.Status == "closed"):
		*s = Shift{Number: s.Number + 1, Status: "active", Next: now}
	case action == "pause" && s.Status == "active":
		s.PausedAt = now
		s.Status = "paused"
	case action == "resume" && s.Status == "paused":
		delay := now - s.PausedAt
		s.Next += delay
		for _, c := range s.Calls {
			if c.Until > 0 {
				c.Until += delay
			}
		}
		s.PausedAt = 0
		s.Status = "active"
	default:
		return errors.New("Действие недоступно в текущем состоянии смены")
	}
	return nil
}

func (s *Shift) add(t Template, ai bool, now int64) {
	src := "Локальный"
	if ai {
		src = "DeepSeek"
	}
	c := &Call{Template: t, ID: uuid.NewString(), Status: "new", Source: src, Until: now + 60}
	s.Calls = append(s.Calls, c)
	s.Next = now + 30 + rand.Int64N(31)
}

// Каждый навык даёт вклад только в пределах требования. Способность добавляет +2.
func chance(need [5]int32, team []*pb.Hero) int {
	var total [5]int32
	for _, h := range team {
		for i, v := range h.Stats {
			total[i] += v
		}
		total[h.Bonus] += 2
	}
	var have, want int32
	for i, n := range need {
		have += min(n, total[i])
		want += n
	}
	return int(100 * have / want)
}

func (a *Account) finish(owner string, c *Call, status string) {
	c.Status = status
	c.Until = 0
	if status == "completed" {
		c.XP = 50 * c.Level
	}
	if status == "failed" {
		c.XP = 15
	}
	a.Pending = append(a.Pending, infra.Event{Owner: owner, ID: c.ID, Title: c.Title, Team: c.Team, Status: status, XP: c.XP, Shift: a.Shift.Number})
}

func (a *Account) tick(owner string, now int64, roll func(int) int) bool {
	s := &a.Shift
	if s.Status != "active" && s.Status != "closing" {
		return false
	}
	changed, busy := false, false
	for _, c := range s.Calls {
		if c.Until > 0 && c.Until <= now {
			result := "missed"
			if c.Status == "running" {
				result = "failed"
				if roll(100) < c.Chance {
					result = "completed"
				}
			}
			a.finish(owner, c, result)
			changed = true
		}
		busy = busy || c.Status == "running"
	}
	if s.Status == "closing" && !busy {
		s.Status = "closed"
		changed = true
	}
	return changed
}

func (a *Account) end(owner string, now int64) error {
	s := &a.Shift
	if s.Status == "paused" {
		s.change("resume", now)
	}
	if s.Status != "active" {
		return errors.New("Нет активной смены")
	}
	s.Status = "closing"
	for _, c := range s.Calls {
		if c.Status == "new" {
			a.finish(owner, c, "cancelled")
		}
	}
	a.tick(owner, now, rand.IntN)
	return nil
}
