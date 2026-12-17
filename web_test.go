package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Body.String() != `{"ok":true,"agente":"ara1356","porta":13560}` {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestDemoAndRouteAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var demo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil {
		t.Fatal(err)
	}
	if items, ok := demo["items"].([]any); !ok || len(items) != 7 {
		t.Fatalf("demo items = %v", demo["items"])
	}
	body := strings.NewReader(`{"stops":[{"name":"A","craft":"lace","x_km":3,"y_km":4,"visit_min":30,"story":90}]}`)
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("route status %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad input status %d", rec.Code)
	}
}

func TestPageTrilingualEqualKeys(t *testing.T) {
	keys := []string{"title", "subtitle", "demo", "run", "input", "results", "empty",
		"metric1", "metric2", "metric3", "value", "note", "footer", "loading", "error",
		"hero", "note_a", "note_b", "note_c"}
	for _, k := range keys {
		if n := strings.Count(paginaHTML, `"`+k+`":`); n != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", k, n)
		}
	}
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1356-lang"} {
		if !strings.Contains(paginaHTML, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
}

func TestReadmesCrossLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, frag := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), frag) {
				t.Fatalf("%s missing %s", name, frag)
			}
		}
	}
}
