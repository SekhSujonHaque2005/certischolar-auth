package tenant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProductionOriginPolicy(t *testing.T) {
	const authOrigin = "https://auth.example.org"
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), authOrigin)
	for _, tc := range []struct {
		method, host, origin, fetchSite string
		want                            int
	}{
		{http.MethodPost, "auth.example.org", authOrigin, "same-origin", http.StatusNoContent},
		{http.MethodPost, "auth.example.org", "https://portal.example.org", "same-site", http.StatusForbidden},
		{http.MethodPost, "auth.example.org", "https://other.example.com", "cross-site", http.StatusForbidden},
		{http.MethodPost, "auth.example.org", "", "", http.StatusForbidden},
		{http.MethodPost, "other.example.org", authOrigin, "", http.StatusMisdirectedRequest},
		{http.MethodGet, "auth.example.org", "", "cross-site", http.StatusNoContent},
	} {
		req := httptest.NewRequest(tc.method, "https://"+tc.host+"/v1/auth/logout", nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want || rec.Header().Get("Cache-Control") != "no-store" ||
			rec.Header().Get("Access-Control-Allow-Origin") != "" || rec.Header().Get("Strict-Transport-Security") == "" {
			t.Fatalf("%s with host %s and origin %s returned %d and headers %v", tc.method, tc.host, tc.origin, rec.Code, rec.Header())
		}
	}

	for _, path := range []string{"/healthz", "/readyz"} {
		req := httptest.NewRequest(http.MethodGet, "http://10.0.0.12:8080"+path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("health probe %s returned %d, want 204", path, rec.Code)
		}
	}
}

func TestPortalOriginAccess(t *testing.T) {
	const portal = "https://student.example.org"
	handler := Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), "https://auth.example.org", portal)
	for _, tt := range []struct {
		path, method, origin string
		want                 int
	}{
		{"/v1/auth/portal-token", http.MethodGet, portal, http.StatusNoContent},
		{"/v1/auth/logout", http.MethodPost, portal, http.StatusNoContent},
		{"/v1/auth/login", http.MethodPost, portal, http.StatusForbidden},
		{"/v1/auth/portal-token", http.MethodGet, "https://other.example.org", http.StatusForbidden},
	} {
		req := httptest.NewRequest(tt.method, "https://auth.example.org"+tt.path, nil)
		req.Header.Set("Origin", tt.origin)
		req.Header.Set("Sec-Fetch-Site", "same-site")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tt.want {
			t.Fatalf("%s %s from %s returned %d, want %d", tt.method, tt.path, tt.origin, rec.Code, tt.want)
		}
		if tt.want == http.StatusNoContent && (rec.Header().Get("Access-Control-Allow-Origin") != portal ||
			rec.Header().Get("Access-Control-Allow-Credentials") != "true") {
			t.Fatalf("portal response lacks credentialed CORS headers: %v", rec.Header())
		}
	}
}
