package tenant

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"slices"
	"strings"
)

// Middleware allows configured portal origins to exchange sessions and sign out.
func Middleware(next http.Handler, publicOrigin string, portalOrigins ...string) http.Handler {
	policy := "default-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; " +
		"script-src 'self' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; " +
		"connect-src 'self'; img-src 'self'; style-src 'self' https://fonts.googleapis.com; " +
		"font-src https://fonts.gstatic.com"
	if publicOrigin != "" {
		policy = "default-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; " +
			"script-src 'self' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; " +
			"connect-src 'self'; img-src 'self'; style-src 'self'"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if strings.HasPrefix(r.URL.Path, "/v1/auth/") {
			w.Header().Set("Cache-Control", "no-store")
			var id [16]byte
			rand.Read(id[:])
			w.Header().Set("X-Request-ID", hex.EncodeToString(id[:]))
		}

		safeMethod := r.Method == http.MethodGet || r.Method == http.MethodHead
		healthProbe := safeMethod && (r.URL.Path == "/healthz" || r.URL.Path == "/readyz")
		origin := publicOrigin
		if origin != "" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
			if !healthProbe && r.Host != strings.TrimPrefix(origin, "https://") {
				http.Error(w, "Invalid request host.", http.StatusMisdirectedRequest)
				return
			}
		} else {
			host := r.Host
			if name, _, err := net.SplitHostPort(host); err == nil {
				host = name
			}
			ip := net.ParseIP(strings.Trim(host, "[]"))
			if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
				http.Error(w, "Development mode requires a loopback host.", http.StatusMisdirectedRequest)
				return
			}
			origin = "http://" + r.Host
		}

		requestOrigin := r.Header.Get("Origin")
		var portalMethod string
		switch r.URL.Path {
		case "/v1/auth/portal-token":
			portalMethod = http.MethodGet
		case "/v1/auth/logout":
			portalMethod = http.MethodPost
		}
		if portalMethod != "" {
			w.Header().Add("Vary", "Origin")
		}
		if portalMethod != "" && requestOrigin != "" && requestOrigin != origin {
			if !slices.Contains(portalOrigins, requestOrigin) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				http.Error(w, "Invalid portal origin.", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", requestOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") == portalMethod {
				w.Header().Set("Access-Control-Allow-Methods", portalMethod)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.Method == portalMethod {
				next.ServeHTTP(w, r)
				return
			}
		}
		originRequired := publicOrigin != "" || requestOrigin != ""
		if !safeMethod && ((originRequired && requestOrigin != origin) || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
			http.Error(w, "Invalid request origin.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
