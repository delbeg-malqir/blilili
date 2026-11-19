// Package coach contém o modelo de dados e o motor que gera os conselhos
// de lane/build para um confronto entre dois heróis de Deadlock.
package coach

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Build é o caminho de itens sugerido para um herói.
type Build struct {
	Early []string `json:"early"`
	Core  []string `json:"core"`
	Late  []string `json:"late"`
}

// Hero descreve um boneco do elenco.
type Hero struct {
	Slug       string   `json:"slug"`
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	Archetype  string   `json:"archetype"`
	Difficulty string   `json:"difficulty"`
	Damage     string   `json:"damage"`
	Range      string   `json:"range"`
	Tags       []string `json:"tags"`
	GoodAt     []string `json:"goodAt"`
	BadAt      []string `json:"badAt"`
	Build      Build    `json:"build"`
	Ability    string   `json:"ability"`
	Spike      string   `json:"spike"`
	Tip        string   `json:"tip"`
	Counters   []string `json:"counters"`
	WeakTo     []string `json:"weakTo"`
}

// Item é um item da loja, com o necessário para exibir ícone e tier.
type Item struct {
	ID          int      `json:"id,omitempty"`
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Category    string   `json:"category"`
	Tier        int      `json:"tier"`
	Cost        int      `json:"cost"`
	Active      bool     `json:"active,omitempty"`
	Description string   `json:"description,omitempty"`
	Stats       []string `json:"stats,omitempty"`
}

// Dataset é o arquivo de dados completo.
type Dataset struct {
	Version  string            `json:"version"`
	Patch    string            `json:"patch"`
	Heroes   []Hero            `json:"heroes"`
	Matchups map[string]string `json:"matchups"`

	Items []Item `json:"-"`

	bySlug     map[string]*Hero
	itemByName map[string]Item
}

var validArchetypes = map[string]bool{
	"tank": true, "bruiser": true, "carry": true, "assassin": true,
	"support": true, "initiator": true, "mage": true, "sniper": true,
	"disruptor": true,
}

var validDamage = map[string]bool{"tiro": true, "espírito": true, "híbrido": true}

var validRange = map[string]bool{
	"corpo a corpo": true, "curto": true, "médio": true, "longo": true,
}

// Vocabulário controlado de tags usado pelo motor de regras.
var validTags = map[string]bool{
	"burst": true, "dive": true, "poke": true, "sustain": true,
	"stealth": true, "cc": true, "tank": true, "summon": true,
	"zone": true, "execute": true, "mobility": true, "aoe": true,
	"debuff": true, "scaling": true, "early": true, "duel": true,
	"heal": true, "support": true, "utility": true, "carry": true,
}

// Parse lê e valida o JSON de dados.
func Parse(raw []byte) (*Dataset, error) {
	var ds Dataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		return nil, fmt.Errorf("json inválido: %w", err)
	}
	if err := ds.validate(); err != nil {
		return nil, err
	}
	return &ds, nil
}

func (d *Dataset) validate() error {
	if len(d.Heroes) == 0 {
		return fmt.Errorf("nenhum herói nos dados")
	}
	d.bySlug = make(map[string]*Hero, len(d.Heroes))
	for i := range d.Heroes {
		h := &d.Heroes[i]
		if h.Slug == "" || h.Name == "" {
			return fmt.Errorf("herói #%d sem slug/nome", i)
		}
		if _, dup := d.bySlug[h.Slug]; dup {
			return fmt.Errorf("slug duplicado: %s", h.Slug)
		}
		d.bySlug[h.Slug] = h
		if !validArchetypes[h.Archetype] {
			return fmt.Errorf("%s: arquétipo inválido %q", h.Slug, h.Archetype)
		}
		if !validDamage[h.Damage] {
			return fmt.Errorf("%s: dano inválido %q", h.Slug, h.Damage)
		}
		if !validRange[h.Range] {
			return fmt.Errorf("%s: alcance inválido %q", h.Slug, h.Range)
		}
		for _, t := range h.Tags {
			if !validTags[t] {
				return fmt.Errorf("%s: tag inválida %q", h.Slug, t)
			}
		}
		if len(h.Build.Early) == 0 || len(h.Build.Core) == 0 || len(h.Build.Late) == 0 {
			return fmt.Errorf("%s: build incompleta", h.Slug)
		}
		if len(h.GoodAt) == 0 || len(h.BadAt) == 0 {
			return fmt.Errorf("%s: goodAt/badAt vazios", h.Slug)
		}
	}
	for slug, h := range d.bySlug {
		for _, ref := range append(append([]string{}, h.Counters...), h.WeakTo...) {
			if _, ok := d.bySlug[ref]; !ok {
				return fmt.Errorf("%s: referência a herói inexistente %q", slug, ref)
			}
		}
	}
	for key, text := range d.Matchups {
		parts := strings.Split(key, "|")
		if len(parts) != 2 {
			return fmt.Errorf("matchup com chave inválida %q (use heroi|inimigo)", key)
		}
		for _, p := range parts {
			if _, ok := d.bySlug[p]; !ok {
				return fmt.Errorf("matchup %q referencia herói inexistente %q", key, p)
			}
		}
		if strings.TrimSpace(text) == "" {
			return fmt.Errorf("matchup %q sem texto", key)
		}
	}
	return nil
}

// LoadItems anexa o catálogo de itens (tier, categoria, ícone).
func (d *Dataset) LoadItems(raw []byte) error {
	var payload struct {
		Items []Item `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("items.json inválido: %w", err)
	}
	if d.itemByName == nil {
		d.itemByName = make(map[string]Item, len(payload.Items))
	}
	for _, it := range payload.Items {
		if it.Name == "" || it.Slug == "" {
			continue
		}
		if _, dup := d.itemByName[it.Name]; dup {
			continue
		}
		d.itemByName[it.Name] = it
	}
	d.Items = payload.Items
	return nil
}

// Item devolve um item do catálogo pelo nome exato.
func (d *Dataset) Item(name string) (Item, bool) {
	it, ok := d.itemByName[name]
	return it, ok
}

// Tier devolve o tier de um item (1..4); usa o catálogo e cai no mapa fixo.
func (d *Dataset) Tier(name string) int {
	if it, ok := d.itemByName[name]; ok && it.Tier > 0 {
		return it.Tier
	}
	return itemTiers[name]
}

// Hero devolve um herói pelo slug.
func (d *Dataset) Hero(slug string) (*Hero, bool) {
	h, ok := d.bySlug[strings.ToLower(strings.TrimSpace(slug))]
	return h, ok
}

// All devolve todos os heróis na ordem do arquivo.
func (d *Dataset) All() []Hero { return d.Heroes }

// Names devolve "slug — Nome" para mensagens de erro.
func (d *Dataset) Names() []string {
	out := make([]string, 0, len(d.Heroes))
	for _, h := range d.Heroes {
		out = append(out, h.Slug)
	}
	sort.Strings(out)
	return out
}

// Apelidos comuns que não batem direto com o nome ou o slug.
var aliases = map[string]string{
	"mo and krill": "mo-and-krill", "mo e krill": "mo-and-krill", "mo krill": "mo-and-krill",
	"mokrill": "mo-and-krill", "doorman": "the-doorman", "the doorman": "the-doorman",
	"greytalon": "grey-talon", "grey talon": "grey-talon",
	"ladygeist": "lady-geist", "lady geist": "lady-geist",
	"deadman danny": "deadman-danny", "danny": "deadman-danny",
	"nurse harrow": "nurse-harrow", "rat king": "rat-king",
	"seven": "seven", "haze": "haze",
}

// Resolve tenta achar o herói por slug ou por nome (case-insensitive, sem acento
// no final das contas: compara normalizado).
func (d *Dataset) Resolve(q string) (*Hero, bool) {
	q = strings.TrimSpace(q)
	if h, ok := d.Hero(q); ok {
		return h, true
	}
	nq := normalize(q)
	if slug, ok := aliases[nq]; ok {
		if h, ok := d.Hero(slug); ok {
			return h, true
		}
	}
	for i := range d.Heroes {
		h := &d.Heroes[i]
		if normalize(h.Name) == nq || normalize(strings.ReplaceAll(h.Name, " ", "")) == nq {
			return h, true
		}
	}
	return nil, false
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	r := strings.NewReplacer(
		"á", "a", "à", "a", "ã", "a", "â", "a",
		"é", "e", "ê", "e", "í", "i", "ó", "o",
		"ô", "o", "õ", "o", "ú", "u", "ç", "c",
		"&", "e",
	)
	return r.Replace(s)
}

func has(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
