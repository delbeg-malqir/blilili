# Revisão das dicas — o que bate com o jogo (nov/2026)

Este documento registra a checagem das recomendações do motor contra fontes do jogo e
dados de partidas. Não é uma tier list: é a auditoria do que o app afirma.

## Fontes usadas

- [Deadlock Wiki — Dispel Magic](https://deadlock.wiki/Dispel_Magic) e
  [Metal Skin](https://deadlock.wiki/Metal_Skin) (descrições oficiais dos itens)
- [DenyPick — Abrams](https://denypick.com/heroes/abrams/),
  [Mirage](https://denypick.com/heroes/mirage/) e
  [Infernus](https://denypick.com/heroes/infernus/) (counters, itens e janelas)
- [RankForge — Laning Guide 2026](https://rankforge.gg/blog/deadlock-laning-guide)
  (souls, orbs, denies, wave control, power spikes)
- [Deadlock API — `hero-counter-stats`](https://api.deadlock-api.com/v1/analytics/hero-counter-stats)
  (winrate real por par, usado no snapshot `matchups.json`)
- [Fórum oficial — Counterspell não bloqueia Djinn's Mark](https://forums.playdeadlock.com/threads/counterspell-does-not-block-djinns-mark.129562/)
  (contexto: a marca é debuff, e o counter é limpar, não bloquear)

## O que foi confirmado

| Afirmação do app | Evidência | Ação |
| --- | --- | --- |
| **Dispel Magic limpa marcas do Mirage** | DenyPick: "clears Djinn's Mark and Fire Scarabs from you"; descrição do item: purga debuffs não-ultimates | Texto do item agora cita marcas/queimaduras; Haze x Mirage recomenda Dispel Magic e há teste |
| **Mirage tem sustain** (o "se cura" que parecia estranho) | Fire Scarabs drenam 8 HP/s para ele; DenyPick manda comprar anti-heal antes de duas cargas | Voltou a tag `sustain`, mas com texto preciso: "dreno/cura própria (escaravelhos, lifesteal)" e Healbane/Decay como counter |
| **Infernus não cura de forma inata** | Kit é burn/DoT; sustain vem de itens (Leech etc.), não de habilidade | Continua sem `sustain`; ameaça não diz "se cura" (teste garante) |
| **Anti-cura contra Abrams** | DenyPick: Healbane/Decay/Toxic Bullets "shut down Siphon Life and Infernal Resilience" | Já era o comportamento; Haze x Abrams agora mostra Healbane |
| **Unstoppable contra CC/puxões** | DenyPick lista Unstoppable contra pulls/knockbacks; item é imune a stun/silence/sleep/root/disarm | Regra de `cc` mantida |
| **Kitar Abrams acima de 17m** | Shotgun cai de 17m a 40m; habilidades exigem curto alcance | Plano de lane por alcance já cobria; mantido |
| **Punir last hit, não lutar com wave ruim, push→shop→rotate** | RankForge: punish the last hit, don't fight bad wave, push→shop→rotate, track power spikes | Duas dicas novas no plano de lane (last hit e wave/loja/rotação) |
| **Haze x Abrams não é counter duro** | API: Haze 50,6% em 154 mil partidas | Removido `weakTo`/counter; veredito agora "Equilibrado" |
| **Haze x Mirage é favorável** | API: Haze 58,9% em 60,8 mil partidas | Adicionado como counter; teste espera "Favorável" + Dispel Magic |
| **Tankbuster / Armor Piercer / Reactive Barrier / Return Fire / Cheat Death** | Descrições oficiais dos itens | Textos de "por quê" reescritos para bater com o efeito real |

## Dados empíricos integrados

`scripts/sync-game-data.py` agora baixa `hero-counter-stats` e gera
`internal/data/matchups.json` com **1.892 pares** (winrate + amostra). O app mostra:

- no coach: card **"Dados reais do confronto"** com winrate e número de partidas;
- na ficha do herói: lista de "ganha de" / "cuidado com" com winrate.

Ressalva importante: o winrate é do **jogo inteiro, todos os ranks**, enquanto a nota do
coach é uma leitura de **lane**. Quando os dois discordam, o app mostra os dois — não
esconde o dado.

## Limites da revisão

- Números de habilidades e itens mudam a cada patch; o snapshot é de novembro/2026.
- Builds populares são amostras agregadas, não receita ótima para o seu time.
- Heróis novos têm menos dados e descrições mais genéricas.
- Não validamos interações raras (imbue, itens de Street Brawl, bugs de patch).

## Como reproduzir

```bash
python3 scripts/sync-game-data.py   # atualiza matchups/builds/fichas
go test ./...                       # inclui testes de counters e de itens
```

Os testes `TestItensDeCounter` e `TestConfrontoConhecido` travam as conclusões acima
para que uma edição futura não reintroduza o "se cura" do Infernus ou tire o Dispel
Magic do confronto contra Mirage.
