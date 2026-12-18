package main

import "sdn/internal/incident"

// запуск микросервиса по управлению вызовами
func main() {
	incident.Run()
}
