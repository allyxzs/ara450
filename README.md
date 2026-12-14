<div align="center">
  <img src="assets/logo.svg" width="820" alt="ARA 450 — Cúpula">
  <p><strong>🔭 Cada sinal, uma estrela.</strong></p>
  <p>Observatório local da saúde do repositório em Go (só biblioteca padrão):
  agrega os sinais que já estão no seu disco — README, testes, CI, licença,
  changelog e atividade Git local — numa <strong>nota ponderada de 0 a 100,
  explicável item a item</strong>. Sem rede: o GitHub nunca é consultado.</p>
  <p>
    <img alt="Go 1.22" src="https://img.shields.io/badge/Go-1.22-00ADD8">
    <img alt="Testes" src="https://img.shields.io/badge/testes-18%2F18-brightgreen">
    <img alt="Porta" src="https://img.shields.io/badge/web-127.0.0.1%3A4500-31427e">
    <img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-blue">
  </p>
  <img src="assets/demo.gif" width="820" alt="Demo do ARA 450 Cúpula: a fenda da cúpula de cobre se abre, o telescópio de latão gira até a constelação dos seis sinais, as estrelas Vega, Altair, Deneb, Polaris, Antares e Sirius acendem uma a uma e o caderno de observação anota a nota 89,5">
</div>

## O que é

O **Cúpula** é o ARA 450 da família 4xx (ferramentas de dev locais e privadas).
Ele responde, com uma carta celeste: **este repositório está saudável — e,
se não está, qual sinal cuidar primeiro?** Diferente de dashboards que
consultam a API do GitHub, aqui tudo é lido do disco: arquivos da pasta e o
histórico Git local. Código privado continua privado.

A interface é um **observatório astronômico noturno**: cúpula de cobre com
fenda aberta e rebites de latão, **telescópio refrator** sobre montagem
equatorial que gira (*slew*) conforme a nota, **carta celeste** onde cada
sinal é uma estrela nomeada — Vega (README), Altair (Testes), Deneb (CI),
Polaris (Licença), Antares (Changelog) e Sirius (Git local) — ligadas em
constelação, com brilho e tamanho proporcionais à nota do sinal. Ao lado, o
**caderno de observação pautado** (margem vermelha, lombada de couro, carimbo
do conceito) anota cada verificação com sua evidência: nenhum ponto da nota
existe sem um porquê escrito.

## A nota, explicada

Seis sinais, pesos fixos somando 100. Dentro de cada sinal, verificações
nomeadas somam 100 pontos; a contribuição é `nota × peso ÷ 100`.

| Sinal | Estrela | Peso | O que é observado (tudo local) |
| --- | --- | ---: | --- |
| README | Vega | 20 | presença (40), título `#`/`<h1>` (15), ≥ 500 bytes (15), seção de uso/instalação (15), imagem/logo/badge (15) |
| Testes | Altair | 20 | há arquivos de teste (50), ≥ 3 arquivos (25), ≥ 5 arquivos (25) |
| Integração contínua | Deneb | 15 | workflow presente (60), gatilho push/pull request (20), passo de teste/build (20) |
| Licença | Polaris | 15 | arquivo presente (60), tipo reconhecido MIT/Apache/GPL/BSD… (25), copyright com ano (15) |
| Changelog | Antares | 10 | presença (60), versão ou data (25), ≥ 3 entradas `##` (15) |
| Atividade Git local | Sirius | 20 | é repositório (25), ≥ 10 commits (25), último commit ≤ 90 dias (30), árvore limpa (20) |

Faixas do conceito: **Excelente** ≥ 90 · **Saudável** ≥ 75 · **Atenção** ≥ 50 ·
**Frágil** ≥ 25 · **Crítico** < 25. O veredito sempre nomeia a estrela mais
apagada (o sinal de menor nota) como primeiro cuidado.

## Valores reais da demo

A demo é um **repositório-exemplo embutido e determinístico**
(`observatorio-exemplo`): fatos fixos que passam pela mesma função de
pontuação do scan real. Os mesmos números em qualquer máquina, em qualquer
data — são as âncoras conferidas pelos testes e pelo gráfico:

| Medida | Valor |
| --- | --- |
| README (Vega) | **100/100** → +20 |
| Testes (Altair) | **75/100** (4 arquivos) → +15 |
| CI (Deneb) | **100/100** → +15 |
| Licença (Polaris) | **100/100** (MIT) → +15 |
| Changelog (Antares) | **85/100** (2 entradas) → +8,5 |
| Git local (Sirius) | **80/100** (42 commits, último há 12 dias, árvore com alterações) → +16 |
| **Nota final** | **89,5/100 — Saudável** |
| Veredito | “Boa noite de observação — cuide primeiro de Testes (75/100), a estrela mais apagada.” |

![Print do observatório da demo](assets/print.png)

![Gráfico gerado da demo](assets/grafico.svg)

## Como rodar

Requer **Go 1.22+**. Nada para instalar além disso (zero dependências: só a
biblioteca padrão). O Git local é opcional — sem ele, o sinal Sirius fica
zerado com a evidência correspondente.

```sh
./bin/ara450 demo                  # observa o repositório-exemplo embutido
./bin/ara450 demo --json           # idem, relatório em JSON
./bin/ara450 scan ~/meu-projeto    # observa os sinais locais da pasta
./bin/ara450 scan . --json         # JSON do projeto atual, para arquivar/comparar
./bin/ara450 serve                 # observatório web em http://127.0.0.1:4500
./bin/ara450 grafico               # regenera assets/grafico.svg
./bin/ara450 help                  # ajuda
```

Na primeira chamada o lançador `bin/ara450` compila o binário (cache em
`bin/.ara450-bin`, fora do Git) e executa a partir do seu diretório atual,
então caminhos relativos de `scan` funcionam como esperado.

Atalhos pelo `Makefile` (com TABs, como manda o figurino):
`make test`, `make demo`, `make serve`, `make grafico`, `make assets`, `make check`.

## O que o scan lê (e o que não lê)

Somente leitura, somente a pasta indicada:

- **Raiz**: `README*`, `LICENSE*`/`COPYING`, `CHANGELOG*`/`HISTORY.md`/`CHANGES.md`
  (primeiro que existir, leitura limitada a 512 KiB por arquivo).
- **CI**: `.github/workflows/*.yml|yaml` — ou, na falta, `.gitlab-ci.yml`,
  `.travis.yml`, `Jenkinsfile`, `.circleci/config.yml`. O conteúdo é lido
  como texto para detectar gatilho e passo de teste/build; nada é executado.
- **Testes**: contagem de arquivos por convenção de nome (`*_test.go`,
  `test_*.py`, `*.test.ts`, `*_spec.rb`, `*Test.java` etc.), varredura com
  profundidade ≤ 6 e teto de 8.000 arquivos, fora de `.git/`, `node_modules/`,
  `vendor/`, `dist/`, `build/`, `target/` e pastas ocultas.
- **Git local**: apenas comandos de leitura do próprio repositório
  (`rev-list --count HEAD`, `log -1`, `status --porcelain`), com timeout de
  5 s e prompt desativado. **Nunca** `fetch`, `pull` ou qualquer rede.

## API JSON

Servidor apenas em `127.0.0.1:4500` (loopback; nada é exposto à rede local).

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | observatório web (cúpula, carta celeste e caderno) |
| `/api/demo` | GET | relatório da demo embutida |
| `/api/scan?path=<pasta>` | GET | relatório da pasta local |
| `/api/scan` com `{"path": "<pasta>"}` | POST | idem |

Erros sempre em JSON `{"erro": "..."}`: **400** para pasta ausente,
inexistente ou JSON inválido; **404** para rota desconhecida; **405** para
método não permitido (com cabeçalho `Allow`).

## Privacidade

- **100% local e privado**: nenhum byte sai da máquina; não há telemetria,
  conta, token nem consulta ao GitHub ou a qualquer serviço.
- O scan é **somente leitura**: não escreve, não commita, não altera a
  árvore de trabalho do projeto observado.
- A web escuta **só em `127.0.0.1`** e usa fontes do sistema, sem CDN —
  funciona offline, com a cúpula fechada para a internet.
- O relatório cita caminhos e nomes de arquivos da pasta observada; trate o
  JSON exportado com o mesmo cuidado que o próprio código.

## Limitações (documentadas, sem chute)

- A nota mede **sinais de higiene do repositório**, não qualidade do código:
  um README longo e vazio pontua igual a um bom. É um termômetro, não um juiz.
- Testes são contados por **nome de arquivo**; a suíte não é executada e
  cobertura real não é medida.
- CI é detectada pela **presença e pelo texto** do workflow; o Cúpula não
  sabe se a última execução passou (isso exigiria rede — e ele não usa).
- A atividade Git considera só o **histórico local presente** (`HEAD`);
  clones rasos ou sem `fetch` recente podem subestimar commits e recência.
- Licenças fora da lista reconhecida (MIT, Apache-2.0, GPL, LGPL, MPL-2.0,
  BSD, ISC, Unlicense) pontuam a presença, mas não o tipo.

## Estrutura

```
ara450/
├── bin/ara450            # lançador (compila na 1ª chamada)
├── main.go               # CLI demo/scan/serve/grafico/help
├── cupula.go             # núcleo: fatos → nota ponderada explicável
├── scan.go               # leitura dos sinais no disco + Git local
├── demo.go               # repositório-exemplo determinístico (âncoras)
├── web.go                # servidor 127.0.0.1:4500 + API JSON
├── pagina.go             # observatório: cúpula, telescópio, carta, caderno
├── grafico.go            # carta celeste SVG gerada da demo
├── cupula_test.go        # 18 testes (âncoras, scan, Git, API, gráfico)
├── tools/make_assets.py  # gera demo.gif e print.png (820×460, PIL)
└── assets/               # logo.svg · demo.gif · print.png · grafico.svg
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
