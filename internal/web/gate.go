package web

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const accessCookie = "dc_access"

// Gate protege o site com uma chave compartilhada. A primeira visita com
// ?k=CHAVE grava um cookie e redireciona para a URL limpa. Sem cookie/chave,
// responde 404 (não revela que o app existe).
func Gate(next http.Handler, key string) http.Handler {
	if strings.TrimSpace(key) == "" {
		return next
	}
	want := []byte(key)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if c, err := r.Cookie(accessCookie); err == nil &&
			subtle.ConstantTimeCompare([]byte(c.Value), want) == 1 {
			next.ServeHTTP(w, r)
			return
		}
		if q := r.URL.Query().Get("k"); q != "" &&
			subtle.ConstantTimeCompare([]byte(q), want) == 1 {
			http.SetCookie(w, &http.Cookie{
				Name:     accessCookie,
				Value:    key,
				Path:     "/",
				MaxAge:   int((30 * 24 * time.Hour).Seconds()),
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
			})
			clean := url.Values{}
			for k, v := range r.URL.Query() {
				if k != "k" {
					clean[k] = v
				}
			}
			target := r.URL.Path
			if enc := clean.Encode(); enc != "" {
				target += "?" + enc
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})
}

// NoIndex impede que o site protegido seja indexado por buscadores.
func NoIndex(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
		next.ServeHTTP(w, r)
	})
}
