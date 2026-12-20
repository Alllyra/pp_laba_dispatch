package main

import (
	"net"

	"google.golang.org/grpc"

	pb "sdn/api"
	"sdn/internal/hero/handler"
	"sdn/internal/hero/repository"
	"sdn/internal/hero/service"
	"sdn/internal/infra"
)

// запуск микросервиса по управлению героями
func main() {
	repo := repository.New(infra.Open("heroes_db"))
	s := service.New(repo, infra.NewCache())
	go infra.Consume("heroes", s.Finish)
	l, err := net.Listen("tcp", ":50051")
	infra.Must(err)
	server := grpc.NewServer()
	pb.RegisterHeroesServer(server, &handler.Heroes{Team: s})
	infra.Must(server.Serve(l))
}
