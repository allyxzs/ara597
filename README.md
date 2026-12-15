# ARA 597 — História & Patrimônio

![Demonstração do ARA 597](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 597">

**Seu arquivo histórico de caixas etiquetadas: acervo, fontes, estado de preservação e linha do tempo — guardados só na sua máquina.**

> ⚠️ **Ressalva importante:** o ARA 597 é uma ferramenta de **organização de acervo pessoal/comunitário**. Ele **não substitui arquivista, museólogo ou historiador**, não autentica peças nem atesta procedência. O estado de preservação é o que você registrou, não laudo técnico — item frágil ou crítico merece olhar de profissional de conservação.

Família ARA 5xx (Agentes de Domínio). Local e privado: roda em `127.0.0.1:5970`, só com a biblioteca padrão do Go, sem dependências, sem CDN e sem mandar dado algum para fora da máquina. Não há integração com arquivo público, museu ou IA — os dados são os que você coloca no arquivo JSON.

## O que faz

- **Itens de acervo** — código único, título, tipo (documento, foto, objeto, áudio, mapa, livro…), ano de origem (negativo para a.C.), origem, fonte/procedência, estado de preservação registrado e localização física (caixa/prateleira).
- **Preservação** — índice de preservação (percentual em estado bom+regular), contagens por tipo e por estado, e a lista de **prioritários** (frágil/crítico) para conservar ou digitalizar primeiro.
- **Fontes** — conta fontes distintas e aponta itens **sem fonte registrada**, cuja procedência ainda precisa ser confirmada.
- **Linha do tempo** — marcos ordenados por ano, com o século em algarismos romanos (1889 → XIX; −44 → I a.C.) e a amplitude total do acervo.
- **Interface web** em forma de arquivo histórico: estante de madeira com caixas de papelão etiquetadas e carimbo de estado, busca na estante, ficha do item sob a lupa e linha do tempo riscada a lápis.
- **Gráfico SVG** gerado pelo próprio código (comando `grafico`), determinístico byte a byte.

## Exemplo conferido (demo)

`./bin/ara597 demo` usa um acervo fictício fixo (referência 2026-12-15) e imprime, entre outras linhas:

```text
Itens: 8 · de 1958 a 2019 (61 anos de amplitude) · fontes distintas: 7
Índice de preservação registrado: 62.5% (bom+regular)
Prioridade de conservação (frágil/crítico):
  H-003 · Mapa manuscrito das primeiras ruas (1958) · crítico · Caixa 2 · prateleira B
  H-001 · Ata de fundação da associação de moradores (1962) · frágil · Caixa 1 · prateleira A
Sem fonte registrada (procedência a confirmar): [H-006]
  1958 (séc. XX) · H-003 — Mapa manuscrito das primeiras ruas [mapa]
  2019 (séc. XXI) · H-004 — Depoimento gravado de morador antigo [áudio]
```

![Arquivo histórico do ARA 597](assets/print.png)

![Gráfico gerado pelo próprio ARA 597](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara597 demo                              # demonstração determinística offline
./bin/ara597 analisar exemplo/acervo.json      # resume seu acervo JSON
./bin/ara597 linha-do-tempo exemplo/acervo.json
./bin/ara597 grafico assets/grafico.svg        # regenera o gráfico
./bin/ara597 serve                             # http://127.0.0.1:5970
./bin/ara597 --version
```

O formato do arquivo está em [`exemplo/acervo.json`](exemplo/acervo.json): `nome` e `itens[]` (`codigo`, `titulo`, `tipo`, `ano`, `origem`, `fonte`, `estado` em `bom|regular|frágil|crítico`, `localizacao`, `descricao` opcional). Código duplicado, ano zero ou estado fora da lista são rejeitados com erro claro.

## Interface web e API JSON

`./bin/ara597 serve` sobe só em localhost (`127.0.0.1:5970`):

| Rota | O que devolve |
|---|---|
| `GET /` | arquivo histórico (estante de caixas etiquetadas + lupa) |
| `GET /api/health` | `{"ok":true,"agente":"ara597","porta":5970}` |
| `GET /api/demo` | resumo + itens do acervo fictício da demo |
| `POST /api/analisar` | `{"acervo": {...}}` → resumo completo (400 se inválido) |

## Testes

```bash
make check   # go vet + go test + gráfico byte a byte + demo + exemplo
```

Testes cobrem o núcleo (índice, prioritários, sem-fonte, linha do tempo, séculos), validação, gráfico determinístico e o servidor (health/demo/POST/página).

## Privacidade

Tudo roda local: sem rede externa, sem telemetria, sem conta. Seu acervo fica no seu arquivo JSON e na sua máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
