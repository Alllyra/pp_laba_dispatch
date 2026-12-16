package statistics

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
		if !r.add(e) || r.add(e) {
			t.Fatal(status)
		}
	}
	if len(r.History) != 4 || r.Ranking[1] != (Score{2, 1}) || len(r.Ranking) != 2 {
		t.Fatal(r)
	}
}
