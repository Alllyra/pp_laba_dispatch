package main

import (
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "sdn/api"
	"sdn/internal/incident/handler"
	"sdn/internal/incident/repository"
	"sdn/internal/incident/service"
	"sdn/internal/infra"
)

// запуск микросервиса по управлению вызовами
func main() {
	repo := repository.New(infra.Open("incidents_db"))
	conn, err := grpc.NewClient("passthrough:///hero:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	infra.Must(err)
	defer conn.Close()
	conn.Connect()
	heroes := pb.NewHeroesClient(conn)
	s := service.New(heroes, repo.Save, infra.NewProducer().Publish)
	owners, err := repo.Owners()
	infra.Must(err)
	for _, name := range owners {
		account, err := repo.Load(name)
		infra.Must(err)
		s.Restore(name, account)
	}
	go s.Run()
	infra.Must(http.ListenAndServe(":8080", handler.New(s, heroes, "http://statistics:8081/report")))
}
