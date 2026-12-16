package statistics

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"sdn/internal/infra"
)

type memory struct {
	r   Report
	err error
}

func (m *memory) Load(string) (Report, error) { return m.r, m.err }

func (m *memory) Save(_ string, r Report) error { m.r = r; return nil }

func TestService(t *testing.T) {
	m := &memory{}
	s := stats{m}
	e := infra.Event{ID: "a", Title: "Кот", Status: "completed", Team: []int32{1}}
	s.record(e)
	s.record(e)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/report?owner=user", nil)
	s.report(w, r)
	if strings.Count(w.Body.String(), "Кот") != 1 {
		t.Fatal(w.Body)
	}
	m.err = errors.New("db")
	w = httptest.NewRecorder()
	s.report(w, r)
	if w.Code != 500 {
		t.Fatal(w.Code)
	}
}
