package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	s := NovoServidor()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var h map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil || h["ok"] != true || h["agente"] != "ara597" || h["porta"] != float64(5970) {
		t.Fatalf("health inesperado: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "H-003") {
		t.Fatalf("demo inesperada: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Arquivo Histórico") {
		t.Fatalf("página inesperada: %d", rec.Code)
	}
}

func TestAnalisarPOST(t *testing.T) {
	s := NovoServidor()
	corpo := `{"acervo":{"nome":"Teste","itens":[{"codigo":"T-1","titulo":"Carta","tipo":"documento","ano":1930,"origem":"x","fonte":"doação","estado":"crítico","localizacao":"Caixa 1"}]}}`
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"totalItens":1`) {
		t.Fatalf("POST analisar: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(`{"acervo":{"nome":"x","itens":[]}}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("acervo vazio deveria dar 400, deu %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET em analisar deveria dar 405, deu %d", rec.Code)
	}
}
