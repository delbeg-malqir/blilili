package web_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deadlockcoach/internal/coach"
	"deadlockcoach/internal/data"
	"deadlockcoach/internal/web"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	raw, err := data.Read("heroes.json")
	if err != nil {
		t.Fatalf("ler dados: %v", err)
	}
	ds, err := coach.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if itemsRaw, readErr := data.Read("items.json"); readErr == nil {
		if err := ds.LoadItems(itemsRaw); err != nil {
			t.Fatalf("itens: %v", err)
		}
	}
	srv, err := web.New(coach.New(ds), web.Options{})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func getJSON(t *testing.T, url string, out any) int {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatalf("decodificar %s: %v", url, err)
		}
	}
	return res.StatusCode
}

func TestPaginaCarrega(t *testing.T) {
	ts := newTestServer(t)
	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	html := string(body)
	if !strings.Contains(html, `id="root"`) || !strings.Contains(html, "Deadlock Coach") {
		t.Fatalf("html inesperado: %q", html)
	}
}

func TestAPIHerois(t *testing.T) {
	ts := newTestServer(t)
	var payload struct {
		Version string       `json:"version"`
		Heroes  []coach.Hero `json:"heroes"`
	}
	if code := getJSON(t, ts.URL+"/api/heroes", &payload); code != 200 {
		t.Fatalf("status %d", code)
	}
	if len(payload.Heroes) != 44 {
		t.Fatalf("esperava 44 heróis, veio %d", len(payload.Heroes))
	}
}

func TestAPICoach(t *testing.T) {
	ts := newTestServer(t)
	var a coach.Advice
	if code := getJSON(t, ts.URL+"/api/coach?hero=haze&vs=abrams", &a); code != 200 {
		t.Fatalf("status %d", code)
	}
	if a.Hero.Slug != "haze" || a.Enemy.Slug != "abrams" {
		t.Fatalf("confronto errado: %s vs %s", a.Hero.Slug, a.Enemy.Slug)
	}
	if a.Verdict == "" || len(a.Lane) == 0 {
		t.Fatal("resposta incompleta")
	}
}

func TestAPITeam(t *testing.T) {
	ts := newTestServer(t)
	var a coach.TeamAdvice
	url := ts.URL + "/api/team?you=haze,bebop,abrams&vs=seven,vindicta,kelvin"
	if code := getJSON(t, url, &a); code != 200 {
		t.Fatalf("status %d", code)
	}
	if len(a.You) != 3 || len(a.Enemy) != 3 {
		t.Fatalf("times errados: %d vs %d", len(a.You), len(a.Enemy))
	}
	if a.YourComp.Frontline != 1 {
		t.Fatalf("frontline esperada 1, veio %d", a.YourComp.Frontline)
	}
	if len(a.Plan) == 0 || a.Gold == "" || len(a.Advantages) == 0 {
		t.Fatal("análise de time incompleta")
	}
	if len(a.Items) > 5 {
		t.Fatalf("itens demais: %d", len(a.Items))
	}
}

func TestAPITeamErros(t *testing.T) {
	ts := newTestServer(t)
	cases := []string{
		ts.URL + "/api/team?you=haze",
		ts.URL + "/api/team?you=haze,haze&vs=abrams",
		ts.URL + "/api/team?you=nao-existe&vs=abrams",
	}
	for _, url := range cases {
		var payload map[string]string
		if code := getJSON(t, url, &payload); code < 400 {
			t.Errorf("%s devia falhar, veio %d", url, code)
		}
	}
}

func TestAPIItens(t *testing.T) {
	ts := newTestServer(t)
	var payload struct {
		Items []coach.Item `json:"items"`
	}
	if code := getJSON(t, ts.URL+"/api/items", &payload); code != 200 {
		t.Fatalf("status %d", code)
	}
	if len(payload.Items) < 100 {
		t.Fatalf("catálogo pequeno demais: %d", len(payload.Items))
	}
	for _, it := range payload.Items {
		if it.Slug == "" || it.Tier < 1 || it.Tier > 4 {
			t.Fatalf("item inválido: %+v", it)
		}
	}
}

func TestAPIExtras(t *testing.T) {
	ts := newTestServer(t)

	var meta struct {
		Heroes map[string]struct {
			Stats     []map[string]string `json:"stats"`
			Abilities []map[string]string `json:"abilities"`
		} `json:"heroes"`
	}
	if code := getJSON(t, ts.URL+"/api/meta", &meta); code != 200 {
		t.Fatalf("meta status %d", code)
	}
	if len(meta.Heroes) != 44 {
		t.Fatalf("meta: esperava 44 heróis, veio %d", len(meta.Heroes))
	}
	if len(meta.Heroes["haze"].Abilities) != 4 {
		t.Fatalf("haze: esperava 4 habilidades")
	}

	var builds struct {
		Builds map[string][]struct {
			Name   string `json:"name"`
			Groups []struct {
				Items []string `json:"items"`
			} `json:"groups"`
		} `json:"builds"`
	}
	if code := getJSON(t, ts.URL+"/api/builds", &builds); code != 200 {
		t.Fatalf("builds status %d", code)
	}
	if len(builds.Builds) != 44 {
		t.Fatalf("builds: esperava 44 heróis, veio %d", len(builds.Builds))
	}
	if len(builds.Builds["haze"]) == 0 || len(builds.Builds["haze"][0].Groups) == 0 {
		t.Fatal("builds de haze vazias")
	}
}

func TestAPIErros(t *testing.T) {
	ts := newTestServer(t)
	cases := []string{
		ts.URL + "/api/coach?vs=abrams",
		ts.URL + "/api/coach?hero=haze",
		ts.URL + "/api/coach?hero=haze&vs=haze",
		ts.URL + "/api/coach?hero=nao-existe&vs=abrams",
	}
	for _, url := range cases {
		var payload map[string]string
		if code := getJSON(t, url, &payload); code < 400 {
			t.Errorf("%s devia falhar, veio %d", url, code)
		}
		if payload["error"] == "" {
			t.Errorf("%s sem mensagem de erro", url)
		}
	}
}
