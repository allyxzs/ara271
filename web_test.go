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
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara271" || corpo["porta"] != float64(2710) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoEPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var r Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Dimensoes) != 6 {
		t.Fatalf("dimensões = %d", len(r.Dimensoes))
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Pertencimento") {
		t.Fatal("página não serviu")
	}
}

func TestPostAnalisar(t *testing.T) {
	corpo := `{"comunidade":"Nova","dimensoes":[{"nome":"Acolhimento","nota":4.5,"respostas":12}],"praticas":[]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var r Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.IndicePulso != 90 {
		t.Fatalf("índice = %.1f, esperado 90", r.IndicePulso)
	}
}

func TestPostInvalido(t *testing.T) {
	for _, corpo := range []string{`{}`, `não é json`} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo))
		novoMux().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("corpo %q: status %d, esperado 400", corpo, rec.Code)
		}
	}
}
