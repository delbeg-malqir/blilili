package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"deadlockcoach/internal/web"
)

func TestGate(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	handler := web.Gate(next, "segredo")

	// sem chave: esconde
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("sem chave: esperava 404, veio %d", rec.Code)
	}

	// chave errada: esconde
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?k=errada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("chave errada: esperava 404, veio %d", rec.Code)
	}

	// chave certa: cookie + redirect limpo
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?k=segredo", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("chave certa: esperava 302, veio %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "dc_access" {
		t.Fatalf("cookie não foi gravado: %v", cookies)
	}

	// com cookie: passa
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "dc_access", Value: "segredo"})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("com cookie: esperava 200, veio %d", rec.Code)
	}

	// healthcheck sempre passa
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz: esperava 200, veio %d", rec.Code)
	}
}

func TestNoIndex(t *testing.T) {
	rec := httptest.NewRecorder()
	web.NoIndex(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rec.Header().Get("X-Robots-Tag"); got == "" {
		t.Fatal("X-Robots-Tag ausente")
	}
}
