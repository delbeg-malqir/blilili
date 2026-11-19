package main

import (
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type endpointMetric struct {
	Requests    int64
	Errors      int64
	TotalMicros int64
}

type upstream struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Kind   string `json:"kind"`
	UsedBy string `json:"used_by"`
	Probe  bool   `json:"probe"`
	Note   string `json:"note,omitempty"`
}

type upstreamResult struct {
	upstream
	Status    string `json:"status"`
	HTTP      int    `json:"http,omitempty"`
	LatencyMS int64  `json:"latency_ms,omitempty"`
	Error     string `json:"error,omitempty"`
}

// upstreams são dependências de build/sync. O runtime não chama nenhuma delas:
// o servidor sempre lê o snapshot embutido (ou o volume de dados).
var upstreams = []upstream{
	{Name: "Deadlock API · itens", URL: "https://api.deadlock-api.com/v1/assets/items", Kind: "api", UsedBy: "catálogo de 156 itens e ícones", Probe: true},
	{Name: "Deadlock API · heróis", URL: "https://api.deadlock-api.com/v1/assets/heroes", Kind: "api", UsedBy: "elenco e fichas", Probe: true},
	{Name: "Deadlock API · counter stats", URL: "https://api.deadlock-api.com/v1/analytics/hero-counter-stats", Kind: "api", UsedBy: "1.892 pares de winrate", Probe: true},
	{Name: "Deadlock API · hero build stats", URL: "https://api.deadlock-api.com/v1/analytics/hero-build-stats/{hero_id}", Kind: "api", UsedBy: "top 3 builds por herói", Probe: false, Note: "chamada por herói no sync"},
	{Name: "Deadlock API · builds", URL: "https://api.deadlock-api.com/v1/builds/{hero_id}/{build_id}", Kind: "api", UsedBy: "detalhe das builds", Probe: false, Note: "chamada por build no sync"},
	{Name: "Deadlock Wiki CDN", URL: "https://cdn.deadlock.wiki/Haze.png", Kind: "assets", UsedBy: "retratos e renders", Probe: true, Note: "exemplo de asset; sync baixa o elenco"},
	{Name: "SteamDB assets", URL: "https://steamdb.com/assets/deadlock/items/weapon/close-quarters.png", Kind: "assets", UsedBy: "ícones de itens", Probe: true, Note: "exemplo de asset; sync baixa por categoria"},
}

func dependencySummaries() []upstream { return upstreams }

func (a *app) withMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.reqs.Add(1)
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		key := metricKey(r.URL.Path)
		a.metricsMu.Lock()
		m := a.metrics[key]
		if m == nil {
			m = &endpointMetric{}
			a.metrics[key] = m
		}
		m.Requests++
		m.TotalMicros += time.Since(start).Microseconds()
		if status >= 400 {
			m.Errors++
		}
		a.metricsMu.Unlock()
	})
}

func metricKey(path string) string {
	switch {
	case strings.HasPrefix(path, "/api/"):
		return path
	case strings.HasPrefix(path, "/static/"):
		return "/static/*"
	case path == "/admin":
		return "/admin"
	case path == "/healthz":
		return "/healthz"
	default:
		return "/ (SPA)"
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (a *app) endpointStats() []map[string]any {
	a.metricsMu.Lock()
	defer a.metricsMu.Unlock()
	type row struct {
		Path     string
		Requests int64
		Errors   int64
		AvgMS    float64
	}
	rows := make([]row, 0, len(a.metrics))
	for path, m := range a.metrics {
		avg := 0.0
		if m.Requests > 0 {
			avg = float64(m.TotalMicros) / float64(m.Requests) / 1000
		}
		rows = append(rows, row{Path: path, Requests: m.Requests, Errors: m.Errors, AvgMS: avg})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Requests > rows[j].Requests })
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"path": r.Path, "requests": r.Requests, "errors": r.Errors, "avg_ms": r.AvgMS,
		})
	}
	return out
}

func (a *app) handleDependencies(w http.ResponseWriter, r *http.Request) {
	if !adminAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "não autorizado"})
		return
	}
	results := make([]upstreamResult, len(upstreams))
	client := &http.Client{Timeout: 5 * time.Second}
	var wg sync.WaitGroup
	for i, dep := range upstreams {
		results[i] = upstreamResult{upstream: dep, Status: "template"}
		if !dep.Probe {
			continue
		}
		wg.Add(1)
		go func(i int, dep upstream) {
			defer wg.Done()
			start := time.Now()
			req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, dep.URL, nil)
			if err != nil {
				results[i].Status = "offline"
				results[i].Error = err.Error()
				return
			}
			req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0")
			resp, err := client.Do(req)
			if err != nil {
				results[i].Status = "offline"
				results[i].Error = err.Error()
				return
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 2048))
			results[i].HTTP = resp.StatusCode
			results[i].LatencyMS = time.Since(start).Milliseconds()
			switch {
			case resp.StatusCode >= 200 && resp.StatusCode < 400:
				results[i].Status = "ok"
			case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound:
				results[i].Status = "http"
			default:
				results[i].Status = "http"
			}
		}(i, dep)
	}
	wg.Wait()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"checked_at": time.Now().UTC().Format(time.RFC3339),
		"runtime":    0,
		"upstreams":  results,
	})
}
