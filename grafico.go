package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: linha do tempo do acervo da demo + barras por estado de
// preservação. Determinístico byte a byte.
func GraficoSVG() string {
	r, _ := Analisar(AcervoDemo())
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Linha do tempo e preservação do acervo da demo do ARA 597">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f3ead8"/>` + "\n")
	b.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#4a3421">ARA 597 — História &amp; Patrimônio</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="Georgia,serif" font-size="14" fill="#7a5c3e">Linha do tempo do acervo fictício da demo · cada ponto é um item</text>` + "\n")
	// eixo da linha do tempo
	b.WriteString(`<line x1="60" y1="180" x2="760" y2="180" stroke="#8a6d4b" stroke-width="3"/>` + "\n")
	span := float64(r.AnoMaisRecente - r.AnoMaisAntigo)
	if span == 0 {
		span = 1
	}
	for i, m := range r.LinhaDoTempo {
		x := 70 + int(float64(m.Ano-r.AnoMaisAntigo)/span*680)
		acima := i%2 == 0
		yTexto, yLinha := 140, 158
		if !acima {
			yTexto, yLinha = 228, 202
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="180" r="8" fill="#a0522d" stroke="#f3ead8" stroke-width="2"/>`+"\n", x)
		fmt.Fprintf(&b, `<line x1="%d" y1="180" x2="%d" y2="%d" stroke="#8a6d4b"/>`+"\n", x, x, yLinha)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="13" fill="#4a3421" text-anchor="middle">%d</text>`+"\n", x, yTexto, m.Ano)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="11" fill="#7a5c3e" text-anchor="middle">%s</text>`+"\n", x, yTexto+16, m.Codigo)
	}
	// barras por estado
	b.WriteString(`<text x="40" y="292" font-family="Georgia,serif" font-size="17" fill="#4a3421">Estado de preservação registrado</text>` + "\n")
	cores := map[string]string{"bom": "#4e7a3a", "regular": "#b07d2b", "frágil": "#c26d2d", "crítico": "#a63a2e"}
	y := 312
	for _, estado := range []string{"bom", "regular", "frágil", "crítico"} {
		n := r.PorEstado[estado]
		largura := 0
		if r.TotalItens > 0 {
			largura = n * 420 / r.TotalItens
		}
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#4a3421">%s</text>`+"\n", y+14, estado)
		fmt.Fprintf(&b, `<rect x="160" y="%d" width="420" height="16" rx="3" fill="#e2d3b4"/>`+"\n", y)
		if largura > 0 {
			fmt.Fprintf(&b, `<rect x="160" y="%d" width="%d" height="16" rx="3" fill="%s"/>`+"\n", y, largura, cores[estado])
		}
		fmt.Fprintf(&b, `<text x="592" y="%d" font-family="Georgia,serif" font-size="13" fill="#4a3421">%d item(ns)</text>`+"\n", y+14, n)
		y += 30
	}
	b.WriteString(`<text x="40" y="442" font-family="Georgia,serif" font-size="12" fill="#8a6d4b">Estado registrado por você, não laudo técnico. Gráfico gerado pelo próprio ARA 597 (comando grafico).</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
