# Arquitetura e dependências

## Resumo

O Deadlock Coach é **um binário Go** com o front React e o snapshot de dados embutidos.
Em runtime ele **não chama nenhuma API externa**: toda requisição lê JSON/assets do próprio
binário (ou de um volume opcional `DATA_DIR`). As APIs públicas só são usadas pelo
**script de sync** e pelo botão “testar agora” do painel `/admin`.

- **Runtime:** 0 dependências de rede.
- **Sync:** 5 chamadas à API pública + 2 fontes de assets.
- **Deploy:** 1 container Docker (Node builda o SPA; Go embute o resultado).

## Diagrama

- [SVG](architecture.svg) — leitura rápida
- [PNG](architecture.png) — imagem pronta
- [draw.io](architecture.drawio) — importável em app.diagrams.net / draw.io desktop

![Arquitetura](architecture.svg)

## Caminho de uma requisição (runtime)

1. O browser carrega o SPA React servido por `/static/app/*`.
2. O SPA chama as APIs internas: `/api/coach`, `/api/team`, `/api/heroes`,
   `/api/builds`, `/api/meta`, `/api/items`, `/api/matchups`.
3. O handler Go lê os JSON embutidos (ou `DATA_DIR`) e o `coach.Engine` monta a
   resposta com regras de tags, counters e notas.
4. O gate `ACCESS_KEY` (opcional) e o `ADMIN_TOKEN` protegem o acesso; `/healthz`
   fica aberto para o healthcheck do Render.
5. Nada nesse caminho faz DNS, HTTP externo ou consulta a banco.

## Caminho de atualização (sync)

1. GitHub Actions (cron semanal ou manual) roda `scripts/sync-game-data.py`.
2. O script baixa assets/fichas/builds/analytics da API pública e das CDNs.
3. Ele grava `internal/data/*.json` e os ícones em `internal/web/static/assets/`.
4. O commit no `main` dispara o auto-deploy do Render.
5. O Docker rebuilda o SPA + binário Go com o novo snapshot. O volume `/data` é
   opcional; se existir, vence o snapshot embutido.

## Dependências externas

| Fonte | Endpoint | Usado por | Quando |
| --- | --- | --- | --- |
| Deadlock API | `/v1/assets/items` | catálogo de 156 itens | sync |
| Deadlock API | `/v1/assets/heroes` | elenco e fichas | sync |
| Deadlock API | `/v1/analytics/hero-build-stats/{hero_id}` | top 3 builds por herói | sync |
| Deadlock API | `/v1/builds/{hero_id}/{build_id}` | detalhe das builds | sync |
| Deadlock API | `/v1/analytics/hero-counter-stats` | 1.892 pares de winrate | sync |
| Deadlock Wiki CDN | `cdn.deadlock.wiki` | retratos e renders | setup/sync |
| SteamDB | `steamdb.com/assets/deadlock` | ícones de itens | setup/sync |

As duas últimas são fontes de assets; o script atual usa a API para itens/heróis e os
ícones ficam versionados no repo. O painel `/admin` mostra a lista e permite testar as
que têm URL fixa, com status e latência; entradas com `{hero}`/`{build}` aparecem como
**template** (só existem durante o sync).

## Snapshot

| Arquivo | Conteúdo |
| --- | --- |
| `heroes.json` | 44 heróis, tags, counters, weakTo, build base |
| `items.json` | 156 itens, categoria, tier, custo, stats, descrição |
| `hero_meta.json` | stats, habilidades e itens populares por herói |
| `builds.json` | 132 builds da comunidade (3 por herói) |
| `matchups.json` | 1.892 pares empíricos de winrate |

Se `DATA_DIR` existir e tiver um arquivo, ele vence o embutido; o painel mostra
`fonte=volume` vs `fonte=embutido` e o `sync-status.json` quando presente.

## Observabilidade

`/admin` (protegido por `ADMIN_TOKEN`; localhost por padrão) mostra:

- saúde, versão, uptime, memória/goroutines, arte;
- dependências externas e botão de teste (status/latência);
- arquivos de dados, origem, tamanho e último sync;
- **endpoints internos** com requisições, erros e latência média desde o start;
- fluxo runtime × sync e links para o diagrama.

As métricas são em memória, por processo. Um restart zera os contadores. O
`/api/admin/stats` devolve `endpoints`, `dependencies` e `runtime_deps`; o
`/api/admin/dependencies` faz o probe sob demanda (timeout de 5s).

## Limites conhecidos

- O probe do admin depende da rede de onde o servidor roda; no Render free pode
  falhar por DNS/bloqueio mesmo com o app saudável.
- Métricas não sobrevivem a restart e não substituem um APM.
- O sync é batch; não há atualização em tempo real.
- `ART_MODE=full` redistribui arte da Valve; use `placeholder` para site público.
