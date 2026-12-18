package service

import (
	"encoding/json"
	"net/http"
)

// возврат отчета в джейсон
func (s stats) report(w http.ResponseWriter, r *http.Request) {
	report, err := s.db.Load(r.URL.Query().Get("owner"))
	if err != nil {
		http.Error(w, "Ошибка статистики", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}
