package coach

import (
	"fmt"
	"sort"
	"strings"
)

// Tip é um conselho curto com um rótulo.
type Tip struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// ItemPick é uma recomendação de item com o motivo.
type ItemPick struct {
	Name      string `json:"name"`
	Why       string `json:"why"`
	Essential bool   `json:"essential"`
	Tier      int    `json:"tier"`
}

// Advice é o resultado completo de um confronto.
type Advice struct {
	Hero    Hero   `json:"hero"`
	Enemy   Hero   `json:"enemy"`
	Score   int    `json:"score"`
	Verdict string `json:"verdict"`
	Tone    string `json:"tone"` // good | even | bad
	Summary string `json:"summary"`

	Reasons  []string   `json:"reasons"`
	Lane     []string   `json:"lane"`
	Threats  []string   `json:"threats"`
	KillPlan []string   `json:"killPlan"`
	Items    []ItemPick `json:"items"`
	Spikes   []string   `json:"spikes"`
	Build    Build      `json:"build"`
	Note     string     `json:"note,omitempty"`
}

// Coach gera conselhos a partir do dataset.
type Coach struct {
	ds *Dataset
}

func New(ds *Dataset) *Coach { return &Coach{ds: ds} }

// Dataset expõe os dados (usado pela camada web/CLI).
func (c *Coach) Dataset() *Dataset { return c.ds }

type rule struct {
	tag       string
	name      string
	why       string
	essential bool
}

// Ordem = prioridade: as primeiras regras que casarem entram primeiro.
var itemRules = []rule{
	{"cc", "Unstoppable", "imunidade a controle: o combo dele não te segura", true},
	{"dive", "Reactive Barrier", "barreira automática quando você leva CC, boa contra dive com stun", true},
	{"heal", "Healbane", "reduz a cura recebida pelo time dele: sem isso a luta longa é deles", true},
	{"sustain", "Healbane", "corta a cura/dreno dele (lifesteal, habilidades de cura)", false},
	{"tank", "Armor Piercer", "perfura a resistência de tiro do tanque", false},
	{"tank", "Tankbuster", "ignora resistência espiritual e castiga alvos com muita vida", false},
	{"stealth", "Return Fire", "devolve dano de quem te ataca: bom contra burst de tiro", false},
	{"poke", "Warp Stone", "pula em cima do poke e corta a distância de uma vez", false},
	{"execute", "Cheat Death", "segura o dano letal da execução", true},
	{"mobility", "Slowing Hex", "trava o escape dele para o all-in", false},
	{"summon", "Tesla Bullets", "limpa invocações em área enquanto você atira", false},
	{"debuff", "Dispel Magic", "limpa marcas e queimaduras (ex.: Djinn's Mark do Mirage)", false},
	{"debuff", "Debuff Reducer", "reduz a duração do debuff dele", false},
	{"aoe", "Spirit Resilience", "sobrevive ao dano em área de espírito", false},
	{"zone", "Divine Barrier", "barreira para atravessar a área negada", false},
}

var itemTiers = map[string]int{
	"Unstoppable": 4, "Reactive Barrier": 2, "Healbane": 2, "Decay": 2,
	"Armor Piercer": 4, "Tankbuster": 4, "Return Fire": 2, "Warp Stone": 3,
	"Cheat Death": 4, "Slowing Hex": 2, "Tesla Bullets": 3, "Dispel Magic": 3,
	"Debuff Reducer": 2, "Spirit Resilience": 3, "Divine Barrier": 4,
	"Metal Skin": 3, "Bullet Resilience": 3,
}

// counterItems devolve até 4 itens indicados contra o inimigo, dos mais
// baratos (que dá pra comprar cedo) para os mais caros.
func (c *Coach) counterItems(enemy *Hero) []ItemPick {
	out := make([]ItemPick, 0, 6)
	seen := map[string]bool{}
	add := func(name, why string, essential bool) {
		if seen[name] {
			return
		}
		seen[name] = true
		out = append(out, ItemPick{Name: name, Why: why, Essential: essential, Tier: c.ds.Tier(name)})
	}
	for _, r := range itemRules {
		if has(enemy.Tags, r.tag) {
			add(r.name, r.why, r.essential)
		}
	}
	// Ajuste pelo tipo de dano principal do inimigo.
	if has(enemy.Tags, "burst") {
		switch enemy.Damage {
		case "tiro":
			add("Metal Skin", "imunidade a tiro na hora do burst", true)
		case "espírito":
			add("Spirit Resilience", "reduz o estouro de espírito dele", true)
		default:
			add("Divine Barrier", "barreira para absorver o combo híbrido", false)
		}
	}
	if has(enemy.Tags, "aoe") && enemy.Damage != "espírito" {
		add("Bullet Resilience", "aguenta o dano em área de tiro", false)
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
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// Advice monta o conselho completo.
func (c *Coach) Advice(me, enemy *Hero) Advice {
	score, reasons := scoreMatchup(me, enemy)
	tone, verdict := "even", "Equilibrado"
	switch {
	case score >= 2:
		tone, verdict = "good", "Favorável"
	case score <= -2:
		tone, verdict = "bad", "Difícil"
	}

	a := Advice{
		Hero:     *me,
		Enemy:    *enemy,
		Score:    score,
		Verdict:  verdict,
		Tone:     tone,
		Reasons:  reasons,
		Lane:     lanePlan(me, enemy),
		Threats:  threats(enemy),
		KillPlan: killPlan(me, enemy),
		Items:    c.counterItems(enemy),
		Spikes:   []string{me.Spike, "Cuidado: " + lowerFirst(enemy.Spike)},
	}
	a.Summary = summary(me, enemy, verdict)
	a.Build = a.BuildWithCounters()
	a.Note = c.matchupNote(me, enemy)
	return a
}

func (c *Coach) matchupNote(me, enemy *Hero) string {
	if n, ok := c.ds.Matchups[me.Slug+"|"+enemy.Slug]; ok {
		return n
	}
	return ""
}

func summary(me, enemy *Hero, verdict string) string {
	var tail string
	switch verdict {
	case "Favorável":
		tail = "No papel a lane é sua: jogue para punir o erro dele, não para trocar de igual."
	case "Difícil":
		tail = "No papel a lane é ingrata: sobreviva, farme e só force quando tiver item ou cooldown."
	default:
		tail = "Lane de detalhe: quem se compromete primeiro normalmente perde a trade."
	}
	return fmt.Sprintf("Você de %s (%s) contra %s (%s). %s", me.Name, me.Role, enemy.Name, enemy.Role, tail)
}

func scoreMatchup(me, enemy *Hero) (int, []string) {
	score := 0
	var reasons []string
	add := func(delta int, why string) {
		score += delta
		reasons = append(reasons, why)
	}

	if has(me.Counters, enemy.Slug) {
		add(2, "Seu boneco é um counter direto dele.")
	}
	if has(me.WeakTo, enemy.Slug) {
		add(-2, "Ele é um counter direto do seu boneco.")
	}
	if rangeRank(me.Range) > rangeRank(enemy.Range) {
		add(1, "Você tem vantagem de alcance na lane.")
	} else if rangeRank(me.Range) < rangeRank(enemy.Range) {
		add(-1, "Ele te machuca de longe e você precisa fechar a distância.")
	}
	if has(me.Tags, "tank") && has(enemy.Tags, "burst") {
		add(1, "Você aguenta o burst dele; ele não te mata de um combo.")
	}
	if !has(me.Tags, "tank") && has(enemy.Tags, "burst") {
		add(-1, "Você é alvo de burst: um combo certo te apaga.")
	}
	if has(me.Tags, "mobility") && has(enemy.Tags, "poke") {
		add(1, "Sua mobilidade fecha a distância do poke dele.")
	}
	if !has(me.Tags, "mobility") && has(enemy.Tags, "poke") && rangeRank(enemy.Range) > rangeRank(me.Range) {
		add(-1, "Sem mobilidade, o poke dele te desgasta de graça.")
	}
	if has(me.Tags, "early") && has(enemy.Tags, "scaling") {
		add(1, "Você domina o começo; a pressa é sua aliada.")
	}
	if has(me.Tags, "scaling") && has(enemy.Tags, "early") {
		add(-1, "Ele é mais forte cedo; sobreviver já é lucro.")
	}
	if score > 5 {
		score = 5
	}
	if score < -5 {
		score = -5
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "Confronto sem vantagem clara de kit: decide na execução.")
	}
	return score, reasons
}

func rangeRank(r string) int {
	switch r {
	case "corpo a corpo":
		return 0
	case "curto":
		return 1
	case "médio":
		return 2
	case "longo":
		return 3
	}
	return 1
}

func lanePlan(me, enemy *Hero) []string {
	var out []string
	mr, er := rangeRank(me.Range), rangeRank(enemy.Range)

	switch {
	case mr > er:
		out = append(out, "Mantenha a distância: você ganha a trade no aberto. Se ele encostar, recue pelo mesmo corredor — não tente dar a volta.")
	case mr < er:
		out = append(out, "A lane é dele no aberto. Jogue atrás de cover, farme perto da torre e só avance quando ele estiver sem cooldown ou recarregando.")
	default:
		out = append(out, "Distância neutra: deixe ele se comprometer primeiro. Quem dá o primeiro passo errado perde a trade.")
	}

	if has(enemy.Tags, "poke") {
		out = append(out, "Não fique parado no meio da wave: use as tropas como escudo e obrigue ele a se expor para te acertar.")
	}
	if (has(enemy.Tags, "heal") || has(enemy.Tags, "sustain")) && !has(me.Tags, "sustain") {
		out = append(out, "Não troque dano por dano: ele se sustenta. Faça burst curto e saia, ou compre anti-cura antes do all-in.")
	}
	if has(me.Tags, "early") && has(enemy.Tags, "scaling") {
		out = append(out, "Sua janela é agora: pressione antes dos 15 minutos, negue farm e force objetivo. Se o jogo esticar, a lane vira dele.")
	}
	if has(me.Tags, "scaling") && has(enemy.Tags, "early") {
		out = append(out, "Sobreviva sem morrer por wave. Cada minuto de farm vale mais que uma kill arriscada — o late é seu.")
	}
	if has(enemy.Tags, "dive") {
		out = append(out, "Ele inicia em cima de você: lute perto da torre e das tropas, nunca no meio aberto com o dash gasto.")
	}
	if len(out) < 4 {
		out = append(out, "Puna o last hit: quando ele avançar para pegar o orb, troque dano e obrigue ele a recuar.")
	}
	if len(out) < 5 {
		out = append(out, "Não lute com wave ruim: empurre, volte pra loja (800 souls) e rotacione. Orb e deny valem mais que kill arriscada.")
	}
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

func threats(enemy *Hero) []string {
	var out []string
	add := func(s string) {
		if len(out) < 5 {
			out = append(out, s)
		}
	}
	if has(enemy.Tags, "burst") {
		add("Se o combo dele acertar, você morre de 100 a 0: mantenha HP alto e guarde o escape para depois do CC.")
	}
	if has(enemy.Tags, "cc") {
		add("Ele tem controle: não gaste dash/escape antes de ver o CC sair.")
	}
	if has(enemy.Tags, "stealth") {
		add("Trate cada canto sem visão como emboscada. Metal Skin/Return Fire salvam contra o burst de tiro.")
	}
	if has(enemy.Tags, "execute") {
		add("Ele finaliza alvo com HP baixo: saia da luta antes de cair para ~30%.")
	}
	if has(enemy.Tags, "summon") {
		add("As invocações dele ocupam espaço: limpe com dano em área antes de entrar.")
	}
	if has(enemy.Tags, "zone") {
		add("Ele nega área: não lute no terreno que ele escolheu.")
	}
	if has(enemy.Tags, "tank") {
		add("Ele não morre no burst: não se comprometa em all-in longo sem anti-tanque.")
	}
	if has(enemy.Tags, "mobility") {
		add("Ele escapa fácil: guarde o slow/CC para depois do dash dele.")
	}
	if has(enemy.Tags, "heal") {
		add("Ele cura o time: foco nele ou anti-cura (Healbane/Decay) antes da luta.")
	}
	if has(enemy.Tags, "sustain") {
		add("Ele se sustenta com dreno/cura própria (lifesteal, cura de habilidade): anti-cura corta isso; trade longa pende pra ele.")
	}
	if has(enemy.Tags, "aoe") {
		add("Dano em área: não fique colado nos aliados nem lute em corredor.")
	}
	if len(out) == 0 {
		out = append(out, "Kit sem exagero de burst/CC: ganhe na troca de tiro e na economia de wave.")
	}
	return out
}

func killPlan(me, enemy *Hero) []string {
	var out []string
	for _, b := range enemy.BadAt {
		if len(out) >= 2 {
			break
		}
		out = append(out, "Ele sofre com: "+b+".")
	}
	if has(me.Tags, "burst") && !has(enemy.Tags, "tank") {
		out = append(out, "All-in: comece com seu CC, despeje o burst e não deixe ele recuar para a torre.")
	}
	if has(me.Tags, "mobility") && has(enemy.Tags, "poke") {
		out = append(out, "Feche a distância em zigzag, usando cover, e force a luta em corredor.")
	}
	if has(me.Tags, "sustain") && !has(enemy.Tags, "sustain") {
		out = append(out, "Troque longo: ele não sustenta trade estendida, então não tenha pressa.")
	}
	if has(me.Tags, "tank") && !has(enemy.Tags, "tank") && !has(enemy.Tags, "burst") {
		out = append(out, "Ande pra cima: ele não te mata antes de você chegar no corpo a corpo.")
	}
	if len(out) < 3 {
		out = append(out, "Puna o cooldown dele: force a luta logo depois que ele gastar a habilidade de entrada.")
	}
	if len(out) > 4 {
		out = out[:4]
	}
	if len(out) == 0 {
		out = append(out, "Jogue pela wave: empurre, deixe ele gastar cooldown no creeps e puna a próxima aproximação.")
	}
	return out
}

// BuildWithCounters devolve a build base com os itens de counter anexados ao core.
func (a Advice) BuildWithCounters() Build {
	b := a.Hero.Build
	core := append([]string{}, b.Core...)
	for _, it := range a.Items {
		if it.Essential && !strings.EqualFold(it.Name, "") && !containsFold(core, it.Name) && len(core) < 7 {
			core = append(core, it.Name)
		}
	}
	return Build{Early: b.Early, Core: core, Late: b.Late}
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] = r[0] - 'A' + 'a'
	}
	return string(r)
}

func containsFold(list []string, s string) bool {
	for _, v := range list {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}
