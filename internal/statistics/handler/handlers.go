package handler

import (
	"encoding/json"
	"net/http"

	"sdn/internal/statistics/service"
)

// возврат отчета в джейсон
func Report(s service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		report, err := s.Report(r.URL.Query().Get("owner"))
		if err != nil {
			http.Error(w, "Ошибка статистики", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	}
}
