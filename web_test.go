package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1408"`) ||
		!strings.Contains(rec.Body.String(), `"porta":14080`) {
		t.Fatalf("health wrong: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAndEstimateAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"bortle":4`) {
		t.Fatalf("demo wrong: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/estimate", strings.NewReader(`{"site":"x","sqm":18.1}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"bortle":9`) {
		t.Fatalf("estimate wrong: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Dark Sky Finder") {
		t.Fatal("index page wrong")
	}
}
