package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{
		"/api/health": `"porta":20880`,
		"/api/demo":   `"count":7`,
		"/":           "ara2088-lang",
	} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s -> %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestPostAtlas(t *testing.T) {
	body := `{"applications":[{"name":"Test yeast","sector":"medicine","chassis":"yeast","containment":1,"benefit":80,"maturity":7,"biosafety":90,"dual_use":10}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/atlas", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("post -> %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/atlas", strings.NewReader(`{"applications":[]}`)))
	if rec.Code != 400 {
		t.Fatalf("empty post -> %d", rec.Code)
	}
}
