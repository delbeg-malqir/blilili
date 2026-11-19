# Deadlock Coach

Treinador de **Deadlock** para lane 1v1, 6v6, builds da comunidade, fichas de todos os
heróis e loja completa. Go no back, React no front, tudo embutido num binário — sem conta,
sem telemetria. Pode rodar local ou fechado para os amigos.

![Prévia do Deadlock Coach](docs/preview.webp)

## Interface: modelo Console

O app usa o modelo **Console**: sidebar fixa de navegação + dashboard denso de 3 colunas.
O coach abre com o confronto à esquerda, o playbook no centro e compras/build à direita;
heróis viram índice + ficha lateral; builds e loja viram tabelas filtráveis.

- **Coach**: duel picker no topo, veredito, plano em timeline, ameaças, como matar,
  itens, build, picos, outros confrontos, builds da comunidade e regra de ouro.
- **Heróis**: lista lateral com busca + ficha em dashboard (habilidades, itens populares,
  builds, confrontos e leitura rápida).
- **Papéis**: plano cartesiano (frágil ↔ tanque × soul-hungry ↔ soul-efficient) com
  **cada um dos 44 heróis plotado**, colorido pelos 8 papéis; clique no retrato para abrir
  a ficha ou num papel para destacar o grupo.
- **Builds**: herói à esquerda, builds da comunidade em tabela/cards compactos.
- **Loja**: filtros fixos + tabela paginada de 36 itens por página.
- **Mobile**: sidebar vira bottom nav de 5 abas.

## Arquitetura e dependências

![Arquitetura](docs/architecture.svg)

O app é um **binário Go com snapshot embutido**: em runtime não chama API externa.
As APIs públicas entram só no **sync** (`scripts/sync-game-data.py`) e no botão de
teste do painel. O diagrama completo está em [SVG](docs/architecture.svg),
[PNG](docs/architecture.png) e [draw.io](docs/architecture.drawio); os detalhes
(runtime × sync, arquivos, endpoints e limites) em
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). Para uma explicação sem jargão,
veja [docs/EXPLICACAO.md](docs/EXPLICACAO.md).

O painel **`/admin`** mostra dependências, latência, arquivos, último sync e métricas
por rota (`/api/admin/stats` / `/api/admin/dependencies`).

## Rodar

Precisa de Go 1.22+ (nenhuma dependência externa).

```bash
cd deadlock-coach
go run .
```

Abre em **http://127.0.0.1:8787**.

Com Docker:

```bash
docker compose up --build      # http://127.0.0.1:8787
```

### Desenvolvimento do front (React + Vite)

O app é servido pelo Go, mas a interface é um SPA React. Para mexer no front com HMR:

```bash
# terminal 1 (API + assets)
go run .

# terminal 2 (Vite em http://localhost:5173, proxy /api -> 8787)
cd web && npm ci && npm run dev
```

Para gerar o build que o Go embute:

```bash
make web        # npm ci + vite build em internal/web/static
go run .
```

Deploy (Render free, Fly, Oracle, túnel) e o papo jurídico estão em
[DEPLOY.md](DEPLOY.md).

### Fechado para amigos (Render + chave)

Para 5–20 amigos, use `ACCESS_KEY`. Sem cookie/chave o site responde **404**; com
`https://SEU-APP.onrender.com/?k=CHAVE` ele grava um cookie de 30 dias e segue. O
`/healthz` fica aberto pro Render e tudo sai com `noindex`.

```bash
# no Render, defina:
ACCESS_KEY=$(openssl rand -hex 16)
ADMIN_TOKEN=<outro segredo>
ART_MODE=full
```

Passo a passo em [DEPLOY.md](DEPLOY.md#deploy-secreto-para-amigos-render-free).

### Coach — lane e time

- **1v1**: escolha seu herói e o inimigo. Veredito (−5 a +5), plano de lane, ameaças, como
  matar, itens com tier, build base, picos de poder e a regra de ouro.
- **6v6**: monte até 6 de cada lado. Compara frontline, CC, cura/sustain, dano e escala;
  mostra vantagens, buracos de composição, itens pro time, confrontos-chave e plano macro.
- O resultado do 1v1 já traz a **build mais usada** do seu herói.

![Prévia do modo time](docs/preview-team.webp)

### Papéis

O mapa de papéis é uma leitura editorial do kit/posicionamento (não é tier list oficial):
**Carry, Assassin, Dreadnought, Frontliner, Paladin, Support, Mage e Traveller**.
Cada um dos 44 heróis tem uma posição própria no plano; a ficha mostra o papel + as duas
barras de eixo.

![Mapa de papéis](docs/preview-roles.webp)

### Heróis

Índice lateral com os 44 heróis + ficha em dashboard. Cada ficha tem role, complexidade,
stats oficiais (vida, velocidade, melee), **4 habilidades** com ícone e descrição,
**itens populares por fase** (pick% e winrate), **top builds**, confrontos e leitura rápida.
Dá para mandar o herói direto para o coach ou para os builds.

![Prévia dos heróis](docs/preview-heroes.webp)

![Ficha do herói](docs/preview-hero.webp)

### Builds

Top **3 builds por herói**, ranqueadas por número de partidas (snapshot da API pública do
Deadlock, tipo o BetterBuilds). Cada build mostra winrate, amostra, jogadores, data,
descrição e os grupos de itens do autor (early/mid/late, core, situacionais). Botão
**usar no coach** leva o herói direto para a análise de lane.

![Prévia das builds](docs/preview-builds.webp)

### Loja

Todos os **156 itens** da loja padrão, com busca e filtros por categoria (arma, vitalidade,
espírito) e tier (T1–T4). Cada item abre uma ficha com ícone, custo, descrição oficial e
stats (ex.: Dispel Magic: purga debuffs, +10% spirit resist, +250 de cura).

![Prévia da loja](docs/preview-shop.webp)

### Pelo terminal

```bash
go run . -hero haze -vs abrams        # conselho 1v1 no terminal
go run . -hero "Mo & Krill" -vs bebop # aceita nome, não só slug
go run . -list                        # os 44 heróis com role, dano e alcance
go run . -json -hero haze -vs abrams  # mesma coisa em JSON
go run . -version                     # versão/patch dos dados
```

Flags: `-port 9090`, `-open` (abre o navegador), `-no-color`, `-data ./minha-pasta`.

### Painel de infra

`/admin` mostra saúde, uptime, requisições, memória, versão do app/dados, origem dos
arquivos (volume ou embutido), contagem de builds, última sincronização, **dependências
externas com status/latência**, **métricas por rota** e o fluxo runtime × sync. Fora do
localhost exige `ADMIN_TOKEN`; o botão “testar agora” faz probe das fontes de sync.

![Painel de infra](docs/preview-admin.webp)

### API local

```
GET /api/heroes
GET /api/items
GET /api/meta          # stats, habilidades e itens populares por herói
GET /api/builds        # top builds por herói
GET /api/coach?hero=haze&vs=abrams
GET /api/team?you=haze,bebop,abrams&vs=seven,vindicta,kelvin
GET /api/admin/stats        # protegido por ADMIN_TOKEN fora do localhost
GET /api/admin/dependencies # probe das fontes externas (admin)
GET /healthz                # healthcheck
```

### Deploy e configuração

| Env | Padrão | Para quê |
| --- | --- | --- |
| `ADDR` | `127.0.0.1:8787` | endereço de escuta (`:8080` no container) |
| `DATA_DIR` | vazio | lê os JSONs de um volume (fallback: embutidos) |
| `ART_MODE` | `full` | `placeholder` gera SVGs originais no lugar da arte da Valve |
| `ADMIN_TOKEN` | vazio | libera `/admin` e `/api/admin/stats` fora do localhost |

Para atualizar os dados sem rebuild:

```bash
python3 scripts/sync-game-data.py --data-dir ./data
docker compose run --rm sync
```

O script grava `sync-status.json`, que aparece no painel. No Render free o disco é
efêmero, então a atualização recomendada é o workflow semanal do GitHub Actions
(commita os dados e dispara o deploy). Detalhes em [DEPLOY.md](DEPLOY.md).

### PWA / mobile

Em HTTPS o app registra service worker e vira instalável (“adicionar à tela inicial”),
com shell offline. Em localhost o SW fica desligado pra não atrapalhar o dev.

## Como o conselho é montado

Nada de resposta pronta por par de heróis: cada herói tem **tags de kit** e o motor
combina os dois kits.

| Entrada | O que gera |
| --- | --- |
| `counters` / `weakTo` | +2 / −2 na nota do confronto |
| alcance (corpo a corpo → longo) | vantagem/desvantagem de lane |
| `tank` vs `burst`, `mobility` vs `poke`, `early` vs `scaling` | ajustes na nota e no plano |
| `poke`, `dive`, `heal`, `sustain`, `cc`, `stealth`, `execute`… | ameaças e itens de counter |
| tipo de dano (tiro/espírito/híbrido) | item defensivo certo (ex.: Metal Skin vs burst de tiro) |
| `goodAt` / `badAt` | "seu papel", "como matar" e "cuidado com" |

**Cura x sustain**: `heal` é herói que cura o time (Kelvin, Nurse Harrow) e aí anti-cura
vira prioridade; `sustain` é dreno/lifesteal próprio (Lady Geist, Shiv, Abrams) e aí
anti-cura é situacional. Por isso Mirage e Infernus não aparecem mais como "se cura" —
o primeiro tem marca/dreno, o segundo tem queimadura (e o counter deles é Dispel Magic,
Debuff Reducer etc.).

Os itens de counter são ordenados por **tier** (T1 → T4), então o que dá para comprar
cedo aparece primeiro. Cada item mostra ícone, categoria e tier, com a cor da loja
(arma, vitalidade, espírito). A build base é do herói; os itens essenciais do confronto
entram no core.

## Dados e atualização

Tudo é embutido no binário:

| Arquivo | Conteúdo |
| --- | --- |
| `internal/data/heroes.json` | curadoria: role, tags, build base, notas de confronto |
| `internal/data/items.json` | 156 itens com custo, tier, descrição e stats |
| `internal/data/hero_meta.json` | stats, habilidades e itens populares (pick%/winrate) |
| `internal/data/builds.json` | top 3 builds por herói, com grupos de itens |

Os três últimos são gerados a partir da API pública do Deadlock:

```bash
python3 scripts/sync-game-data.py
go run .          # recompila com o snapshot novo
```

O script também baixa os ícones de habilidade que faltarem. Requer Python 3 + Pillow.

Para testar dados sem recompilar:

```bash
cp internal/data/heroes.json /tmp/meus-dados/heroes.json
go run . -data /tmp/meus-dados
```

### Schema de herói (curadoria)

```json
{
  "slug": "haze",
  "name": "Haze",
  "role": "Carry / Assassina",
  "archetype": "carry",
  "difficulty": "Média",
  "damage": "tiro",
  "range": "médio",
  "tags": ["burst", "stealth", "mobility", "scaling"],
  "goodAt": ["flancar e matar alvo isolado"],
  "badAt": ["tanques", "CC em área"],
  "build": {
    "early": ["High-Velocity Rounds", "Restorative Shot", "Extra Stamina"],
    "core": ["Swift Striker", "Burst Fire", "Titanic Magazine", "Metal Skin"],
    "late": ["Lucky Shot", "Silencer", "Leech"]
  },
  "ability": "Smoke Bomb para entrar e sair; Bullet Dance só depois do CC inimigo.",
  "spike": "Pico no segundo item de tiro (3,2k) + ult.",
  "tip": "Não abra o ult no meio de cinco: espere o CC do time inimigo sair.",
  "counters": ["grey-talon", "seven"],
  "weakTo": ["abrams", "mo-and-krill"]
}
```

Valores aceitos:

- `archetype`: `tank`, `bruiser`, `carry`, `assassin`, `support`, `initiator`, `mage`,
  `sniper`, `disruptor` (define a cor no app).
- `damage`: `tiro`, `espírito`, `híbrido`.
- `range`: `corpo a corpo`, `curto`, `médio`, `longo`.
- `tags`: `burst`, `dive`, `poke`, `sustain`, `heal`, `stealth`, `cc`, `tank`, `summon`,
  `zone`, `execute`, `mobility`, `aoe`, `debuff`, `scaling`, `early`, `duel`, `support`,
  `utility`, `carry`.

### Notas de confronto

```json
"haze|abrams": "Ele ganha toda trade longa: guarde o Smoke Bomb para escapar do charge…"
```

Aparecem no fim do conselho como **Nota do confronto** e não substituem o cálculo por tags.

## Visual

Interface **Déco**: carvão e dourado, Cinzel, molduras pontiagudas, retratos dos 44
heróis, **176 ícones de habilidade** e os **156 ícones de item** — tudo embutido no
binário, offline.

O front é **React 19 + Vite + Framer Motion**: transições de página, sidebar com indicador
animado, painéis densos, anel de veredito animado, hero detail com parallax,
modais com spring e números que contam. A identidade continua a do jogo: **Cinzel**,
dourado/âmbar sobre carvão, retratos dos 44 heróis, **176 ícones de habilidade** e os
**156 ícones de item** — tudo embutido no binário, offline. O bundle fica em
`internal/web/static/app/` (~125 KB gzip).

![Seleção de herói](docs/preview-modal.webp)

Retratos, ícones e artes são © Valve; Cinzel é OFL. Projeto de fã, não afiliado.

## Estrutura

```
deadlock-coach/
├── main.go                     CLI, servidor, config por env e /admin
├── internal/coach/             modelo, motor 1v1, motor de time e testes
├── internal/data/              heroes, items, hero_meta e builds (JSON)
├── internal/web/               servidor HTTP + SPA embutida + dashboard
│   └── static/assets/          heróis, habilidades, itens, fontes e PWA
├── web/                        SPA React (Vite, TS, Framer Motion, temas)
├── scripts/sync-game-data.py   atualiza o snapshot pela API pública
├── Dockerfile / compose        imagem alpine ~32 MB
├── render.yaml / fly.toml      exemplos de deploy
├── .github/workflows/          sync semanal dos dados
├── DEPLOY.md                   hospedagem grátis + jurídico
└── docs/                       prévias
```

## Testes

```bash
go test ./...
```

Validam dataset (slugs, referências, tags, builds, itens), os **44 × 43 confrontos** 1v1,
a análise de time, o catálogo de itens e os endpoints de meta/builds.

## Deploy e jurídico

O código é MIT; retratos, ícones e nomes de itens são © Valve. Para um site público, o
caminho mais tranquilo é rodar com `ART_MODE=placeholder`, sem monetização, com disclaimer
e contato de takedown — o passo a passo e as ressalvas estão em [DEPLOY.md](DEPLOY.md).

## Limites

- O snapshot de builds/itens é do patch de **novembro/2026**; rode o script para atualizar.
- A revisão das dicas (o que bate com o jogo, o que mudou e as fontes) está em
  [REVIEW.md](REVIEW.md).
- Builds e descrições são conteúdo da comunidade; nomes ofensivos são filtrados no sync.
- Winrate das builds é a amostra agregada da API, não uma garantia — e build popular não é
  build ótima para o seu time.
- Sem API oficial da Valve: os dados vêm da comunidade
  ([deadlock-api.com](https://deadlock-api.com), [Deadlock Wiki](https://deadlock.wiki/Heroes)
  e [SteamDB](https://steamdb.com/en/deadlock/items)).
- O app **não lê memória do jogo**, não é overlay e não automatiza nada.
- Nenhuma requisição sai da sua máquina em runtime.

## Ideias para depois

- Filtro de builds por rank/região.
- Importar build por ID do jogo.
- Overlay/companion que detecta a partida.
- Sugestão automática de duplas por lane.

---

Feito para uso pessoal. Deadlock é marca da Valve; este projeto não é afiliado.
