package main

import "fmt"

// Acervo fictício e fixo da demo (offline, determinístico).
func AcervoDemo() Acervo {
	return Acervo{Nome: "Acervo do bairro (exemplo fictício)", Itens: []Item{
		{Codigo: "H-001", Titulo: "Ata de fundação da associação de moradores", Tipo: "documento", Ano: 1962, Origem: "Bairro fictício", Fonte: "Doação da família fundadora", Estado: "frágil", Localizacao: "Caixa 1 · prateleira A", Descricao: "Papel amarelado, tinta desbotando."},
		{Codigo: "H-002", Titulo: "Fotografia da praça na inauguração", Tipo: "foto", Ano: 1965, Origem: "Praça central fictícia", Fonte: "Álbum de moradora", Estado: "regular", Localizacao: "Caixa 1 · prateleira A"},
		{Codigo: "H-003", Titulo: "Mapa manuscrito das primeiras ruas", Tipo: "mapa", Ano: 1958, Origem: "Loteamento fictício", Fonte: "Arquivo público municipal", Estado: "crítico", Localizacao: "Caixa 2 · prateleira B", Descricao: "Rasgos nas dobras; digitalizar antes de manusear."},
		{Codigo: "H-004", Titulo: "Depoimento gravado de morador antigo", Tipo: "áudio", Ano: 2019, Origem: "Entrevista domiciliar", Fonte: "Entrevista do projeto", Estado: "bom", Localizacao: "Caixa digital 1"},
		{Codigo: "H-005", Titulo: "Jornal local, edição do cinquentenário", Tipo: "documento", Ano: 2012, Origem: "Redação fictícia", Fonte: "Compra em sebo", Estado: "bom", Localizacao: "Caixa 3 · prateleira B"},
		{Codigo: "H-006", Titulo: "Cartaz da festa junina da escola", Tipo: "documento", Ano: 1987, Origem: "Escola fictícia", Fonte: "", Estado: "regular", Localizacao: "Caixa 3 · prateleira C"},
		{Codigo: "H-007", Titulo: "Moeda comemorativa do centenário da cidade", Tipo: "objeto", Ano: 2000, Origem: "Casa da Moeda (fictício)", Fonte: "Doação anônima registrada", Estado: "bom", Localizacao: "Vitrine 1"},
		{Codigo: "H-008", Titulo: "Livro de receitas da quermesse", Tipo: "livro", Ano: 1974, Origem: "Paróquia fictícia", Fonte: "Doação da comunidade", Estado: "frágil", Localizacao: "Caixa 2 · prateleira B"},
	}}
}

func RodarDemo() string {
	r, _ := Analisar(AcervoDemo())
	s := "ARA 597 — História & Patrimônio (demo local, dados fictícios)\n"
	s += fmt.Sprintf("Acervo: %s · referência %s\n", r.Nome, DataDemo)
	s += fmt.Sprintf("Itens: %d · de %d a %d (%d anos de amplitude) · fontes distintas: %d\n",
		r.TotalItens, r.AnoMaisAntigo, r.AnoMaisRecente, r.AmplitudeAnos, r.FontesDistintas)
	s += "Por tipo:"
	for _, t := range OrdenarContagem(r.PorTipo) {
		s += fmt.Sprintf(" %s %d ·", t, r.PorTipo[t])
	}
	s += "\n"
	s += fmt.Sprintf("Índice de preservação registrado: %.1f%% (bom+regular)\n", r.IndicePreservacao)
	s += "Prioridade de conservação (frágil/crítico):\n"
	for _, it := range r.Prioritarios {
		s += fmt.Sprintf("  %s · %s (%d) · %s · %s\n", it.Codigo, it.Titulo, it.Ano, it.Estado, it.Localizacao)
	}
	if len(r.SemFonte) > 0 {
		s += fmt.Sprintf("Sem fonte registrada (procedência a confirmar): %v\n", r.SemFonte)
	}
	s += "Linha do tempo:\n"
	for _, m := range r.LinhaDoTempo {
		s += fmt.Sprintf("  %d (séc. %s) · %s — %s [%s]\n", m.Ano, m.Seculo, m.Codigo, m.Titulo, m.Tipo)
	}
	s += "Ressalva: " + Ressalva + "\n"
	return s
}
