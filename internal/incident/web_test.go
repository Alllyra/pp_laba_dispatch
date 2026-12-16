package incident

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestPanel(t *testing.T) {
	mux := mockServer().panel()
	for _, p := range []string{"/", "/docs.html", "/style.css", "/app.js", "/swagger/swagger-ui-bundle.js", "/openapi.json"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatal(p, w.Code)
		}
		if p == "/openapi.json" {
			var spec struct{ Paths map[string]any }
			if json.Unmarshal(w.Body.Bytes(), &spec) != nil || len(spec.Paths) != 15 {
				t.Fatal("spec")
			}
		}
	}
}
