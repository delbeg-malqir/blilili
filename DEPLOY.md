# Deploy — do notebook pra web

O app é um binário Go com tudo embutido (dados + assets) e um volume opcional pra dados.
Isso o torna fácil de hospedar: um container, uma porta, um healthcheck.

## TL;DR (recomendação)

| Objetivo | Onde | Custo | Persistência |
| --- | --- | --- | --- |
| Ver funcionando pra você/amigos | **Render free** (Docker) | R$ 0 | dados no build (atualiza via deploy) |
| Site público “de verdade” | **Fly.io** com volume | ~US$ 2–5/mês | volume persistente |
| 100% grátis e persistente | **Oracle Cloud Always Free** (VM) | R$ 0 | disco da VM |
| Teste rápido sem servidor | **Cloudflare Tunnel** do seu PC | R$ 0 | seu PC ligado |

Para **publicar sem dor de cabeça jurídica**, use `ART_MODE=placeholder` (o servidor gera
placeholders originais em vez de servir a arte da Valve) e leia a seção [Jurídico](#jurídico).

## Variáveis de ambiente

| Variável | Padrão | O que faz |
| --- | --- | --- |
| `ADDR` | `127.0.0.1:8787` local / `:8080` no container | endereço de escuta |
| `HOST` / `PORT` | `127.0.0.1` / `8787` | alternativa a `ADDR` |
| `DATA_DIR` | vazio | pasta com `heroes.json`, `items.json`, `hero_meta.json`, `builds.json` (fallback: embutidos) |
| `ART_MODE` | `full` | `placeholder` troca retratos/itens/habilidades por SVGs originais |
| `ADMIN_TOKEN` | vazio | libera `/admin` e `/api/admin/stats` fora do localhost |
| `ACCESS_KEY` | vazio | protege o site inteiro; compartilhe `https://.../?k=CHAVE` |
| `RENDER_DEPLOY_HOOK` | — | usado só no GitHub Actions (secret) |

Healthcheck: `GET /healthz`. Painel: `/admin`.

## Local com Docker

```bash
docker compose up --build
# app em http://127.0.0.1:8787
# admin em http://127.0.0.1:8787/admin (token: dev-token)
```

Atualizar dados no volume:

```bash
docker compose run --rm sync
# grava em ./data e em ./data/sync-status.json
```

O container lê `/data` se existir; se não, usa o snapshot embutido. Depois de sincronizar,
reinicie o container (`docker compose restart app`) para recarregar.

## Deploy secreto para amigos (Render free)

Para 5–20 amigos, o combo é **Render free + `ACCESS_KEY`**:

1. Suba o repo (pode ser privado) no GitHub.
2. No Render: **New → Blueprint** (usa `render.yaml`) ou **New → Web Service** com runtime Docker.
3. Defina `ACCESS_KEY` com uma string longa e aleatória:
   ```bash
   openssl rand -hex 16
   ```
4. Deixe `ADMIN_TOKEN` ser gerado e guarde-o.
5. Escolha um nome de serviço aleatório (ex.: `dc-7f3k9a`). A URL fica
   `https://dc-7f3k9a.onrender.com`.
6. Depois do deploy, teste:
   ```bash
   curl -I https://SEU-APP.onrender.com/            # 404 sem a chave
   curl -I "https://SEU-APP.onrender.com/?k=CHAVE"  # 302 + cookie
   curl    https://SEU-APP.onrender.com/healthz     # 200 (healthcheck)
   ```
7. Compartilhe com os amigos:
   ```text
   https://SEU-APP.onrender.com/?k=CHAVE
   ```
   Na primeira visita o site grava um cookie de 30 dias e redireciona pra URL limpa.
   Depois disso o link normal funciona naquele navegador.

Como funciona:

- Sem cookie/chave, o servidor responde **404** (não revela que o app existe).
- `/healthz` fica aberto pro Render; todo o resto exige a chave.
- `X-Robots-Tag: noindex, nofollow` em tudo; não aparece no Google.
- Trocar a `ACCESS_KEY` invalida os cookies antigos; os amigos precisam do link novo.
- Não é sistema de contas: é uma senha compartilhada. Para 5–20 pessoas é o suficiente;
  não use para dados sensíveis.

**Free plan:** dorme após ~15 min sem acesso; o primeiro request demora ~20–40s. Para
5 amigos isso é ok; para 20 simultâneos pode apertar. Se virar uso frequente, suba pro
plano pago mais barato ou use Fly/Oracle.

**Arte:** `ART_MODE=full` serve os retratos/itens da Valve. Para um deploy realmente
privado e unlisted, tudo bem; se for abrir pro público, troque para `placeholder`.
Veja [Jurídico](#jurídico).

## Opção 1 — Render free (mais simples)

1. Suba o repositório no GitHub.
2. Em [render.com](https://render.com), **New → Web Service**, conecte o repo.
3. Runtime **Docker**; o `render.yaml` já descreve o serviço.
4. Variáveis:
   - `ACCESS_KEY` = chave compartilhada (obrigatória para deploy fechado);
   - `ADMIN_TOKEN` = um token longo (o Render pode gerar);
   - `ART_MODE` = `full` para amigos, `placeholder` se o site for público.
5. Deploy. A URL fica `https://seu-app.onrender.com` (link com `?k=...`).

**Limites do free:** o serviço dorme depois de ~15 min sem acesso (primeiro request
demora alguns segundos) e o disco é efêmero. Como os dados vão embutidos no build, isso
não quebra nada — só significa que atualização de dados = novo deploy.

### Atualizar os dados de graça

O workflow [`sync-data.yml`](.github/workflows/sync-data.yml) roda toda segunda:

1. executa `scripts/sync-game-data.py`;
2. commita `internal/data` (e ícones novos de habilidade);
3. o push no `main` dispara o auto-deploy do Render.

Dá pra rodar na mão em **Actions → sync-data → Run workflow**. Se você não usar o
auto-deploy do Render, crie um **Deploy Hook** no Render e salve como secret
`RENDER_DEPLOY_HOOK`; o workflow chama o hook no final.

## Opção 2 — Fly.io com volume (persistente)

```bash
fly launch --no-deploy          # aceite o fly.toml do repo
fly volumes create coach_data --size 1
fly secrets set ADMIN_TOKEN=algum-token-longo ART_MODE=placeholder
fly deploy
```

O `fly.toml` já monta o volume em `/data` e configura o healthcheck. Depois:

```bash
fly ssh console -C "python3 scripts/sync-game-data.py --data-dir /data"
```

A imagem final é alpine (sem Python). Para sincronizar de dentro do container, rode o
script via `docker run`/CI gravando no volume, ou use uma máquina separada com o repo.
O caminho mais simples é o GitHub Actions: rode o script no CI e faça deploy.

## Opção 3 — Oracle Cloud Always Free (grátis e persistente)

1. Crie uma VM Ampere (Always Free) com Ubuntu 24.04.
2. Instale Docker + Compose.
3. Clone o repo, crie `.env`:
   ```env
   ADMIN_TOKEN=troque-isto
   ART_MODE=placeholder
   ```
4. `docker compose up -d --build`.
5. Coloque o **Caddy** na frente pra HTTPS automático:
   ```
   seu-dominio.com {
     reverse_proxy 127.0.0.1:8787
   }
   ```
6. Libere 80/443 no Security List da Oracle.

Atualização: `git pull && docker compose run --rm sync && docker compose up -d --build`
(ou um cron semanal chamando o script).

## Opção 4 — Cloudflare Tunnel (sem servidor)

Se você só quer acessar de fora sem abrir porta:

```bash
cloudflared tunnel --url http://127.0.0.1:8787
```

Ganha uma URL `trycloudflare.com` temporária, grátis. Para domínio fixo, crie um túnel
nomeado no Cloudflare Zero Trust. O PC precisa estar ligado.

## Painel de infra (`/admin`)

Mostra saúde, versão do app/dados, uptime, requisições, memória, goroutines, contagem de
dados, origem dos arquivos (volume/embutido), última sincronização e atalhos de API.

- Local: funciona sem token (só localhost).
- Público: defina `ADMIN_TOKEN`; o painel pede o token e manda `X-Admin-Token`.
- Sem token em produção, `/api/admin/stats` responde 401 para qualquer IP não-loopback.

## PWA / mobile

O layout já é responsivo. Em produção (HTTPS) o app registra um service worker e vira
instalável: “Adicionar à tela inicial”. O shell fica em cache offline; as APIs continuam
network-first. Em `localhost` o SW não registra pra não atrapalhar o desenvolvimento.

## Atualização de dados (resumo)

```bash
python3 scripts/sync-game-data.py                  # grava em internal/data
python3 scripts/sync-game-data.py --data-dir /data # grava no volume
python3 scripts/sync-game-data.py --force-icons    # rebaixa ícones
```

Saída: `heroes.json` (copiado se faltar), `items.json` enriquecido, `hero_meta.json`,
`builds.json` e `sync-status.json` (lido pelo dashboard).

## Jurídico

> Isto não é aconselhamento jurídico. Em dúvida, consulte um advogado.

O ponto sensível é **propriedade intelectual**. O código é MIT; os retratos, ícones e
nomes de itens de Deadlock são da **Valve** e não estão cobertos pela MIT.

Para um deploy público com menos atrito:

1. **Use `ART_MODE=placeholder`.** O servidor deixa de servir a arte original e gera
   placeholders com as iniciais — o app continua funcional e você não redistribui assets.
2. **Não monetize.** Sem anúncios, assinatura, paywall ou venda de dados.
3. **Deixe claro que é um projeto de fã não oficial**, sem afiliação/endosso da Valve.
4. **Evite o logo/wordmark da Valve** e, se possível, um nome/domínio neutro para o site
   público (“Coach” em vez de “Deadlock Coach”). Uso nominativo do nome do jogo para
   descrever o serviço é comum, mas não é garantia.
5. **Não redistribua o jogo** (arquivos, executáveis, dados extraídos além do necessário).
6. **Respeite a API comunitária** ([deadlock-api.com](https://deadlock-api.com)): sem
   abuso de requisições, sem revender dados, mantendo o snapshot local.
7. **Privacidade:** o app não tem login, cookies de tracking nem analytics. Se você
   adicionar, publique um aviso simples e colete o mínimo (LGPD/GDPR).
8. **Canal de contato/takedown** no rodapé: se a Valve pedir remoção, remova.
9. **Dados pessoais:** o app não mostra perfis de jogadores; se um dia mostrar, cuidado
   com dados da API e com a LGPD.

Resumo prático: **código MIT + dados factuais + placeholders + sem monetização +
disclaimer + contato** é o combo mais tranquilo. Se quiser manter a arte original,
considere deixar o deploy privado/não listado (Render com URL secreta, Fly com auth,
ou túnel) em vez de um site público indexado.

## Checklist de publicação

- [ ] `ADMIN_TOKEN` forte configurado
- [ ] `ART_MODE=placeholder` se o site for público
- [ ] HTTPS (Render/Fly/Caddy)
- [ ] `/healthz` respondendo
- [ ] Workflow de sync agendado
- [ ] Rodapé com disclaimer + contato
- [ ] Backup do volume de dados (Fly/Oracle)
