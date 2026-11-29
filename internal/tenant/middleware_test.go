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
