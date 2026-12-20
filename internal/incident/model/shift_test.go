package model

import (
	pb "sdn/api"
	"testing"
)

func TestClock(t *testing.T) {
	for _, roll := range []int{0, 99} {
		a := Account{}
		s := &a.Shift
		s.Change("start", 1)
		s.Add(Calls[0], true, 1)
		c := s.Calls[0]
		c.Status = "running"
		c.Chance = 50
		s.Change("pause", 4)
		if a.Tick("a", 100, nil) {
			t.Fatal("paused")
		}
		s.Change("resume", 104)
		if c.Until != 161 {
			t.Fatal(c)
		}
		a.End("a", 105)
		if s.Status != "closing" {
			t.Fatal(s)
		}
		a.Tick("a", 161, func(int) int { return roll })
		if (c.Status == "completed") != (roll == 0) || s.Status != "closed" {
			t.Fatal(s)
		}
	}
	if Chance([5]int32{4, 0, 0, 0, 0}, []*pb.Hero{{Bonus: 0}}) != 50 {
		t.Fatal("bonus")
	}
}

func TestShiftExhaustion(t *testing.T) {
	var a Account
	s := &a.Shift
	if a.End("sam", 0) == nil {
		t.Fatal("no active shift")
	}
	if err := s.Change("start", 10); err != nil {
		t.Fatal(err)
	}
	if s.Change("start", 11) == nil {
		t.Fatal("started twice")
	}
	for range Calls {
		template, ok := s.Choose()
		if !ok || s.Has(template.Title) {
			t.Fatal(template.Title)
		}
		s.Add(template, false, 12)
	}
	if !s.Exhausted {
		t.Fatal("countdown still active")
	}
	if err := s.Change("pause", 15); err != nil {
		t.Fatal(err)
	}
	if err := a.End("sam", 18); err != nil {
		t.Fatal(err)
	}
	if len(a.Pending) != len(Calls) || s.Status != "closed" {
		t.Fatal(a.Pending)
	}
	for _, e := range a.Pending {
		if e.Status != "cancelled" || e.XP != 0 {
			t.Fatal(e)
		}
	}
	if err := s.Change("start", 20); err != nil || s.Number != 2 || s.Exhausted || len(s.Calls) != 0 {
		t.Fatal(s, err)
	}
}
func TestSkillLimit(t *testing.T) {
	if Chance([5]int32{5, 5}, []*pb.Hero{{Stats: []int32{9, 1}, Bonus: 1}}) != 80 {
		t.Fatal("unused strength counted")
	}
}
