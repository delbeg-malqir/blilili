// deadlock-coach é um treinador de Deadlock que roda local ou como serviço web.
//
// Uso local:
//
//	go run .                          # app em http://127.0.0.1:8787
//	go run . -hero haze -vs abrams    # conselho no terminal
//	go run . -list                    # elenco e roles
//
// Deploy: veja DEPLOY.md (Docker, Render, Fly, VPS).
package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"text/tabwriter"
	"time"

	"deadlockcoach/internal/coach"
	"deadlockcoach/internal/data"
	"deadlockcoach/internal/web"
)

// buildVersion é sobrescrita no build: -X main.buildVersion=0.2.0
var buildVersion = "dev"

type dataFile struct {
	Name     string `json:"name"`
	Source   string `json:"source"`
	Size     int64  `json:"size"`
	Modified string `json:"modified,omitempty"`
}

type syncStatus struct {
	OK        bool    `json:"ok"`
	UpdatedAt string  `json:"updated_at"`
	DurationS float64 `json:"duration_s"`
	Counts    struct {
		Items  int `json:"items"`
		Heroes int `json:"heroes"`
		Builds int `json:"builds"`
	} `json:"counts"`
	Message string `json:"message"`
}

type app struct {
	ds        *coach.Dataset
	coach     *coach.Coach
	meta      []byte
	builds    []byte
	matchups  []byte
	files     []dataFile
	dataDir   string
	artMode   string
	started   time.Time
	reqs      atomic.Int64
	metricsMu sync.Mutex
	metrics   map[string]*endpointMetric

	metaCount   int
	buildsCount int
	buildInfo   string
}

func main() {
	var (
		heroFlag  = flag.String("hero", "", "seu herói (slug ou nome)")
		vsFlag    = flag.String("vs", "", "herói inimigo (slug ou nome)")
		host      = flag.String("host", env("HOST", "127.0.0.1"), "endereço de escuta")
		port      = flag.String("port", env("PORT", "8787"), "porta")
		addr      = flag.String("addr", env("ADDR", ""), "endereço completo (ex.: :8080); vence host/port")
		dataDir   = flag.String("data", env("DATA_DIR", ""), "pasta de dados (fallback: embutidos)")
		artMode   = flag.String("art", env("ART_MODE", "full"), "arte: full ou placeholder")
		listFlag  = flag.Bool("list", false, "lista todos os heróis com role")
		jsonFlag  = flag.Bool("json", false, "imprime o conselho em JSON")
		openFlag  = flag.Bool("open", false, "abre o navegador ao subir o servidor")
		noColor   = flag.Bool("no-color", false, "desliga as cores no terminal")
		showPatch = flag.Bool("version", false, "mostra a versão do app e dos dados")
	)
	flag.Usage = usage
	flag.Parse()

	a, err := loadApp(*dataDir, *artMode)
	if err != nil {
		fatal("não consegui carregar os dados: %v", err)
	}

	switch {
	case *showPatch:
		fmt.Printf("app %s · dados %s (patch %s) · %d heróis · %d itens\n",
			buildVersion, a.ds.Version, a.ds.Patch, len(a.ds.All()), len(a.ds.Items))
	case *listFlag:
		printList(a.ds)
	case *heroFlag != "" && *vsFlag != "":
		me, ok := a.ds.Resolve(*heroFlag)
		if !ok {
			fatal("herói desconhecido: %q\nveja os slugs com: go run . -list", *heroFlag)
		}
		enemy, ok := a.ds.Resolve(*vsFlag)
		if !ok {
			fatal("herói desconhecido: %q\nveja os slugs com: go run . -list", *vsFlag)
		}
		if me.Slug == enemy.Slug {
			fatal("escolha dois heróis diferentes")
		}
		advice := a.coach.Advice(me, enemy)
		if *jsonFlag {
			enc := json.NewEncoder(os.Stdout)
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			if err := enc.Encode(advice); err != nil {
				fatal("%v", err)
			}
			return
		}
		printAdvice(os.Stdout, advice, !*noColor && isTTY(os.Stdout))
	case *heroFlag != "" || *vsFlag != "":
		fatal("passe os dois lados: -hero SEU -vs INIMIGO")
	default:
		serve(a, resolveAddr(*addr, *host, *port), *openFlag)
	}
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func resolveAddr(addr, host, port string) string {
	if strings.TrimSpace(addr) != "" {
		return addr
	}
	if strings.TrimSpace(host) == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

func usage() {
	fmt.Fprint(flag.CommandLine.Output(), `deadlock-coach — treinador de Deadlock (CLI + web)

  go run .                            sobe o app em http://127.0.0.1:8787
  go run . -hero haze -vs abrams      conselho no terminal
  go run . -list                      elenco e roles
  go run . -version                   versão do app e dados

flags:
`)
	flag.PrintDefaults()
	fmt.Fprint(flag.CommandLine.Output(), `
ambiente (deploy):
  ADDR         endereço completo, ex.: :8080 (vence HOST/PORT)
  HOST/PORT    padrão 127.0.0.1:8787
  DATA_DIR     pasta com heroes/items/hero_meta/builds (fallback: embutidos)
  ART_MODE     full | placeholder (placeholder não serve arte da Valve)
  ADMIN_TOKEN  libera /admin e /api/admin/stats fora do localhost
  ACCESS_KEY   protege o site inteiro; compartilhe https://.../?k=CHAVE

atualizar dados:
  python3 scripts/sync-game-data.py   (snapshot da API pública)
  docker compose run --rm sync
`)
}

/* ---------------- carregamento de dados ---------------- */

func readData(dir, name string) ([]byte, dataFile) {
	f := dataFile{Name: name, Source: "embutido"}
	if dir != "" {
		p := filepath.Join(dir, name)
		if raw, err := os.ReadFile(p); err == nil {
			if st, err := os.Stat(p); err == nil {
				f.Size = st.Size()
				f.Modified = st.ModTime().Format("2006-01-02 15:04")
			}
			f.Source = "volume"
			return raw, f
		}
	}
	raw, err := data.Read(name)
	if err == nil {
		f.Size = int64(len(raw))
	}
	return raw, f
}

func loadApp(dir, artMode string) (*app, error) {
	heroesRaw, heroesFile := readData(dir, "heroes.json")
	itemsRaw, itemsFile := readData(dir, "items.json")
	meta, metaFile := readData(dir, "hero_meta.json")
	builds, buildsFile := readData(dir, "builds.json")
	matchups, matchupsFile := readData(dir, "matchups.json")

	ds, err := coach.Parse(heroesRaw)
	if err != nil {
		return nil, fmt.Errorf("heroes.json: %w", err)
	}
	if len(itemsRaw) > 0 {
		if err := ds.LoadItems(itemsRaw); err != nil {
			return nil, err
		}
	}
	if artMode != "placeholder" {
		artMode = "full"
	}
	a := &app{
		ds:       ds,
		coach:    coach.New(ds),
		meta:     meta,
		builds:   builds,
		matchups: matchups,
		files:    []dataFile{heroesFile, itemsFile, metaFile, buildsFile, matchupsFile},
		dataDir:  dir,
		artMode:  artMode,
		started:  time.Now(),
		metrics:  make(map[string]*endpointMetric),
	}
	a.metaCount = countRoot(meta, "heroes")
	a.buildsCount = countBuilds(builds)
	a.buildInfo = buildString()
	return a, nil
}

func countRoot(raw []byte, key string) int {
	var payload map[string]json.RawMessage
	if json.Unmarshal(raw, &payload) != nil {
		return 0
	}
	var items map[string]json.RawMessage
	if json.Unmarshal(payload[key], &items) != nil {
		return 0
	}
	return len(items)
}

func countBuilds(raw []byte) int {
	var payload struct {
		Builds map[string][]json.RawMessage `json:"builds"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return 0
	}
	total := 0
	for _, list := range payload.Builds {
		total += len(list)
	}
	return total
}

func buildString() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return buildVersion
	}
	rev, when := "", ""
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.time":
			when = s.Value
		}
	}
	if rev != "" {
		if len(rev) > 7 {
			rev = rev[:7]
		}
		if when != "" {
			return fmt.Sprintf("%s · %s · %s", buildVersion, rev, when)
		}
		return fmt.Sprintf("%s · %s", buildVersion, rev)
	}
	return buildVersion
}

/* ---------------- servidor ---------------- */

func serve(a *app, addr string, open bool) {
	ws, err := web.New(a.coach, web.Options{
		Meta: a.meta, Builds: a.builds, Matchups: a.matchups, ArtMode: a.artMode, Version: buildVersion,
	})
	if err != nil {
		fatal("não consegui montar o servidor: %v", err)
	}

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "app": buildVersion, "data": a.ds.Version, "patch": a.ds.Patch,
		})
	})
	root.HandleFunc("GET /api/admin/stats", a.handleStats)
	root.HandleFunc("GET /api/admin/dependencies", a.handleDependencies)
	root.Handle("/", ws.Handler())

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fatal("endereço %s indisponível (%v). Tente: -port 9090", addr, err)
	}

	display := ln.Addr().String()
	host, _, _ := net.SplitHostPort(display)
	if host == "0.0.0.0" || host == "::" || host == "" {
		display = "127.0.0.1:" + strconvPort(display)
	}
	url := "http://" + display

	fmt.Printf("\n  DEADLOCK COACH %s\n", buildVersion)
	fmt.Printf("  rodando em %s\n", url)
	fmt.Printf("  dados: %s · %s (%s)\n", a.ds.Version, a.ds.Patch, sourceLabel(a.files))
	fmt.Printf("  arte: %s · admin: /admin (%s)\n", a.artMode, adminState())
	if os.Getenv("ACCESS_KEY") != "" {
		fmt.Printf("  acesso: protegido por ACCESS_KEY (?k=...)\n")
	}
	fmt.Printf("  Ctrl+C para parar\n\n")

	if open {
		openBrowser(url)
	}

	handler := web.NoIndex(a.withMetrics(web.Gate(root, os.Getenv("ACCESS_KEY"))))
	hs := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hs.Shutdown(ctx)
	}()
	if err := hs.Serve(ln); err != nil && err != http.ErrServerClosed {
		fatal("%v", err)
	}
}

func strconvPort(addr string) string {
	if _, port, err := net.SplitHostPort(addr); err == nil {
		return port
	}
	return "8787"
}

func sourceLabel(files []dataFile) string {
	for _, f := range files {
		if f.Source == "volume" {
			return "volume"
		}
	}
	return "embutidos"
}

func adminState() string {
	if os.Getenv("ADMIN_TOKEN") != "" {
		return "token configurado"
	}
	return "só localhost"
}

func (a *app) handleStats(w http.ResponseWriter, r *http.Request) {
	if !adminAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "não autorizado"})
		return
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	var sync *syncStatus
	if a.dataDir != "" {
		if raw, err := os.ReadFile(filepath.Join(a.dataDir, "sync-status.json")); err == nil {
			var s syncStatus
			if json.Unmarshal(raw, &s) == nil {
				sync = &s
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"app_version":     buildVersion,
		"build":           a.buildInfo,
		"data_version":    a.ds.Version,
		"patch":           a.ds.Patch,
		"uptime_seconds":  int64(time.Since(a.started).Seconds()),
		"go_version":      runtime.Version(),
		"goroutines":      runtime.NumGoroutine(),
		"memory_mb":       float64(mem.Alloc) / 1024 / 1024,
		"requests":        a.reqs.Load(),
		"art_mode":        a.artMode,
		"admin_token_set": os.Getenv("ADMIN_TOKEN") != "",
		"files":           a.files,
		"sync":            sync,
		"endpoints":       a.endpointStats(),
		"dependencies":    dependencySummaries(),
		"runtime_deps":    0,
		"counts": map[string]int{
			"heroes": len(a.ds.All()),
			"items":  len(a.ds.Items),
			"builds": a.buildsCount,
			"meta":   a.metaCount,
		},
	})
}

func adminAuthorized(r *http.Request) bool {
	token := os.Getenv("ADMIN_TOKEN")
	if token == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return false
		}
		ip := net.ParseIP(host)
		return ip != nil && ip.IsLoopback()
	}
	provided := r.Header.Get("X-Admin-Token")
	if provided == "" {
		provided = r.URL.Query().Get("token")
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(token)) == 1
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

/* ---------------- utilidades ---------------- */

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+format+"\n", args...)
	os.Exit(1)
}

func printList(ds *coach.Dataset) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "SLUG\tHERÓI\tROLE\tDIFICULDADE\tDANO\tALCANCE")
	for _, h := range ds.All() {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", h.Slug, h.Name, h.Role, h.Difficulty, h.Damage, h.Range)
	}
	_ = tw.Flush()
	fmt.Printf("\n%d heróis · dados %s (patch %s)\n", len(ds.All()), ds.Version, ds.Patch)
}

type palette struct{ on bool }

func (p palette) wrap(code, s string) string {
	if !p.on {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
func (p palette) bold(s string) string  { return p.wrap("1", s) }
func (p palette) dim(s string) string   { return p.wrap("2", s) }
func (p palette) amber(s string) string { return p.wrap("38;5;214", s) }
func (p palette) green(s string) string { return p.wrap("38;5;114", s) }
func (p palette) red(s string) string   { return p.wrap("38;5;203", s) }
func (p palette) cyan(s string) string  { return p.wrap("38;5;80", s) }

func printAdvice(w io.Writer, a coach.Advice, color bool) {
	p := palette{on: color}
	line := strings.Repeat("─", 62)

	fmt.Fprintf(w, "\n  %s  %s  %s\n", p.bold(a.Hero.Name), p.dim("vs"), p.bold(a.Enemy.Name))
	fmt.Fprintln(w, p.dim(line))
	fmt.Fprintf(w, "  %-10s %s\n", "Seu:", a.Hero.Role+" · "+a.Hero.Damage+" · alcance "+a.Hero.Range)
	fmt.Fprintf(w, "  %-10s %s\n", "Dele:", a.Enemy.Role+" · "+a.Enemy.Damage+" · alcance "+a.Enemy.Range)

	verdict := a.Verdict
	switch a.Tone {
	case "good":
		verdict = p.green(verdict)
	case "bad":
		verdict = p.red(verdict)
	default:
		verdict = p.amber(verdict)
	}
	fmt.Fprintf(w, "  %-10s %s (%+d)\n", "Veredito:", verdict, a.Score)
	fmt.Fprintln(w, p.dim(line))
	fmt.Fprintln(w, wrapLines(a.Summary, 78, "  ", "  "))
	fmt.Fprintln(w)

	section(w, p, "PLANO DE LANE", numbered(a.Lane))
	section(w, p, "AMEAÇAS", bullets(a.Threats))
	section(w, p, "COMO MATAR", bullets(a.KillPlan))

	fmt.Fprintln(w, p.amber("  ITENS PRA ESSA LANE"))
	for _, it := range a.Items {
		star := " "
		if it.Essential {
			star = p.red("★")
		}
		name := it.Name
		if it.Tier > 0 {
			name = fmt.Sprintf("%s (T%d)", it.Name, it.Tier)
		}
		fmt.Fprintf(w, "  %s %-22s %s\n", star, p.bold(name), p.dim(it.Why))
	}
	if len(a.Items) == 0 {
		fmt.Fprintln(w, p.dim("  nada específico: siga sua build base."))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.amber("  PRIORIDADE DE HABILIDADE"))
	fmt.Fprintln(w, wrapLines(a.Hero.Ability, 74, "  ", "  "))
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.amber("  BUILD BASE"))
	fmt.Fprintf(w, "  %s %s\n", p.dim("cedo:"), strings.Join(a.Build.Early, " · "))
	fmt.Fprintf(w, "  %s %s\n", p.dim("core:"), strings.Join(a.Build.Core, " · "))
	fmt.Fprintf(w, "  %s %s\n", p.dim("late:"), strings.Join(a.Build.Late, " · "))
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.amber("  PICOS DE PODER"))
	for _, s := range a.Spikes {
		fmt.Fprintln(w, wrapLines(s, 76, "  · ", "    "))
	}
	if a.Note != "" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "  "+p.cyan("NOTA DO CONFRONTO"))
		fmt.Fprintln(w, wrapLines(a.Note, 74, "  ", "  "))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  "+p.amber("REGRA DE OURO"))
	fmt.Fprintln(w, wrapLines(a.Hero.Tip, 74, "  ", "  "))
	fmt.Fprintln(w)
}

func section(w io.Writer, p palette, title string, lines []string) {
	fmt.Fprintln(w, p.amber("  "+title))
	for _, l := range lines {
		fmt.Fprintln(w, wrapLines(l, 74, "  ", "  "))
	}
	fmt.Fprintln(w)
}

func numbered(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = fmt.Sprintf("%d. %s", i+1, l)
	}
	return out
}

func bullets(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = "· " + l
	}
	return out
}

// wrapLines quebra o texto e prefixa a primeira linha e as continuações.
func wrapLines(s string, width int, first, cont string) string {
	wrapped := wrapText(s, width-len(first))
	lines := strings.Split(wrapped, "\n")
	var b strings.Builder
	for i, ln := range lines {
		if i == 0 {
			b.WriteString(first)
		} else {
			b.WriteString("\n")
			b.WriteString(cont)
		}
		b.WriteString(ln)
	}
	return b.String()
}

// wrapText quebra texto em ~width colunas sem cortar palavras.
func wrapText(s string, width int) string {
	if width <= 0 {
		return s
	}
	words := strings.Fields(s)
	var out strings.Builder
	col := 0
	for i, word := range words {
		if col > 0 && col+1+len(word) > width {
			out.WriteString("\n")
			col = 0
		} else if i > 0 {
			out.WriteString(" ")
			col++
		}
		out.WriteString(word)
		col += len(word)
	}
	return out.String()
}
