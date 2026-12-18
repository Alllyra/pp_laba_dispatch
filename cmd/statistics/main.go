package main

import "sdn/internal/statistics"

// запуск микросервиса по управлению статистикой
func main() {
	statistics.Run()
}
