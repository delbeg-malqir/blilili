package coach_test

import (
	"strings"
	"testing"

	"deadlockcoach/internal/coach"
	"deadlockcoach/internal/data"
)

func loadDataset(t *testing.T) *coach.Dataset {
	t.Helper()
	raw, err := data.Read("heroes.json")
	if err != nil {
		t.Fatalf("ler dados: %v", err)
	}
	ds, err := coach.Parse(raw)
	if err != nil {
		t.Fatalf("parse dos dados: %v", err)
	}
	return ds
}

func TestDatasetCompleto(t *testing.T) {
	ds := loadDataset(t)
	if got := len(ds.All()); got != 44 {
		t.Fatalf("esperava 44 heróis, achei %d", got)
	}
	if ds.Version == "" || ds.Patch == "" {
		t.Fatal("versão/patch vazios")
	}
	for _, h := range ds.All() {
		if h.Role == "" || h.Tip == "" || h.Ability == "" || h.Spike == "" {
			t.Errorf("%s: campo de texto vazio", h.Slug)
		}
	}
}

func TestTodosOsConfrontos(t *testing.T) {
	ds := loadDataset(t)
	c := coach.New(ds)
	heroes := ds.All()

	for i := range heroes {
		for j := range heroes {
			if i == j {
				continue
			}
			me, enemy := &heroes[i], &heroes[j]
			a := c.Advice(me, enemy)

			if a.Score < -5 || a.Score > 5 {
				t.Errorf("%s vs %s: score fora do intervalo: %d", me.Slug, enemy.Slug, a.Score)
			}
			if a.Verdict == "" || a.Tone == "" {
				t.Errorf("%s vs %s: veredito vazio", me.Slug, enemy.Slug)
			}
			if len(a.Lane) == 0 || len(a.KillPlan) == 0 || len(a.Threats) == 0 || len(a.Spikes) == 0 {
				t.Errorf("%s vs %s: seção vazia", me.Slug, enemy.Slug)
			}
			if len(a.Items) > 4 {
				t.Errorf("%s vs %s: itens demais (%d)", me.Slug, enemy.Slug, len(a.Items))
			}
			for _, it := range a.Items {
				if it.Name == "" || it.Why == "" {
					t.Errorf("%s vs %s: item sem nome/motivo", me.Slug, enemy.Slug)
				}
			}
			if len(a.Build.Core) == 0 || len(a.Build.Early) == 0 || len(a.Build.Late) == 0 {
				t.Errorf("%s vs %s: build vazia", me.Slug, enemy.Slug)
			}
		}
	}
}

func TestConfrontoConhecido(t *testing.T) {
	ds := loadDataset(t)
	c := coach.New(ds)

	haze, _ := ds.Hero("haze")
	abrams, _ := ds.Hero("abrams")

	a := c.Advice(haze, abrams)
	if a.Note == "" {
		t.Fatal("nota específica do confronto não apareceu")
	}
	if !strings.Contains(strings.Join(a.Threats, " "), "anti-cura") && !strings.Contains(strings.Join(a.Lane, " "), "anti-cura") {
		t.Fatal("conselho contra sustain deveria citar anti-cura")
	}

	// Com os dados de winrate (DenyPick/API), Abrams x Haze não é mais counter duro.
	rev := c.Advice(abrams, haze)
	if rev.Tone == "good" {
		t.Fatalf("Abrams vs Haze não devia ser favorável, veio %q", rev.Tone)
	}

	// Mirage tem sustain nos escaravelhos, mas perde para Haze no confronto.
	mi, _ := ds.Hero("mirage")
	m := c.Advice(haze, mi)
	if m.Tone != "good" {
		t.Fatalf("Haze vs Mirage devia ser favorável, veio %q", m.Tone)
	}
	foundDispel := false
	for _, it := range m.Items {
		if it.Name == "Dispel Magic" {
			foundDispel = true
		}
	}
	if !foundDispel {
		t.Fatalf("Haze vs Mirage devia recomendar Dispel Magic: %v", m.Items)
	}
}

func TestItensOrdenadosPorTier(t *testing.T) {
	ds := loadDataset(t)
	c := coach.New(ds)
	me, _ := ds.Hero("haze")
	enemy, _ := ds.Hero("abrams")
	a := c.Advice(me, enemy)

	last := 0
	for _, it := range a.Items {
		if it.Tier == 0 {
			continue
		}
		if it.Tier < last {
			t.Fatalf("itens fora de ordem de tier: %v", a.Items)
		}
		last = it.Tier
	}
}

func TestItensDeCounter(t *testing.T) {
	ds := loadDataset(t)
	c := coach.New(ds)
	must := func(slug string) *coach.Hero {
		h, ok := ds.Hero(slug)
		if !ok {
			t.Fatalf("herói %q não existe", slug)
		}
		return h
	}
	hasItem := func(list []coach.ItemPick, name string) bool {
		for _, it := range list {
			if it.Name == name {
				return true
			}
		}
		return false
	}
	haze, abrams, mirage, vindicta := must("haze"), must("abrams"), must("mirage"), must("vindicta")

	if a := c.Advice(haze, abrams); !hasItem(a.Items, "Healbane") || !hasItem(a.Items, "Armor Piercer") {
		t.Fatalf("Haze vs Abrams devia ter anti-cura e anti-tanque: %v", a.Items)
	}
	if a := c.Advice(haze, mirage); !hasItem(a.Items, "Dispel Magic") {
		t.Fatalf("Haze vs Mirage devia ter Dispel Magic: %v", a.Items)
	}
	if a := c.Advice(haze, vindicta); !hasItem(a.Items, "Cheat Death") {
		t.Fatalf("Haze vs Vindicta devia ter Cheat Death: %v", a.Items)
	}

	infernus := must("infernus")
	if a := c.Advice(haze, infernus); strings.Contains(strings.Join(a.Threats, " "), "se cura") {
		t.Fatalf("Infernus não tem cura inata; ameaça não devia dizer 'se cura': %v", a.Threats)
	}
}

func TestTimeBasico(t *testing.T) {
	ds := loadDataset(t)
	c := coach.New(ds)
	pick := func(slugs ...string) []coach.Hero {
		out := make([]coach.Hero, 0, len(slugs))
		for _, s := range slugs {
			h, ok := ds.Hero(s)
			if !ok {
				t.Fatalf("herói %q não existe", s)
			}
			out = append(out, *h)
		}
		return out
	}
	you := pick("abrams", "haze", "kelvin")
	enemy := pick("seven", "vindicta", "bebop")
	a := c.Team(you, enemy)

	if a.YourComp.Heroes != 3 || a.EnemyComp.Heroes != 3 {
		t.Fatalf("contagem de heróis errada")
	}
	if a.YourComp.Frontline != 2 {
		t.Fatalf("frontline: esperava 2 (Abrams + Kelvin), veio %d", a.YourComp.Frontline)
	}
	if a.YourComp.Heal != 1 {
		t.Fatalf("cura: esperava 1 (Kelvin), veio %d", a.YourComp.Heal)
	}
	if len(a.Plan) == 0 || len(a.Problems) == 0 || len(a.Advantages) == 0 {
		t.Fatal("seções vazias")
	}
	if a.Score < -6 || a.Score > 6 {
		t.Fatalf("score fora da faixa: %d", a.Score)
	}
	if a.Gold == "" {
		t.Fatal("regra de ouro vazia")
	}
}

func TestTimeSemFrontline(t *testing.T) {
	ds := loadDataset(t)
	c := coach.New(ds)
	pick := func(slugs ...string) []coach.Hero {
		var out []coach.Hero
		for _, s := range slugs {
			h, _ := ds.Hero(s)
			out = append(out, *h)
		}
		return out
	}
	a := c.Team(pick("haze", "vindicta", "grey-talon"), pick("abrams", "mo-and-krill", "warden"))
	joined := strings.Join(a.Problems, " ")
	if !strings.Contains(joined, "frontline") {
		t.Fatalf("devia avisar da falta de frontline: %v", a.Problems)
	}
	if a.Score >= 2 {
		t.Fatalf("time sem front vs 3 front não devia ser favorável: %d", a.Score)
	}
}

func TestResolveNomes(t *testing.T) {
	ds := loadDataset(t)
	cases := map[string]string{
		"Haze":          "haze",
		"haze":          "haze",
		"Mo & Krill":    "mo-and-krill",
		"mo and krill":  "mo-and-krill",
		"Lady Geist":    "lady-geist",
		"The Doorman":   "the-doorman",
		"doorman":       "the-doorman",
		"Grey Talon":    "grey-talon",
		"nurse harrow":  "nurse-harrow",
		"Deadman Danny": "deadman-danny",
	}
	for input, want := range cases {
		h, ok := ds.Resolve(input)
		if !ok || h.Slug != want {
			t.Errorf("Resolve(%q) = %v, %v; esperava %q", input, h, ok, want)
		}
	}
	if _, ok := ds.Resolve("herói-que-não-existe"); ok {
		t.Error("Resolve aceitou herói inexistente")
	}
}
