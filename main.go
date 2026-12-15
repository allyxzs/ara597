// ARA 597 — História & Patrimônio: pesquisa histórica, acervos e
// preservação cultural, 100% local.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func uso() {
	fmt.Print(`ARA 597 — História & Patrimônio (local e privado)
Uso:
  ara597 demo                     demonstração determinística offline
  ara597 analisar arquivo.json    resume um acervo JSON (exemplo/acervo.json)
  ara597 linha-do-tempo arquivo.json
                                  marcos ordenados por ano, com século
  ara597 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara597 serve                    interface web em http://127.0.0.1:5970
  ara597 --version | --help
Ressalva: não autentica peças nem substitui arquivista/historiador.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara597", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "analisar", "linha-do-tempo":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara597 %s arquivo.json", args[0]))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		a, err := LerAcervo(dados)
		if err != nil {
			falhar(err)
		}
		r, err := Analisar(a)
		if err != nil {
			falhar(err)
		}
		if args[0] == "linha-do-tempo" {
			for _, m := range r.LinhaDoTempo {
				fmt.Printf("%d (séc. %s) · %s — %s [%s]\n", m.Ano, m.Seculo, m.Codigo, m.Titulo, m.Tipo)
			}
		} else {
			saida, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(saida))
		}
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 597 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
