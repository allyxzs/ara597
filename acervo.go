// ARA 597 — História & Patrimônio: acervo local, fontes, preservação e
// linha do tempo. Só biblioteca padrão, nenhum dado sai da máquina.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

const Versao = "1.0.0"
const Porta = 5970
const DataDemo = "2026-12-15"
const Ressalva = "Organização de acervo pessoal/comunitário: não substitui arquivista, museólogo ou historiador, não autentica peças nem atesta procedência. Estado de preservação é o que você registrou, não laudo técnico."

type Item struct {
	Codigo      string `json:"codigo"`
	Titulo      string `json:"titulo"`
	Tipo        string `json:"tipo"` // documento, foto, objeto, áudio, mapa, livro...
	Ano         int    `json:"ano"`  // ano de origem (negativo = a.C.)
	Origem      string `json:"origem"`
	Fonte       string `json:"fonte"`       // doação, compra, entrevista, arquivo público...
	Estado      string `json:"estado"`      // bom, regular, frágil, crítico
	Localizacao string `json:"localizacao"` // caixa/prateleira
	Descricao   string `json:"descricao,omitempty"`
}

type Acervo struct {
	Nome  string `json:"nome"`
	Itens []Item `json:"itens"`
}

type Marco struct {
	Ano    int    `json:"ano"`
	Seculo string `json:"seculo"`
	Codigo string `json:"codigo"`
	Titulo string `json:"titulo"`
	Tipo   string `json:"tipo"`
}

type Resumo struct {
	Nome              string         `json:"nome"`
	TotalItens        int            `json:"totalItens"`
	PorTipo           map[string]int `json:"porTipo"`
	PorEstado         map[string]int `json:"porEstado"`
	IndicePreservacao float64        `json:"indicePreservacao"` // % bom+regular
	Prioritarios      []Item         `json:"prioritarios"`      // frágil/crítico
	SemFonte          []string       `json:"semFonte"`          // códigos sem fonte registrada
	FontesDistintas   int            `json:"fontesDistintas"`
	AnoMaisAntigo     int            `json:"anoMaisAntigo"`
	AnoMaisRecente    int            `json:"anoMaisRecente"`
	AmplitudeAnos     int            `json:"amplitudeAnos"`
	LinhaDoTempo      []Marco        `json:"linhaDoTempo"`
	Ressalva          string         `json:"ressalva"`
}

var estadosValidos = map[string]bool{"bom": true, "regular": true, "frágil": true, "crítico": true}

func LerAcervo(dados []byte) (Acervo, error) {
	var a Acervo
	if err := json.Unmarshal(dados, &a); err != nil {
		return a, fmt.Errorf("JSON inválido: %w", err)
	}
	return a, Validar(a)
}

func Validar(a Acervo) error {
	if strings.TrimSpace(a.Nome) == "" {
		return fmt.Errorf("acervo sem nome")
	}
	if len(a.Itens) == 0 {
		return fmt.Errorf("acervo sem itens")
	}
	vistos := map[string]bool{}
	for _, it := range a.Itens {
		if strings.TrimSpace(it.Codigo) == "" || strings.TrimSpace(it.Titulo) == "" {
			return fmt.Errorf("item sem código ou título")
		}
		if vistos[it.Codigo] {
			return fmt.Errorf("código duplicado: %s", it.Codigo)
		}
		vistos[it.Codigo] = true
		if it.Ano == 0 {
			return fmt.Errorf("item %s sem ano de origem (use negativo para a.C.)", it.Codigo)
		}
		if !estadosValidos[strings.ToLower(it.Estado)] {
			return fmt.Errorf("item %s com estado inválido %q (use bom, regular, frágil ou crítico)", it.Codigo, it.Estado)
		}
	}
	return nil
}

// Seculo devolve o século em algarismos romanos (ex.: 1889 -> XIX, -44 -> I a.C.).
func Seculo(ano int) string {
	if ano == 0 {
		return "—"
	}
	abs := ano
	sufixo := ""
	if ano < 0 {
		abs = -ano
		sufixo = " a.C."
	}
	s := (abs-1)/100 + 1
	return romano(s) + sufixo
}

func romano(n int) string {
	pares := []struct {
		v int
		s string
	}{{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}}
	var b strings.Builder
	for _, p := range pares {
		for n >= p.v {
			b.WriteString(p.s)
			n -= p.v
		}
	}
	return b.String()
}

func Analisar(a Acervo) (Resumo, error) {
	if err := Validar(a); err != nil {
		return Resumo{}, err
	}
	r := Resumo{Nome: a.Nome, TotalItens: len(a.Itens),
		PorTipo: map[string]int{}, PorEstado: map[string]int{},
		Prioritarios: []Item{}, SemFonte: []string{}, Ressalva: Ressalva}
	fontes := map[string]bool{}
	ordenados := append([]Item(nil), a.Itens...)
	sort.SliceStable(ordenados, func(i, j int) bool {
		if ordenados[i].Ano != ordenados[j].Ano {
			return ordenados[i].Ano < ordenados[j].Ano
		}
		return ordenados[i].Codigo < ordenados[j].Codigo
	})
	for _, it := range ordenados {
		r.PorTipo[it.Tipo]++
		estado := strings.ToLower(it.Estado)
		r.PorEstado[estado]++
		if estado == "frágil" || estado == "crítico" {
			r.Prioritarios = append(r.Prioritarios, it)
		}
		if strings.TrimSpace(it.Fonte) == "" {
			r.SemFonte = append(r.SemFonte, it.Codigo)
		} else {
			fontes[strings.ToLower(strings.TrimSpace(it.Fonte))] = true
		}
		r.LinhaDoTempo = append(r.LinhaDoTempo, Marco{Ano: it.Ano, Seculo: Seculo(it.Ano),
			Codigo: it.Codigo, Titulo: it.Titulo, Tipo: it.Tipo})
	}
	r.FontesDistintas = len(fontes)
	bons := r.PorEstado["bom"] + r.PorEstado["regular"]
	r.IndicePreservacao = arred1(float64(bons) / float64(len(a.Itens)) * 100)
	r.AnoMaisAntigo = ordenados[0].Ano
	r.AnoMaisRecente = ordenados[len(ordenados)-1].Ano
	r.AmplitudeAnos = r.AnoMaisRecente - r.AnoMaisAntigo
	return r, nil
}

func arred1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// OrdenarContagem devolve chaves ordenadas por contagem desc, nome asc.
func OrdenarContagem(m map[string]int) []string {
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	sort.Slice(chaves, func(i, j int) bool {
		if m[chaves[i]] != m[chaves[j]] {
			return m[chaves[i]] > m[chaves[j]]
		}
		return chaves[i] < chaves[j]
	})
	return chaves
}
