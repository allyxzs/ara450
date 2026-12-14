# Changelog — ARA 450 Cúpula

## 1.0.0 — 2026-12-14

- Nascimento do ARA 450, o observatório da família 4xx: saúde do
  repositório em Go (só biblioteca padrão), slogan “cada sinal, uma estrela”.
- Nota ponderada e explicável de 0 a 100 a partir de sinais locais:
  README 20 · Testes 20 · CI 15 · Licença 15 · Changelog 10 ·
  Atividade Git local 20 — cada ponto rastreável até uma verificação
  nomeada, com a evidência lida do disco.
- Scan somente leitura da pasta indicada (README, licença, changelog,
  workflows de CI, contagem de arquivos de teste) e do histórico Git
  local (`rev-list`, `log -1`, `status`), com timeout e sem rede:
  o GitHub nunca é consultado.
- Demo embutida determinística (`observatorio-exemplo`): nota
  **89,5/100 — Saudável** (README 100 · Testes 75 · CI 100 ·
  Licença 100 · Changelog 85 · Git 80), conferida por testes e gráfico.
- CLI `demo`/`scan <pasta>`/`serve`/`grafico`/`help` com `--json`;
  API JSON com 200/400/404/405 em `127.0.0.1:4500`.
- Interface de observatório astronômico: cúpula de cobre aberta com
  fenda e rebites, telescópio de latão que gira conforme a nota,
  carta celeste com os seis sinais como estrelas de constelação
  (Vega, Altair, Deneb, Polaris, Antares, Sirius) e caderno de
  observação pautado com carimbo do conceito. Fontes do sistema, sem CDN.
- 18 testes (âncoras da demo, pesos, scan em pasta real, Git local,
  API, gráfico byte a byte), CI em ubuntu-24.04 com setup-go,
  assets 820×460 e gráfico gerado pelo código.
