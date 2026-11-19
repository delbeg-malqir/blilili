// Package web expõe o app: página, API, assets e painel administrativo.
package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"strings"

	"deadlockcoach/internal/coach"
	"deadlockcoach/internal/data"
)

//go:embed static
var staticFS embed.FS

// Options configura o servidor.
type Options struct {
	Meta     []byte // hero_meta.json (fallback: embutido)
	Builds   []byte // builds.json (fallback: embutido)
	Matchups []byte // matchups.json (fallback: embutido)
	ArtMode  string // "full" (padrão) ou "placeholder"
	Version  string // versão do app, mostrada no /api/health
}

// Server é o servidor HTTP.
type Server struct {
	coach    *coach.Coach
	mux      *http.ServeMux
	index    []byte
	admin    []byte
	sw       []byte
	static   fs.FS
	meta     []byte
	builds   []byte
	matchups []byte
	artMode  string
	version  string
}

// New monta as rotas.
func New(c *coach.Coach, opts Options) (*Server, error) {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil, err
	}
	adminHTML, err := fs.ReadFile(sub, "admin.html")
	if err != nil {
		return nil, err
	}
	sw, err := fs.ReadFile(sub, "sw.js")
	if err != nil {
		return nil, err
	}
	meta := opts.Meta
	if len(meta) == 0 {
		meta, _ = data.Read("hero_meta.json")
	}
	builds := opts.Builds
	if len(builds) == 0 {
		builds, _ = data.Read("builds.json")
	}
	matchups := opts.Matchups
	if len(matchups) == 0 {
		matchups, _ = data.Read("matchups.json")
	}
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
	artMode := strings.ToLower(strings.TrimSpace(opts.ArtMode))
	if artMode != "placeholder" {
		artMode = "full"
	}
	s := &Server{
		coach: c, mux: http.NewServeMux(), index: index, admin: adminHTML, sw: sw,
		static: sub, meta: meta, builds: builds, matchups: matchups, artMode: artMode, version: opts.Version,
	}

	s.mux.HandleFunc("GET /api/heroes", s.handleHeroes)
	s.mux.HandleFunc("GET /api/coach", s.handleCoach)
	s.mux.HandleFunc("GET /api/team", s.handleTeam)
	s.mux.HandleFunc("GET /api/items", s.handleItems)
	s.mux.HandleFunc("GET /api/meta", s.handleMeta)
	s.mux.HandleFunc("GET /api/builds", s.handleBuilds)
	s.mux.HandleFunc("GET /api/matchups", s.handleMatchups)
	s.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "version": c.Dataset().Version, "app": s.version,
		})
	})
	s.mux.HandleFunc("GET /admin", s.handleAdmin)
	s.mux.HandleFunc("GET /sw.js", s.handleSW)
	s.mux.Handle("GET /static/", http.HandlerFunc(s.handleStatic))
	s.mux.HandleFunc("GET /", s.handleIndex)
	return s, nil
}

// Handler devolve o handler HTTP.
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(s.index)
}

func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(s.admin)
}

func (s *Server) handleSW(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Service-Worker-Allowed", "/")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(s.sw)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if s.artMode == "placeholder" && isArtPath(r.URL.Path) {
		writePlaceholder(w, r.URL.Path)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/static/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=604800, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	http.StripPrefix("/static/", http.FileServer(http.FS(s.static))).ServeHTTP(w, r)
}

type heroesResponse struct {
	Version string       `json:"version"`
	Patch   string       `json:"patch"`
	Heroes  []coach.Hero `json:"heroes"`
}

func (s *Server) handleHeroes(w http.ResponseWriter, r *http.Request) {
	ds := s.coach.Dataset()
	writeJSON(w, http.StatusOK, heroesResponse{Version: ds.Version, Patch: ds.Patch, Heroes: ds.All()})
}

func (s *Server) handleCoach(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	heroQ := strings.TrimSpace(q.Get("hero"))
	vsQ := strings.TrimSpace(q.Get("vs"))
	if heroQ == "" || vsQ == "" {
		writeErr(w, http.StatusBadRequest, "informe ?hero= e ?vs=")
		return
	}
	me, ok := s.coach.Dataset().Resolve(heroQ)
	if !ok {
		writeErr(w, http.StatusNotFound, "herói desconhecido: "+heroQ)
		return
	}
	enemy, ok := s.coach.Dataset().Resolve(vsQ)
	if !ok {
		writeErr(w, http.StatusNotFound, "herói desconhecido: "+vsQ)
		return
	}
	if me.Slug == enemy.Slug {
		writeErr(w, http.StatusBadRequest, "escolha dois heróis diferentes")
		return
	}
	writeJSON(w, http.StatusOK, s.coach.Advice(me, enemy))
}

type itemsResponse struct {
	Items []coach.Item `json:"items"`
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	s.writeRawJSON(w, s.meta, `{"heroes":{}}`)
}

func (s *Server) handleBuilds(w http.ResponseWriter, r *http.Request) {
	s.writeRawJSON(w, s.builds, `{"builds":{}}`)
}

func (s *Server) handleMatchups(w http.ResponseWriter, r *http.Request) {
	s.writeRawJSON(w, s.matchups, `{"matchups":{}}`)
}

func (s *Server) writeRawJSON(w http.ResponseWriter, raw []byte, fallback string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if len(raw) == 0 {
		raw = []byte(fallback)
	}
	w.Write(raw)
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, itemsResponse{Items: s.coach.Dataset().Items})
}

func (s *Server) handleTeam(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	youSlugs := parseSlugs(q.Get("you"))
	vsSlugs := parseSlugs(q.Get("vs"))
	if len(youSlugs) == 0 || len(vsSlugs) == 0 {
		writeErr(w, http.StatusBadRequest, "informe ?you=heroi1,heroi2 e ?vs=heroi1,heroi2")
		return
	}
	if len(youSlugs) > 6 || len(vsSlugs) > 6 {
		writeErr(w, http.StatusBadRequest, "máximo de 6 heróis por time")
		return
	}
	you, err := s.resolveTeam(youSlugs)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	enemy, err := s.resolveTeam(vsSlugs)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.coach.Team(you, enemy))
}

func (s *Server) resolveTeam(slugs []string) ([]coach.Hero, error) {
	out := make([]coach.Hero, 0, len(slugs))
	seen := map[string]bool{}
	for _, slug := range slugs {
		h, ok := s.coach.Dataset().Resolve(slug)
		if !ok {
			return nil, fmt.Errorf("herói desconhecido: %s", slug)
		}
		if seen[h.Slug] {
			return nil, fmt.Errorf("herói repetido no time: %s", h.Name)
		}
		seen[h.Slug] = true
		out = append(out, *h)
	}
	return out, nil
}

func parseSlugs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---- modo placeholder (deploy público sem arte da Valve) ----

func isArtPath(p string) bool {
	return strings.HasPrefix(p, "/static/assets/heroes/") ||
		strings.HasPrefix(p, "/static/assets/items/") ||
		strings.HasPrefix(p, "/static/assets/abilities/")
}

func writePlaceholder(w http.ResponseWriter, p string) {
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=604800")
	w.Write(placeholderSVG(p))
}

func placeholderSVG(p string) []byte {
	kind := "item"
	switch {
	case strings.Contains(p, "/heroes/"):
		kind = "hero"
	case strings.Contains(p, "/abilities/"):
		kind = "ability"
	}
	base := p[strings.LastIndex(p, "/")+1:]
	base = strings.TrimSuffix(base, ".webp")
	base = strings.TrimSuffix(base, ".png")
	base = strings.TrimSuffix(base, "-render")
	name := strings.ReplaceAll(base, "-", " ")
	if kind == "ability" {
		if i := strings.LastIndex(name, " "); i > 0 {
			name = name[:i]
		}
	}
	label := strings.ToUpper(name)
	initials := initialsOf(name)
	color := paletteColor(name)
	esc := html.EscapeString

	if kind == "hero" {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 210 280" role="img" aria-label="%s">
<defs><linearGradient id="g" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1a202b"/><stop offset=".55" stop-color="#11151c"/><stop offset="1" stop-color="#090c11"/></linearGradient></defs>
<rect width="210" height="280" fill="url(#g)"/>
<rect x="9" y="9" width="192" height="262" fill="none" stroke="%s" stroke-opacity=".45"/>
<path d="M105 44l30 39-30 39-30-39z" fill="none" stroke="%s" stroke-opacity=".7" stroke-width="1.5"/>
<text x="105" y="152" text-anchor="middle" font-family="Georgia,serif" font-size="52" fill="%s">%s</text>
<text x="105" y="243" text-anchor="middle" font-family="Georgia,serif" font-size="11" letter-spacing="2" fill="#8d97ab">%s</text>
</svg>`, esc(label), color, color, color, esc(initials), esc(label)))
	}

	size := 64
	if kind == "item" {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" role="img" aria-label="%s">
<rect x="2" y="2" width="60" height="60" rx="6" fill="#12161e" stroke="%s" stroke-opacity=".7"/>
<path d="M32 14l14 18-14 18-14-18z" fill="none" stroke="%s" stroke-width="1.5"/>
<text x="32" y="39" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="%s">%s</text>
</svg>`, esc(label), color, color, color, esc(initials)))
	}
	_ = size
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" role="img" aria-label="%s">
<circle cx="32" cy="32" r="29" fill="#12161e" stroke="%s" stroke-opacity=".7"/>
<text x="32" y="40" text-anchor="middle" font-family="Georgia,serif" font-size="20" fill="%s">%s</text>
</svg>`, esc(label), color, color, esc(initials)))
}

func initialsOf(name string) string {
	var b strings.Builder
	for _, part := range strings.Fields(name) {
		if part == "" {
			continue
		}
		b.WriteByte(part[0])
		if b.Len() == 2 {
			break
		}
	}
	if b.Len() == 0 {
		return "?"
	}
	return strings.ToUpper(b.String())
}

func paletteColor(name string) string {
	palette := []string{"#f2a94f", "#4fd1c5", "#a97fe0", "#63d68f", "#e8833a", "#7fa6c9"}
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return palette[int(h.Sum32())%len(palette)]
}
