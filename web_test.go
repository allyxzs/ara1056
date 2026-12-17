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
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"ok":true`) ||
		!strings.Contains(body, `"agente":"ara1056"`) || !strings.Contains(body, `"porta":10560`) {
		t.Fatal(body)
	}
}

func TestDemoCatalogAndCheck(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo?lang=pt", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"known":6`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/catalog?lang=es", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Botella de plástico") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"items":["caixa de pizza","pilha"],"lang":"pt"}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/check", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"compost"`) ||
		!strings.Contains(rec.Body.String(), `"special"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/check", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/check", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET check should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1056") {
		t.Fatal("page")
	}
}
