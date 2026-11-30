package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebRoutesServeConsoleAndAssets(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux)

	for _, path := range []string{"/", "/login", "/register", "/forgot-password", "/reset-password"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("GET %s expected text/html, got %q", path, ct)
		}
		if !strings.Contains(rec.Body.String(), "login-form") {
			t.Fatalf("GET %s missing login-form in HTML body", path)
		}
	}

	for _, asset := range []string{"/assets/styles.css", "/assets/app.js", "/assets/favicon.svg"} {
		req := httptest.NewRequest(http.MethodGet, asset, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", asset, rec.Code)
		}
	}
}

func TestProductionServesOnlyIdentityUI(t *testing.T) {
	mux := http.NewServeMux()
	RegisterIdentityRoutes(mux, "public-site-key", "https://example.org", "https://idp.example.org/reset")

	for _, tc := range []struct {
		path string
		code int
	}{
		{"/login", http.StatusOK},
		{"/forgot-password", http.StatusOK},
		{"/register", http.StatusSeeOther},
		{"/assets/identity.js", http.StatusOK},
		{"/assets/styles.css", http.StatusOK},
		{"/assets/hero-student.jpg", http.StatusOK},
		{"/assets/app.js", http.StatusNotFound},
		{"/assets/index.html", http.StatusNotFound},
		{"/v1/auth/token", http.StatusNotFound},
		{"/v1/auth/password/forgot", http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Fatalf("%s returned %d, want %d", tc.path, rec.Code, tc.code)
		}
		if (tc.path == "/login" || tc.path == "/forgot-password") && (!strings.Contains(rec.Body.String(), "public-site-key") ||
			strings.Contains(rec.Body.String(), `type="password"`) ||
			rec.Header().Get("Cache-Control") != "no-store") {
			t.Fatal("unexpected production sign-in page")
		}
		if tc.path == "/forgot-password" && !strings.Contains(rec.Body.String(), "https://idp.example.org/reset") {
			t.Fatal("production recovery URL missing on /forgot-password")
		}
	}
}

func TestHybridRoutesServePasswordAndOptionalSSO(t *testing.T) {
	mux := http.NewServeMux()
	RegisterHybridRoutes(mux, "hybrid-site-key", "https://certischolar.company")

	for _, path := range []string{"/login", "/register", "/forgot-password", "/reset-password"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "login-form") || !strings.Contains(body, "hybrid-sso-btn") ||
			!strings.Contains(body, "hybrid-site-key") || strings.Contains(body, "fonts.googleapis.com") ||
			strings.Contains(body, "quick-test-box") {
			t.Fatalf("GET %s did not render expected strict hybrid template", path)
		}
	}

	jsReq := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	jsRec := httptest.NewRecorder()
	mux.ServeHTTP(jsRec, jsReq)
	if jsRec.Code != http.StatusOK || !strings.Contains(jsRec.Body.String(), "if (els.quickHeading)") {
		t.Fatalf("expected /assets/app.js to guard missing #quick-heading element in hybrid mode (status=%d)", jsRec.Code)
	}
}
