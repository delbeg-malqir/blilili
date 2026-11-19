# O serviço em linguagem simples

## Em uma frase

É um site que funciona como um **treinador de Deadlock**: você escolhe seu herói e o
inimigo, e ele monta um plano de lane, itens, build e avisos. Por baixo, é **um único
programa Go** com uma “foto” dos dados do jogo embutida — sem banco, sem login e sem
consultar API externa enquanto você usa.

## A analogia do fichário

Imagine um fichário impresso com tudo sobre os heróis, itens, builds e confrontos.

- O **Go** é o atendente que lê o fichário e responde suas perguntas.
- O **React** é o balcão bonito onde você faz a pergunta e vê a resposta.
- O **snapshot** é o fichário em si (arquivos JSON + imagens).
- O **sync** é a pessoa que, de tempos em tempos, vai buscar dados novos no site oficial,
  imprime páginas atualizadas e coloca no fichário.
- O **Docker/Render** é o prédio onde o atendente e o fichário ficam.

O detalhe importante: **o atendente nunca sai do prédio para buscar dados**. Ele só usa o
fichário que já está ali. Quem sai é o sync, e só de vez em quando.

```
Você → navegador (React) → Go → fichário embutido → resposta
                                      ↑
GitHub Actions → sync → APIs oficiais ─┘  (de tempos em tempos)
```

## As peças

| Peça | O que é | O que faz |
| --- | --- | --- |
| **React SPA** | o site que roda no seu navegador | telas de coach, heróis, builds e loja |
| **Go** | um único programa/servidor | serve o site, responde as APIs e aplica as regras |
| **Coach engine** | código Go com regras | compara tags, counters e notas e monta o conselho |
| **Snapshot** | arquivos JSON + imagens | 44 heróis, 156 itens, 132 builds, 1.892 confrontos |
| **Sync** | script Python + GitHub Actions | baixa dados novos e commita no repositório |
| **Docker** | “caixa” com o programa | empacota tudo para rodar igual em qualquer lugar |
| **Render** | hospedagem | mantém o site no ar com uma URL |
| **`/admin`** | painel interno | mostra saúde, dependências e último sync |

## O caminho de um clique

Exemplo: você abre o site e escolhe **Haze vs Abrams**.

1. O navegador baixa o site (React) do próprio servidor Go.
2. O React pergunta ao Go: “me dá o conselho de Haze contra Abrams”.
3. O Go lê o snapshot que já está dentro dele.
4. O Coach engine aplica as regras e monta o JSON da resposta.
5. O React desenha o veredito, o plano, as ameaças, os itens e a build.

Nesse caminho **não existe** chamada para `deadlock-api.com`, banco de dados ou serviço de
terceiros. Por isso o site é rápido e continua funcionando mesmo se a API do jogo cair.

## O mapa de papéis

Além do coach, o site tem uma página **Papéis** que responde “o que esse herói quer fazer?”.
Ela usa dois eixos:

- **soul-hungry ↔ soul-efficient**: quanto o herói depende de ouro;
- **frágil ↔ tanque**: quanto ele aguenta ficar na frente.

Os oito papéis (Carry, Assassin, Dreadnought, Frontliner, Paladin, Support, Mage e
Traveller) são uma **classificação editorial** do kit/posicionamento, não uma tier list
oficial. Cada herói tem um papel primário; a ficha mostra o papel e as duas barras.
O papel não muda a build: o coach continua sendo a fonte do plano e dos itens.

## Como os dados chegam (o sync)

O jogo muda; o snapshot precisa ser atualizado.

1. Um workflow do GitHub (ou você rodando o script) chama o sync.
2. O script baixa itens, heróis, builds e estatísticas da API pública.
3. Ele grava os arquivos em `internal/data/` e as imagens em `internal/web/static/assets/`.
4. Faz commit no repositório.
5. O Render vê o commit, rebuilda a imagem Docker e sobe a versão nova.

É um processo **em lote**: o site não fica consultando a API o tempo todo. O painel
`/admin` mostra a data do último sync e permite testar as fontes.

## Onde roda

- **Local:** `go run .` sobe em `127.0.0.1:8787` (aqui no sandbox está em `8788`).
- **Produção:** uma imagem Docker pequena num serviço do Render.
- O mesmo binário serve o site, as APIs e o painel.
- Não tem banco de dados. O “banco” é o snapshot embutido; um volume `/data` é opcional.

## Segurança e acesso

- **`ACCESS_KEY`**: transforma o site em algo fechado. O amigo abre
  `https://seu-app.onrender.com/?k=CHAVE`, ganha um cookie de 30 dias e entra. Sem a chave,
  o servidor responde 404.
- **`ADMIN_TOKEN`**: protege o `/admin` e as APIs de administração. É separado da chave
  dos amigos.
- **`/healthz`**: fica aberto para o Render saber se o serviço está vivo.
- **`noindex`**: evita que o site apareça no Google.

## O painel `/admin`

É a “sala de máquinas”:

- saúde, versão, tempo no ar, memória;
- arquivos de dados e de onde vieram (embutido ou volume);
- última sincronização;
- **dependências externas**: o que o sync usa e se está respondendo;
- **endpoints internos**: quais rotas foram chamadas e com qual latência;
- botão para testar as fontes de rede.

Ele não é necessário para o site funcionar; serve para você entender e diagnosticar.

## Por que foi feito assim

Vantagens:

- **simples de hospedar**: um container, uma porta;
- **barato**: Render free para 5–20 amigos;
- **rápido**: resposta local, sem ida e volta para API;
- **confiável**: se a API do jogo cair, o site continua;
- **fácil de desenvolver**: React no front, Go no back, JSON no meio.

Trade-offs:

- os dados têm a idade do último sync (não são “ao vivo”);
- as regras do coach são estáticas, não um modelo de IA;
- atualizar dados exige rebuild/deploy;
- o Render free dorme após alguns minutos sem acesso.

## Se algo parecer errado

1. `/healthz` responde `ok`? Se não, o processo caiu.
2. `/admin` mostra o último sync? Se não, rode o sync.
3. As dependências aparecem `ok` no teste? Se não, é rede/bloqueio do host.
4. O dado está velho? É o snapshot; faça um novo sync e deploy.

## Mapa do repositório

```
main.go                 → sobe o servidor e o CLI
observability.go        → métricas e teste de dependências
internal/coach/         → regras do conselho
internal/web/           → rotas, SPA embutida e /admin
internal/data/          → snapshot JSON
scripts/sync-game-data.py → atualiza o snapshot
web/                    → código React (Vite)
docs/ARCHITECTURE.md    → diagrama técnico
docs/architecture.drawio→ diagrama editável no draw.io
```

## Glossário rápido

- **SPA:** site que carrega uma vez e troca de tela sem recarregar a página.
- **Snapshot:** cópia congelada dos dados numa data.
- **Sync:** processo que atualiza essa cópia.
- **Engine:** parte do Go que aplica as regras e monta a resposta.
- **Docker:** pacote padronizado com o programa e suas dependências.
- **Cookie:** arquivo pequeno no navegador que guarda a chave de acesso.
