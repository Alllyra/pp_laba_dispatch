package api_test

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"net"
	pb "sdn/api"
	"testing"
	"time"
)

// Сервер-эхо для проверки полей контракта без PostgreSQL и сети.
type echo struct{ pb.UnimplementedHeroesServer }

func (e echo) Get(_ context.Context, r *pb.Request) (*pb.Hero, error) {
	return &pb.Hero{Id: r.GetId(), Mission: r.GetMission(), Name: r.GetOwner(), Bonus: r.GetSkill(), Stats: r.GetIds(), Ready: 100, Xp: 150, Points: 1, Power: "Ветер"}, nil
}
func (e echo) Upgrade(ctx context.Context, r *pb.Request) (*pb.Hero, error) { return e.Get(ctx, r) }
func (e echo) List(ctx context.Context, r *pb.Request) (*pb.Roster, error) {
	h, _ := e.Get(ctx, r)
	return &pb.Roster{Heroes: []*pb.Hero{h}}, nil
}
func (e echo) Reserve(ctx context.Context, r *pb.Request) (*pb.Roster, error) { return e.List(ctx, r) }
func (e echo) Release(ctx context.Context, r *pb.Request) (*pb.Roster, error) { return e.List(ctx, r) }

func client(t *testing.T, server pb.HeroesServer, opts ...grpc.ServerOption) pb.HeroesClient {
	l := bufconn.Listen(1 << 20)
	s := grpc.NewServer(opts...)
	pb.RegisterHeroesServer(s, server)
	go s.Serve(l)
	t.Cleanup(s.Stop)
	c, err := grpc.NewClient("passthrough:///buf", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return l.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return pb.NewHeroesClient(c)
}
func TestWire(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := client(t, echo{})
	q := &pb.Request{Id: 4, Owner: "диспетчер", Ids: []int32{4, 2}, Mission: "42", Skill: 3}
	check := func(h *pb.Hero, err error) {
		t.Helper()
		if err != nil || h.GetId() != 4 || h.GetName() != q.Owner || h.GetMission() != q.Mission || h.GetPower() != "Ветер" || h.GetBonus() != 3 || h.GetReady() != 100 || h.GetPoints() != 1 || h.GetXp() != 150 || len(h.GetStats()) != 2 || h.GetStats()[1] != 2 {
			t.Fatal(h, err)
		}
	}
	check(c.Get(ctx, q))
	check(c.Upgrade(ctx, q))
	roster := func(r *pb.Roster, err error) {
		t.Helper()
		if err != nil || len(r.GetHeroes()) != 1 {
			t.Fatal(r, err)
		}
		check(r.Heroes[0], nil)
	}
	roster(c.List(ctx, q))
	roster(c.Reserve(ctx, q))
	roster(c.Release(ctx, q))
}

// Проксирование ошибочного ответа через перехватчик gRPC.
func TestRPCStatus(t *testing.T) {
	wrap := grpc.UnaryInterceptor(func(ctx context.Context, v any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if v.(*pb.Request).GetOwner() == "" {
			return nil, status.Error(codes.Unauthenticated, "owner")
		}
		return next(ctx, v)
	})
	c := client(t, pb.UnimplementedHeroesServer{}, wrap)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	check := func(v any, err error) {
		t.Helper()
		if status.Code(err) != codes.Unimplemented {
			t.Fatal(v, err)
		}
	}
	q := &pb.Request{Owner: "example"}
	check(c.Get(ctx, q))
	check(c.List(ctx, q))
	check(c.Reserve(ctx, q))
	check(c.Release(ctx, q))
	check(c.Upgrade(ctx, q))
	if _, err := c.Get(ctx, &pb.Request{}); status.Code(err) != codes.Unauthenticated {
		t.Fatal(err)
	}
}
