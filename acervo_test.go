package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	if RodarDemo() != RodarDemo() {
		t.Fatal("demo não determinística")
	}
	r, err := Analisar(AcervoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalItens != 8 || r.AnoMaisAntigo != 1958 || r.AnoMaisRecente != 2019 || r.AmplitudeAnos != 61 {
		t.Fatalf("resumo inesperado: %+v", r)
	}
	if r.IndicePreservacao != 62.5 {
		t.Fatalf("índice = %v, esperado 62.5", r.IndicePreservacao)
	}
	if len(r.Prioritarios) != 3 || len(r.SemFonte) != 1 || r.SemFonte[0] != "H-006" {
		t.Fatalf("prioritários/sem fonte: %d %v", len(r.Prioritarios), r.SemFonte)
	}
	if r.PorTipo["documento"] != 3 || r.PorEstado["bom"] != 3 {
		t.Fatalf("contagens: %v %v", r.PorTipo, r.PorEstado)
	}
	if r.LinhaDoTempo[0].Codigo != "H-003" || r.LinhaDoTempo[7].Codigo != "H-004" {
		t.Fatalf("linha do tempo fora de ordem: %+v", r.LinhaDoTempo)
	}
}

func TestSeculo(t *testing.T) {
	casos := map[int]string{1889: "XIX", 2000: "XX", 2001: "XXI", 1: "I", 100: "I", 101: "II", -44: "I a.C.", -150: "II a.C."}
	for ano, esperado := range casos {
		if got := Seculo(ano); got != esperado {
			t.Errorf("Seculo(%d)=%s, esperado %s", ano, got, esperado)
		}
	}
}

func TestValidacao(t *testing.T) {
	base := AcervoDemo()
	duplicado := Acervo{Nome: "x", Itens: []Item{base.Itens[0], base.Itens[0]}}
	if err := Validar(duplicado); err == nil {
		t.Fatal("código duplicado deveria falhar")
	}
	estadoRuim := Acervo{Nome: "x", Itens: []Item{{Codigo: "A", Titulo: "t", Ano: 1900, Estado: "ótimo"}}}
	if err := Validar(estadoRuim); err == nil {
		t.Fatal("estado inválido deveria falhar")
	}
	semAno := Acervo{Nome: "x", Itens: []Item{{Codigo: "A", Titulo: "t", Estado: "bom"}}}
	if err := Validar(semAno); err == nil {
		t.Fatal("ano zero deveria falhar")
	}
	if _, err := LerAcervo([]byte("{quebrado")); err == nil {
		t.Fatal("JSON quebrado deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "ARA 597") || !strings.Contains(g, "1958") {
		t.Fatal("gráfico não determinístico ou incompleto")
	}
}
