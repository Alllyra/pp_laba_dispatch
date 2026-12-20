package service

import (
	"context"
	"errors"
	"google.golang.org/grpc"
	pb "sdn/api"
	"sdn/internal/incident/model"
	"testing"
)

type roster struct {
	pb.HeroesClient
	mission string
}

func (r *roster) Reserve(_ context.Context, q *pb.Request, _ ...grpc.CallOption) (*pb.Roster, error) {
	if len(q.Ids) == 0 {
		return nil, errors.New("empty team")
	}
	r.mission = q.Mission
	return &pb.Roster{Heroes: []*pb.Hero{{Stats: []int32{10, 10, 10, 10, 10}}}}, nil
}
func (r *roster) Release(_ context.Context, q *pb.Request, _ ...grpc.CallOption) (*pb.Roster, error) {
	if q.Mission != r.mission {
		return nil, errors.New("unknown mission")
	}
	r.mission = ""
	return &pb.Roster{}, nil
}
func TestAssignment(t *testing.T) {
	s := mockServer()
	heroes := &roster{}
	s.heroes = heroes
	s.Restore("sam", model.Account{})
	a := s.users["sam"]
	run := func(cmd Command, wantError bool) {
		t.Helper()
		_, err := s.HandleShift(context.Background(), "sam", cmd)
		if (err != nil) != wantError {
			t.Fatal(cmd, err)
		}
	}
	run(Command{Action: "calls"}, true)
	run(Command{Action: "start"}, false)
	run(Command{Action: "pause"}, false)
	run(Command{Action: "resume"}, false)
	call := a.Shift.Calls[0]
	run(Command{Action: "assign", CallID: call.ID, InvalidTeam: true}, true)
	run(Command{Action: "assign", CallID: call.ID}, true)
	assign := Command{Action: "assign", CallID: call.ID, IDs: []int32{2}}
	run(assign, false)
	if call.Status != "running" || call.Chance != 100 || heroes.mission != call.ID || call.Until != 100+int64(10*call.Level+10) {
		t.Fatal(call)
	}
	run(assign, true)
	cancel := Command{Action: "cancel", CallID: call.ID}
	heroes.mission = "other"
	run(cancel, true)
	if call.Status != "running" {
		t.Fatal(call)
	}
	heroes.mission = call.ID
	run(cancel, false)
	if call.Status != "cancelled" || heroes.mission != "" || len(a.Pending) != 1 {
		t.Fatal(a)
	}
	run(Command{Action: "calls"}, false)
	run(Command{Action: "end"}, false)
	if a.Shift.Status != "closed" || len(a.Pending) != 2 {
		t.Fatal(a)
	}
}
