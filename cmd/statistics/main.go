package main

import (
	"net/http"

	"sdn/internal/infra"
	"sdn/internal/statistics/handler"
	"sdn/internal/statistics/repository"
	"sdn/internal/statistics/service"
)

// запуск микросервиса по управлению статистикой
func main() {
	s := service.New(repository.New(infra.Open("statistics_db")))
	go infra.Consume("statistics", s.Record)
	http.HandleFunc("GET /report", handler.Report(s))
	infra.Must(http.ListenAndServe(":8081", nil))
}
