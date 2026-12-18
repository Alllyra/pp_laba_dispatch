package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	pb "sdn/api"
)

// рест запрос к сервису героев
func (s *server) hero(ctx context.Context, r *http.Request, name string) (any, error) {
	q := &pb.Request{Owner: name}
	if r.PathValue("hero") == "" {
		return s.heroes.List(ctx, q)
	}
	n, err := strconv.Atoi(r.PathValue("hero"))
	if err != nil || n < 1 || n > 8 {
		return nil, errors.New("Неверный номер героя")
	}
	q.Id = int32(n)
	if r.Method == "GET" {
		return s.heroes.Get(ctx, q)
	}
	var in struct{ Skill *int32 }
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.Skill == nil {
		return nil, errors.New("Выберите навык")
	}
	q.Skill = *in.Skill
	return s.heroes.Upgrade(ctx, q)
}
