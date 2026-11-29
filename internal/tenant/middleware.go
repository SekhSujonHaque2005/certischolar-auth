package tenant

import (
	"net"
	"net/http"
	"strings"
)

// Middleware restricts the browser-facing gateway to its own origin.
func Middleware(next http.Handler, publicOrigin string) http.Handler {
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
		originRequired := publicOrigin != "" || requestOrigin != ""
		if !safeMethod && ((originRequired && requestOrigin != origin) || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
			http.Error(w, "Invalid request origin.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
