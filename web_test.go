package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var v map[string]any
	json.Unmarshal(rec.Body.Bytes(), &v)
	if v["ok"] != true || v["agente"] != "ara1676" {
		t.Fatalf("health %v", v)
	}
}
func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "summary") {
		t.Fatal("demo missing summary")
	}
}
func TestAnalyzeEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"items":[{"name":"x","value":2,"secondary":1}]}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("analyze code %d", rec.Code)
	}
}
func TestPage(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), "I18N") {
		t.Fatal("page missing i18n")
	}
}
