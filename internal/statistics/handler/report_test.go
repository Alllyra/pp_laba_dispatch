package handler

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"sdn/internal/infra"
	"sdn/internal/statistics/model"
	"sdn/internal/statistics/service"
)

type memory struct {
	r   model.Report
	err error
}

func (m *memory) Load(string) (model.Report, error) { return m.r, m.err }

func (m *memory) Save(_ string, r model.Report) error { m.r = r; return nil }

func TestReportIgnoresRepeatedMission(t *testing.T) {
	m := &memory{}
	s := service.New(m)
	e := infra.Event{ID: "a", Title: "Кот", Status: "completed", Team: []int32{1}}
	for range 2 {
		if err := s.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/report?owner=user", nil)
	Report(s)(w, r)
	var report model.Report
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || len(report.History) != 1 || report.History[0].ID != e.ID || report.History[0].Title != e.Title || report.Ranking[1].Success != 1 {
		t.Fatal(w.Code, report)
	}
	m.err = errors.New("db")
	w = httptest.NewRecorder()
	Report(s)(w, r)
	if w.Code != 500 {
		t.Fatal(w.Code)
	}
}
