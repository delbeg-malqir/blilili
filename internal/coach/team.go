package coach

import (
	"fmt"
	"sort"
)

// Comp é o retrato de uma composição: quantos heróis de cada função/atributo.
type Comp struct {
	Heroes    int `json:"heroes"`
	Frontline int `json:"frontline"`
	CC        int `json:"cc"`
	Heal      int `json:"heal"`
	Sustain   int `json:"sustain"`
	Burst     int `json:"burst"`
	Dive      int `json:"dive"`
	Poke      int `json:"poke"`
	Stealth   int `json:"stealth"`
	Summon    int `json:"summon"`
	Execute   int `json:"execute"`
	Early     int `json:"early"`
	Scaling   int `json:"scaling"`
	Bullet    int `json:"bullet"`
	Spirit    int `json:"spirit"`
	Hybrid    int `json:"hybrid"`
}

func (c Comp) sustainTotal() int { return c.Heal + c.Sustain }

// PairClash é um confronto individual dentro do 6v6.
type PairClash struct {
	You   string `json:"you"`
	Enemy string `json:"enemy"`
	Score int    `json:"score"`
	Why   string `json:"why"`
}

// TeamAdvice é a análise de time inteiro.
type TeamAdvice struct {
	You     []Hero `json:"you"`
	Enemy   []Hero `json:"enemy"`
	Tone    string `json:"tone"`
	Verdict string `json:"verdict"`
	Score   int    `json:"score"`
	Summary string `json:"summary"`

	YourComp  Comp `json:"yourComp"`
	EnemyComp Comp `json:"enemyComp"`

	Advantages []string    `json:"advantages"`
	Problems   []string    `json:"problems"`
	Plan       []string    `json:"plan"`
	Items      []ItemPick  `json:"items"`
	Threats    []PairClash `json:"threats"`
	Targets    []PairClash `json:"targets"`
	Gold       string      `json:"gold"`
}

func buildComp(heroes []Hero) Comp {
	c := Comp{Heroes: len(heroes)}
	for _, h := range heroes {
		if h.Archetype == "tank" || h.Archetype == "bruiser" || has(h.Tags, "tank") {
			c.Frontline++
		}
		if has(h.Tags, "cc") {
			c.CC++
		}
		if has(h.Tags, "heal") {
			c.Heal++
		}
		if has(h.Tags, "sustain") {
			c.Sustain++
		}
		if has(h.Tags, "burst") {
			c.Burst++
		}
		if has(h.Tags, "dive") {
			c.Dive++
		}
		if has(h.Tags, "poke") {
			c.Poke++
		}
		if has(h.Tags, "stealth") {
			c.Stealth++
		}
		if has(h.Tags, "summon") {
			c.Summon++
		}
		if has(h.Tags, "execute") {
			c.Execute++
		}
		if has(h.Tags, "early") {
			c.Early++
		}
		if has(h.Tags, "scaling") {
			c.Scaling++
		}
		switch h.Damage {
		case "tiro":
			c.Bullet++
		case "espírito":
			c.Spirit++
		default:
			c.Hybrid++
		}
	}
	return c
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Team monta a análise de uma composição contra outra.
func (c *Coach) Team(you, enemy []Hero) TeamAdvice {
	y := buildComp(you)
	e := buildComp(enemy)

	score := 0
	score += clampInt(y.Frontline-e.Frontline, -2, 2)
	score += clampInt(y.CC-e.CC, -2, 2)
	score += clampInt(y.sustainTotal()-e.sustainTotal(), -1, 1)
	score += clampInt(y.Early-e.Early, -1, 1)
	score += clampInt(y.Scaling-e.Scaling, -1, 1)
	if y.Frontline == 0 && e.Frontline >= 2 {
		score--
	}
	if y.CC == 0 && e.Dive >= 2 {
		score--
	}
	if y.Bullet == 0 && y.Hybrid == 0 && e.Frontline >= 2 {
		score--
	}
	if y.Spirit == 0 && y.Hybrid == 0 && e.Frontline >= 2 {
		score--
	}
	score = clampInt(score, -6, 6)

	tone, verdict := "even", "Equilibrado"
	switch {
	case score >= 2:
		tone, verdict = "good", "Favorável"
	case score <= -2:
		tone, verdict = "bad", "Difícil"
	}

	a := TeamAdvice{
		You:       you,
		Enemy:     enemy,
		Tone:      tone,
		Verdict:   verdict,
		Score:     score,
		YourComp:  y,
		EnemyComp: e,
		Summary: fmt.Sprintf(
			"Seu time tem %d de frente, %d de CC e %d de cura/sustain; o deles tem %d, %d e %d.",
			y.Frontline, y.CC, y.sustainTotal(), e.Frontline, e.CC, e.sustainTotal()),
		Advantages: advantages(y, e),
		Problems:   problems(y, e),
		Plan:       teamPlan(y, e),
		Items:      c.teamItems(e),
		Threats:    c.clashes(you, enemy, true),
		Targets:    c.clashes(you, enemy, false),
		Gold:       teamGold(y, e),
	}
	return a
}

func advantages(y, e Comp) []string {
	var out []string
	add := func(s string) {
		if len(out) < 4 {
			out = append(out, s)
		}
	}
	if y.Frontline > e.Frontline {
		add(fmt.Sprintf("Mais frontline (%d contra %d): a entrada é sua, eles recuam primeiro.", y.Frontline, e.Frontline))
	}
	if y.CC > e.CC {
		add(fmt.Sprintf("Mais controle (%d contra %d): vocês punem melhor quem se compromete.", y.CC, e.CC))
	}
	if y.sustainTotal() > e.sustainTotal() {
		add("Mais cura/sustain: a luta longa e o pós-luta são seus.")
	}
	if y.Early > e.Scaling {
		add("Time de early game contra time de late: a pressa joga a seu favor.")
	}
	if y.Scaling > e.Early {
		add("Time de late contra time de early: sobreviver já é vantagem.")
	}
	if y.Bullet+y.Hybrid > 0 && e.Frontline >= 2 {
		add("Você tem dano de tiro para derreter a frontline deles.")
	}
	if e.sustainTotal() == 0 {
		add("O time deles não cura: poke e trade longo rendem muito.")
	}
	if e.CC == 0 {
		add("O time deles não tem CC: dive e escape ficam livres.")
	}
	if y.Stealth > 0 && e.CC < 2 {
		add("Você tem pick/stealth: dá para abrir 4v5 antes da luta.")
	}
	if len(out) == 0 {
		out = append(out, "Composições parecidas: decide execução e posicionamento, não o papel.")
	}
	return out
}

func problems(y, e Comp) []string {
	var out []string
	add := func(s string) {
		if len(out) < 5 {
			out = append(out, s)
		}
	}
	if y.Frontline == 0 {
		add("Sem frontline: ninguém segura a entrada. Jogue de kite e não abra luta de frente.")
	}
	if y.CC == 0 {
		add("Sem CC: fica difícil punir dive e segurar o carry deles.")
	}
	if y.Bullet == 0 && y.Hybrid == 0 {
		add("Dano só de espírito: tanque com Spirit Resilience te trava.")
	}
	if y.Spirit == 0 && y.Hybrid == 0 {
		add("Dano só de tiro: Metal Skin e Bullet Resilience seguram vocês.")
	}
	if y.sustainTotal() == 0 {
		add("Sem cura/sustain: trades longas e pós-luta são ruins.")
	}
	if e.Frontline-y.Frontline >= 2 {
		add(fmt.Sprintf("Eles têm %d de frente a mais: não troque dano parado.", e.Frontline-y.Frontline))
	}
	if e.CC-y.CC >= 2 {
		add("Muito CC do outro lado: Unstoppable e Debuff Reducer no time.")
	}
	if e.Scaling-y.Scaling >= 2 {
		add("O late é deles: feche o jogo antes dos 25 minutos.")
	}
	if e.Poke >= 2 {
		add("Poke demais: não fique no aberto nem empurre wave sozinho.")
	}
	if len(out) == 0 {
		add("Nenhum buraco grave de composição: jogue pelo mapa e pelas lutas certas.")
	}
	return out
}

func teamPlan(y, e Comp) []string {
	var out []string
	add := func(s string) {
		if len(out) < 5 {
			out = append(out, s)
		}
	}
	if y.Early > e.Scaling {
		add("Force objetivo e torre antes dos 15 minutos: não deixe o jogo esfriar.")
	}
	if y.Scaling > e.Early {
		add("Evite 5v5 sem item: farme, defenda walker e vire no late.")
	}
	if y.Frontline > e.Frontline {
		add("Inicie a luta: você tem quem segure a entrada e o time deles não.")
	}
	if e.Dive >= 2 {
		add("Proteja o carry: guarde CC para o segundo dive, não gaste no primeiro.")
	}
	if y.Dive >= 2 {
		add("Jogue de pick: entre junto no alvo isolado, não espalhe o dive.")
	}
	if e.Poke >= 2 {
		add("Rotacione por dentro do mapa e force luta em corredor, onde o poke perde.")
	}
	if y.Stealth > 0 {
		add("Use o stealth para abrir o mapa e pegar o suporte deles antes da luta.")
	}
	if y.sustainTotal() > e.sustainTotal() {
		add("Aceite trocas longas: vocês ganham o pós-luta e o próximo objetivo.")
	}
	if len(out) < 3 {
		add("Jogue por wave e objetivo: walker aberta vale mais que perseguição.")
	}
	return out
}

func teamGold(y, e Comp) string {
	switch {
	case y.Early > e.Scaling:
		return "Não deixe esfriar: cada minuto de farm deles é um problema seu. Walker e objetivo agora."
	case y.Scaling > e.Early:
		return "Sobreviva ao early sem perder walker. O jogo é longo e o late é seu."
	case y.Frontline > e.Frontline:
		return "Você tem a frontline: escolha o terreno e inicie. Não deixe eles escolherem a luta."
	default:
		return "Ganhe o mapa, não a kill: walker aberta e visão valem mais que uma perseguição."
	}
}

// clashes devolve os confrontos individuais mais perigosos (threats) ou mais
// favoráveis (targets) dentro do 6v6.
func (c *Coach) clashes(you, enemy []Hero, worst bool) []PairClash {
	var all []PairClash
	for i := range you {
		for j := range enemy {
			sc, reasons := scoreMatchup(&you[i], &enemy[j])
			why := ""
			if len(reasons) > 0 {
				why = reasons[0]
			}
			all = append(all, PairClash{You: you[i].Name, Enemy: enemy[j].Name, Score: sc, Why: why})
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if worst {
			return all[i].Score < all[j].Score
		}
		return all[i].Score > all[j].Score
	})
	out := make([]PairClash, 0, 4)
	for _, p := range all {
		if worst && p.Score >= 0 {
			continue
		}
		if !worst && p.Score <= 0 {
			continue
		}
		out = append(out, p)
		if len(out) == 4 {
			break
		}
	}
	return out
}

// teamItems prioriza itens que o time inteiro deveria comprar contra a composição inimiga.
func (c *Coach) teamItems(e Comp) []ItemPick {
	out := make([]ItemPick, 0, 6)
	seen := map[string]bool{}
	add := func(name, why string, essential bool) {
		if seen[name] {
			return
		}
		seen[name] = true
		out = append(out, ItemPick{Name: name, Why: why, Essential: essential, Tier: c.ds.Tier(name)})
	}
	if e.sustainTotal() >= 2 {
		add("Healbane", "o time deles tem cura/sustain demais para ignorar", true)
	}
	if e.Frontline >= 2 {
		add("Armor Piercer", "perfura a resistência da frontline deles", false)
		add("Tankbuster", "dano extra contra os tanques", false)
	}
	if e.CC >= 3 {
		add("Unstoppable", "imunidade a CC para não perder a luta inteira preso", true)
	}
	if e.Stealth >= 1 {
		add("Return Fire", "devolve o burst de quem aparece do stealth", false)
	}
	if e.Poke >= 2 {
		add("Warp Stone", "fecha a distância contra o poke", false)
	}
	if e.Dive >= 2 {
		add("Reactive Barrier", "sobrevive à iniciação dupla", true)
	}
	if e.Summon >= 2 {
		add("Tesla Bullets", "limpa invocações em área", false)
	}
	if e.Execute >= 1 {
		add("Cheat Death", "segura a execução no fim da luta", false)
	}
	if e.Burst >= 2 {
		if e.Spirit > e.Bullet {
			add("Spirit Resilience", "reduz o estouro de espírito do time deles", false)
		} else {
			add("Metal Skin", "imunidade a tiro na hora do burst", false)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ti, tj := out[i].Tier, out[j].Tier
		if ti == 0 {
			ti = 99
		}
		if tj == 0 {
			tj = 99
		}
		if ti != tj {
			return ti < tj
		}
		if out[i].Essential != out[j].Essential {
			return out[i].Essential
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}
