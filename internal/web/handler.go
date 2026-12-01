package web

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

//go:embed static/*
var staticAssets embed.FS

type pageData struct {
	IsProduction  bool
	IsHybrid      bool
	StrictCSP     bool
	HasSSO        bool
	SiteKey       string
	PublicSiteURL string
	RecoveryURL   string
}

const defaultDevTurnstileSiteKey = "1x00000000000000000000AA"

func parsePageTemplate() *template.Template {
	return template.Must(template.ParseFS(staticAssets, "static/index.html"))
}

// RegisterRoutes attaches the unified Login / Register web UI and static assets for local preview.
func RegisterRoutes(mux *http.ServeMux) {
	sub, err := fs.Sub(staticAssets, "static")
	if err != nil {
		panic(err)
	}

	page := parsePageTemplate()
	siteKey := strings.TrimSpace(os.Getenv("TURNSTILE_SITE_KEY"))
	if siteKey == "" {
		siteKey = defaultDevTurnstileSiteKey
	}
	publicURL := strings.TrimSpace(os.Getenv("PUBLIC_SITE_URL"))
	if publicURL == "" {
		publicURL = "/"
	}

	data := pageData{
		IsProduction:  false,
		SiteKey:       siteKey,
		PublicSiteURL: publicURL,
	}

	serveConsole := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		page.Execute(w, data)
	}

	mux.HandleFunc("GET /{$}", serveConsole)
	mux.HandleFunc("GET /login", serveConsole)
	mux.HandleFunc("GET /register", serveConsole)
	mux.HandleFunc("GET /accept-invitation", serveConsole)
	mux.HandleFunc("GET /forgot-password", serveConsole)
	mux.HandleFunc("GET /reset-password", serveConsole)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(sub))))
}

// RegisterHybridRoutes attaches the hybrid Email/Reg-ID + optional OIDC SSO web UI for production.
func RegisterHybridRoutes(mux *http.ServeMux, siteKey, publicSiteURL string) {
	page := parsePageTemplate()
	data := pageData{
		IsProduction:  false,
		IsHybrid:      true,
		StrictCSP:     true,
		HasSSO:        true,
		SiteKey:       siteKey,
		PublicSiteURL: publicSiteURL,
	}

	serveHybrid := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		page.Execute(w, data)
	}

	mux.HandleFunc("GET /{$}", serveHybrid)
	mux.HandleFunc("GET /login", serveHybrid)
	mux.HandleFunc("GET /register", serveHybrid)
	mux.HandleFunc("GET /accept-invitation", serveHybrid)
	mux.HandleFunc("GET /forgot-password", serveHybrid)
	mux.HandleFunc("GET /reset-password", serveHybrid)
	for _, name := range []string{
		"app.js",
		"styles.css",
		"favicon.svg",
		"hero-student.jpg",
		"lpu-campus.jpg",
		"scholars-convocation.jpg",
	} {
		mux.HandleFunc("GET /assets/"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, staticAssets, "static/"+name)
		})
	}
}

// RegisterIdentityRoutes attaches the unified sign-in template locked down for production SSO and Turnstile.
func RegisterIdentityRoutes(mux *http.ServeMux, siteKey, publicSiteURL, recoveryURL string) {
	page := parsePageTemplate()
	data := pageData{
		IsProduction:  true,
		StrictCSP:     true,
		HasSSO:        true,
		SiteKey:       siteKey,
		PublicSiteURL: publicSiteURL,
		RecoveryURL:   recoveryURL,
	}

	serveIdentity := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		page.Execute(w, data)
	}

	mux.HandleFunc("GET /{$}", serveIdentity)
	mux.HandleFunc("GET /login", serveIdentity)
	mux.HandleFunc("GET /forgot-password", serveIdentity)
	mux.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
	for _, name := range []string{
		"identity.js",
		"styles.css",
		"favicon.svg",
		"hero-student.jpg",
		"lpu-campus.jpg",
		"scholars-convocation.jpg",
	} {
		mux.HandleFunc("GET /assets/"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, staticAssets, "static/"+name)
		})
	}
}
