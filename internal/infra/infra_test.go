package infra

import "testing"

func TestTopic(t *testing.T) {
	for status, want := range map[string]string{"completed": "mission.completed", "failed": "mission.failed", "missed": "mission.cancelled", "cancelled": "mission.cancelled"} {
		if (Event{Status: status}).Topic() != want {
			t.Fatal(status)
		}
	}
}
