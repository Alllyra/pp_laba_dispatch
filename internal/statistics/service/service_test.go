package service

import (
	"testing"

	"sdn/internal/infra"
)

func TestRanking(t *testing.T) {
	var r Report
	for _, status := range []string{"completed", "failed", "cancelled", "missed"} {
		e := infra.Event{ID: status, Status: status}
		if status == "completed" || status == "failed" {
			e.Team = []int32{1, 4}
		}
		if !r.Add(e) || r.Add(e) {
			t.Fatal(status)
		}
	}
	if len(r.History) != 4 || r.Ranking[1] != (Score{Total: 2, Success: 1}) || len(r.Ranking) != 2 {
		t.Fatal(r)
	}
}
