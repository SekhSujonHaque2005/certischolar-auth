package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-jose/go-jose/v4"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

func TestProductionSignInAndLogout(t *testing.T) {
	const origin = "https://auth.example.org"
	const callbackPath = "/v1/auth/oidc/callback"
	const clientID = "certischolar-test"
	const assurance = "test-phishing-resistant"
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var challenge, claimNonce, claimAssurance, claimAudience string
	var groups []string
	var exchanges atomic.Int32
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		issuer := "https://" + r.Host
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			writeJSON(w, http.StatusOK, map[string]any{
				"issuer": issuer, "authorization_endpoint": issuer + "/authorize",
				"token_endpoint": issuer + "/token", "jwks_uri": issuer + "/jwks",
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})
		case "/jwks":
			writeJSON(w, http.StatusOK, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
				{Key: &key.PublicKey, Algorithm: "RS256", Use: "sig"},
			}})
		case "/token":
			exchanges.Add(1)
			mu.Lock()
			defer mu.Unlock()
			user, password, ok := r.BasicAuth()
			if err := r.ParseForm(); err != nil || oauth2.S256ChallengeFromVerifier(r.Form.Get("code_verifier")) != challenge ||
				r.Form.Get("redirect_uri") != origin+callbackPath || r.Form.Get("code") != "test-code" ||
				!ok || user != clientID || password != "confidential-test-key" {
				t.Error("OIDC exchange omitted expected client authentication or transaction binding")
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			now := time.Now().Unix()
			claims, _ := json.Marshal(map[string]any{
				"iss": issuer, "sub": "institutional-subject", "aud": claimAudience,
				"exp": now + 120, "iat": now, "auth_time": now, "nonce": claimNonce,
				"acr": claimAssurance, "email": "user@example.org", "email_verified": true, "groups": groups,
			})
			token, err := signer.Sign(claims)
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			signed, err := token.CompactSerialize()
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"access_token": "test-access-token", "id_token": signed})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(idp.Close)
	issuer := idp.URL

	turnstile := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("secret") != "test-secret" {
			t.Error("Siteverify request did not include its configured secret")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		host, action := "auth.example.org", "login"
		switch r.Form.Get("response") {
		case "wrong-host":
			host = "another.example.org"
		case "wrong-action":
			action = "register"
		case "unavailable":
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "hostname": host, "action": action})
	}))
	t.Cleanup(turnstile.Close)

	redisServer := miniredis.RunT(t)
	store := redis.NewClient(&redis.Options{Addr: redisServer.Addr(), MaxRetries: -1})
	t.Cleanup(func() { store.Close() })
	config := Config{
		Origin: origin, Hostname: "auth.example.org", Issuer: issuer, ClientID: clientID,
		ClientSecret: "confidential-test-key", Assurance: assurance, TurnstileKey: "test-secret",
		RoleGroups: map[string]string{"student-group": "student", "admin-group": "admin"},
		Portals:    map[string]string{"student": "https://student.example.org", "admin": "https://admin.example.org"},
	}
	provider, err := newOIDCClient(context.Background(), config, idp.Client())
	if err != nil {
		t.Fatal(err)
	}
	service := &Service{
		config: config, store: store, oidc: provider,
		turnstile: turnstileVerifier{client: turnstile.Client(), endpoint: turnstile.URL, secret: config.TurnstileKey, hostname: config.Hostname},
	}
	mux := http.NewServeMux()
	service.RegisterRoutes(mux)
	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}
	start := func(token string, expected int) *http.Cookie {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"turnstile_token": token})
		rec := request(http.MethodPost, "/v1/auth/oidc/start", string(body), nil)
		if rec.Code != expected {
			t.Fatalf("sign-in start returned %d, want %d", rec.Code, expected)
		}
		if expected != http.StatusOK {
			if len(rec.Result().Cookies()) != 0 {
				t.Fatal("failed sign-in set a browser cookie")
			}
			return nil
		}
		cookie := findCookie(t, rec, flowCookie, int(transactionTTL.Seconds()))
		var result map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		destination, err := url.Parse(result["authorization_url"])
		if err != nil {
			t.Fatal(err)
		}
		query := destination.Query()
		pkceChallenge, nonce := query.Get("code_challenge"), query.Get("nonce")
		if pkceChallenge == "" || nonce == "" || query.Get("state") != cookie.Value ||
			query.Get("code_challenge_method") != "S256" || query.Get("acr_values") != assurance ||
			query.Get("max_age") != "0" || destination.Host != strings.TrimPrefix(issuer, "https://") {
			t.Fatal("authorization request is missing required protections")
		}
		mu.Lock()
		challenge, claimNonce, claimAssurance, claimAudience = pkceChallenge, nonce, assurance, clientID
		groups = []string{"student-group"}
		mu.Unlock()
		return cookie
	}
	callback := func(state string, cookie *http.Cookie) *httptest.ResponseRecorder {
		return request(http.MethodGet, callbackPath+"?code=test-code&state="+url.QueryEscape(state), "", cookie)
	}

	start("", http.StatusForbidden)
	start("wrong-host", http.StatusForbidden)
	start("wrong-action", http.StatusForbidden)
	start("unavailable", http.StatusServiceUnavailable)
	flow := start("valid-challenge", http.StatusOK)
	start("valid-challenge", http.StatusForbidden)
	if response := callback("unexpected-state", flow); response.Header().Get("Location") != "/login?signin=failed" || exchanges.Load() != 0 {
		t.Fatal("a mismatched browser state reached the token exchange")
	}
	complete := callback(flow.Value, flow)
	if complete.Header().Get("Location") != "/login" {
		t.Fatalf("valid callback redirected to %q", complete.Header().Get("Location"))
	}
	session := findCookie(t, complete, sessionCookie, int(sessionTTL.Seconds()))
	findCookie(t, complete, flowCookie, -1)
	if response := callback(flow.Value, flow); response.Header().Get("Location") != "/login?signin=failed" || exchanges.Load() != 1 {
		t.Fatal("a consumed callback reached the token exchange again")
	}
	sessionPath := "/v1/auth/session"
	active := request(http.MethodGet, sessionPath, "", session)
	if active.Code != http.StatusOK || !strings.Contains(active.Body.String(), `"primary_role":"student"`) ||
		strings.Contains(active.Body.String(), session.Value) || strings.Contains(active.Body.String(), "test-access-token") {
		t.Fatalf("unexpected session response (%d): %s", active.Code, active.Body)
	}
	logout := request(http.MethodPost, "/v1/auth/logout", "", session)
	if logout.Code != http.StatusOK || request(http.MethodGet, sessionPath, "", session).Code != http.StatusUnauthorized {
		t.Fatal("the session remained usable after logout")
	}
	findCookie(t, logout, sessionCookie, -1)
	for _, scenario := range []struct {
		name   string
		change func()
	}{
		{"wrong-nonce", func() { claimNonce = "unexpected" }},
		{"insufficient-assurance", func() { claimAssurance = "password-only" }},
		{"wrong-audience", func() { claimAudience = "another-client" }},
		{"role-not-mapped", func() { groups = []string{"unknown-group"} }},
		{"conflicting-roles", func() { groups = []string{"student-group", "admin-group"} }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			flow := start(scenario.name, http.StatusOK)
			mu.Lock()
			scenario.change()
			mu.Unlock()
			response := callback(flow.Value, flow)
			if response.Header().Get("Location") != "/login?signin=failed" {
				t.Fatal("the IdP claims did not meet the sign-in policy")
			}
			for _, cookie := range response.Result().Cookies() {
				if cookie.Name == sessionCookie {
					t.Fatal("rejected claims received a session")
				}
			}
		})
	}
			flow = start("expired-flow", http.StatusOK)
	redisServer.FastForward(transactionTTL + time.Second)
	if response := callback(flow.Value, flow); response.Header().Get("Location") != "/login?signin=failed" {
		t.Fatal("an expired flow was accepted")
	}

	staffBody, _ := json.Marshal(map[string]string{"turnstile_token": "staff-portal-flow", "portal": "staff"})
	staffStart := request(http.MethodPost, "/v1/auth/oidc/start", string(staffBody), nil)
	if staffStart.Code != http.StatusOK {
		t.Fatalf("staff OIDC start returned %d", staffStart.Code)
	}
	staffCookie := findCookie(t, staffStart, flowCookie, int(transactionTTL.Seconds()))
	staffCallback := callback("wrong-state-ignored", staffCookie)
	_ = staffCallback
	staffErrResp := request(http.MethodGet, callbackPath+"?error=access_denied&state="+url.QueryEscape(staffCookie.Value), "", staffCookie)
	if staffErrResp.Header().Get("Location") != "/login?portal=staff&signin=failed" {
		t.Fatalf("staff callback error redirected to %q, want /login?portal=staff&signin=failed", staffErrResp.Header().Get("Location"))
	}
}

func findCookie(t *testing.T, response *httptest.ResponseRecorder, name string, maxAge int) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == name {
			if !cookie.Secure || !cookie.HttpOnly || cookie.Path != "/" || cookie.Domain != "" ||
				cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != maxAge {
				t.Fatalf("cookie %s is missing required attributes", name)
			}
			return cookie
		}
	}
	t.Fatalf("missing cookie %s", name)
	return nil
}

func TestNamespacedOIDCClaimsExchange(t *testing.T) {
	const clientID = "certischolar-auth0-test"
	const origin = "https://auth.example.org"
	const nsACR = "https://certischolar.company/acr"
	const nsGroups = "https://certischolar.company/groups"

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}

	var idpBase, idpIssuer string
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			writeJSON(w, http.StatusOK, map[string]any{
				"issuer": idpIssuer, "authorization_endpoint": idpBase + "/authorize",
				"token_endpoint": idpBase + "/token", "jwks_uri": idpBase + "/jwks",
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})
		case "/jwks":
			writeJSON(w, http.StatusOK, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
				{Key: &key.PublicKey, Algorithm: "RS256", Use: "sig"},
			}})
		case "/token":
			now := time.Now().Unix()
			claims, _ := json.Marshal(map[string]any{
				"iss": idpIssuer, "sub": "auth0|123", "aud": clientID,
				"exp": now + 120, "iat": now, "auth_time": now, "nonce": "nonce-1",
				"email": "student@lpu.co.in", "email_verified": true,
				nsACR: "cs-loa2", nsGroups: []string{"cs-student"},
			})
			tok, err := signer.Sign(claims)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := tok.CompactSerialize()
			if err != nil {
				t.Fatal(err)
			}
			writeJSON(w, http.StatusOK, map[string]string{"access_token": "tok", "id_token": raw})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(idp.Close)
	idpBase = idp.URL
	idpIssuer = idp.URL + "/"

	client, err := newOIDCClient(context.Background(), Config{
		Origin: origin, Issuer: idpIssuer, ClientID: clientID, ClientSecret: "sec",
		Assurance: "cs-loa2", ACRClaim: nsACR, GroupsClaim: nsGroups,
		RoleGroups: map[string]string{"cs-student": "student"},
	}, idp.Client())
	if err != nil {
		t.Fatal(err)
	}

	got, err := client.exchange(context.Background(), "code-1", loginTransaction{
		Verifier: oauth2.GenerateVerifier(), Nonce: "nonce-1", StartedAt: time.Now().Unix(),
	})
	if err != nil {
		t.Fatalf("namespaced claim exchange failed: %v", err)
	}
	if got.PrimaryRole != "student" || got.Email != "student@lpu.co.in" {
		t.Fatalf("unexpected identity claims: %+v", got)
	}
}

func TestHybridPasswordRegisterLoginAndForgotResetWithTurnstile(t *testing.T) {
	const origin = "https://auth.example.org"
	redisServer := miniredis.RunT(t)
	store := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = store.Close() })

	var logoutCalled atomic.Bool
	var rejectLogout atomic.Bool
	turnstileServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		tok := r.Form.Get("response")
		action := "login"
		switch tok {
		case "tok-reg":
			action = "register"
		case "tok-invite":
			action = "accept_invitation"
		case "tok-forgot":
			action = "forgot_password"
		case "", "bad-tok":
			writeJSON(w, http.StatusOK, map[string]any{"success": false})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"success": true, "hostname": "auth.example.org", "action": action,
		})
	}))
	t.Cleanup(turnstileServer.Close)

	coreServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/auth/session/" {
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
			return
		}
		if r.Header.Get("X-Internal-Secret") != "core-secret-1" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/internal/v1/auth/register":
			writeJSON(w, http.StatusCreated, map[string]any{
				"user": map[string]any{
					"user_id": "u-1", "tenant_id": "lpu-main", "session_version": "0",
					"email": "student@lpu.in", "reg_id": "12319901",
					"name": "Asha", "primary_role": "student",
				},
			})
		case "/internal/v1/auth/accept-invitation":
			writeJSON(w, http.StatusCreated, map[string]any{
				"user": map[string]any{
					"user_id": "u-rev", "tenant_id": "lpu-main", "session_version": "0",
					"email": "invited.reviewer@lpu.in", "reg_id": "",
					"name": "Invited Reviewer", "primary_role": "reviewer",
				},
			})
		case "/internal/v1/auth/verify":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["identifier"] == "staff-bypass@lpu.in" {
				writeJSON(w, http.StatusOK, map[string]any{
					"user": map[string]any{
						"user_id": "u-staff", "tenant_id": "lpu-main",
						"email": "staff-bypass@lpu.in", "name": "Staff Bypass", "primary_role": "reviewer",
					},
				})
				return
			}
			if body["identifier"] == "reviewer.pilot@certischolar.company" {
				writeJSON(w, http.StatusOK, map[string]any{
					"user": map[string]any{
						"user_id": "u-pilot-rev", "tenant_id": "lpu-main", "session_version": "0",
						"email": "reviewer.pilot@certischolar.company", "name": "Verification Officer (Pilot)", "primary_role": "reviewer",
					},
				})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"user": map[string]any{
					"user_id": "u-1", "tenant_id": "lpu-main", "session_version": "0",
					"email": "student@lpu.in", "reg_id": "12319901",
					"name": "Asha", "primary_role": "student",
				},
			})
		case "/internal/v1/auth/password-reset/request":
			writeJSON(w, http.StatusOK, map[string]any{
				"issued": true, "outbox_id": "ob-1", "expires_minutes": 10,
			})
		case "/internal/v1/auth/password-reset/confirm":
			writeJSON(w, http.StatusOK, map[string]bool{"reset": true})
		case "/internal/v1/auth/logout":
			if rejectLogout.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			logoutCalled.Store(true)
			writeJSON(w, http.StatusOK, map[string]bool{"revoked": true})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(coreServer.Close)

	svc := &Service{
		config: Config{
			Origin:          origin,
			Hostname:        "auth.example.org",
			Issuer:          "https://idp.example.org/",
			ClientID:        "c1",
			Assurance:       "cs-loa2",
			PortalJWTSecret: "portal-jwt-secret",
			Portals: map[string]string{
				"student":  "https://student.example.org",
				"reviewer": "https://reviewer.example.org",
			},
		},
		store: store,
		turnstile: turnstileVerifier{
			client: turnstileServer.Client(), endpoint: turnstileServer.URL,
			secret: "ts-sec", hostname: "auth.example.org",
		},
		core: &coreClient{
			baseURL: coreServer.URL, secret: "core-secret-1", http: coreServer.Client(),
		},
	}

	mux := http.NewServeMux()
	svc.RegisterRoutes(mux)

	post := func(path string, body map[string]any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, origin+path, strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// Bad Turnstile is rejected before hitting Core.
	if rec := post("/v1/auth/login", map[string]any{
		"identifier": "student@lpu.in", "password": "Password123", "turnstile_token": "bad-tok",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("bad turnstile got %d, want 403", rec.Code)
	}

	// Privileged role cannot obtain gateway session via password login even if Core slips through.
	if rec := post("/v1/auth/login", map[string]any{
		"identifier": "staff-bypass@lpu.in", "password": "Password123", "turnstile_token": "tok-staff",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("privileged password login bypass got %d, want 403", rec.Code)
	}

	// Pilot seed staff account CAN sign in with password and mint a reviewer portal token.
	pilotLogin := post("/v1/auth/login", map[string]any{
		"identifier": "reviewer.pilot@certischolar.company", "password": "Password123", "turnstile_token": "tok-pilot-staff",
	})
	if pilotLogin.Code != http.StatusOK || !strings.Contains(pilotLogin.Body.String(), "https://reviewer.example.org") {
		t.Fatalf("pilot staff login failed: %d %s", pilotLogin.Code, pilotLogin.Body.String())
	}
	pilotCookie := findCookie(t, pilotLogin, sessionCookie, int(sessionTTL.Seconds()))
	pilotPtReq := httptest.NewRequest(http.MethodGet, origin+"/v1/auth/portal-token?portal=reviewer", nil)
	pilotPtReq.AddCookie(pilotCookie)
	pilotPtRec := httptest.NewRecorder()
	mux.ServeHTTP(pilotPtRec, pilotPtReq)
	if pilotPtRec.Code != http.StatusOK || !strings.Contains(pilotPtRec.Body.String(), `"access_token"`) {
		t.Fatalf("pilot staff portal-token failed: %d %s", pilotPtRec.Code, pilotPtRec.Body.String())
	}

	// Register creates Redis session and sets cookie.
	reg := post("/v1/auth/register", map[string]any{
		"name": "Asha", "reg_id": "12319901", "email": "student@lpu.in",
		"password": "Password123", "dpdp_consent": true, "turnstile_token": "tok-reg",
	})
	if reg.Code != http.StatusCreated {
		t.Fatalf("register got %d: %s", reg.Code, reg.Body.String())
	}

	// Staff invitation activation succeeds even when portal=staff enforces SSO handoff.
	inviteRec := post("/v1/auth/accept-invitation", map[string]any{
		"email": "invited.reviewer@lpu.in", "invite_code": "AB12CD34", "name": "Invited Reviewer",
		"password": "StaffPassword123", "turnstile_token": "tok-invite",
	})
	if inviteRec.Code != http.StatusCreated {
		t.Fatalf("accept-invitation got %d: %s", inviteRec.Code, inviteRec.Body.String())
	}
	findCookie(t, reg, sessionCookie, int(sessionTTL.Seconds()))

	// Replaying the same Turnstile token fails.
	if replay := post("/v1/auth/login", map[string]any{
		"identifier": "student@lpu.in", "password": "Password123", "turnstile_token": "tok-reg",
	}); replay.Code != http.StatusForbidden {
		t.Fatalf("replayed turnstile got %d, want 403", replay.Code)
	}

	// Valid login succeeds and portal-token mints a short-lived portal JWT.
	login := post("/v1/auth/login", map[string]any{
		"identifier": "12319901", "password": "Password123", "turnstile_token": "tok-login",
	})
	if login.Code != http.StatusOK || !strings.Contains(login.Body.String(), "https://student.example.org") {
		t.Fatalf("login failed: %d %s", login.Code, login.Body.String())
	}
	sessCookie := findCookie(t, login, sessionCookie, int(sessionTTL.Seconds()))

	ptReq := httptest.NewRequest(http.MethodGet, origin+"/v1/auth/portal-token?portal=student", nil)
	ptReq.AddCookie(sessCookie)
	ptRec := httptest.NewRecorder()
	mux.ServeHTTP(ptRec, ptReq)
	if ptRec.Code != http.StatusOK || !strings.Contains(ptRec.Body.String(), `"access_token"`) {
		t.Fatalf("portal-token failed: %d %s", ptRec.Code, ptRec.Body.String())
	}

	// Requesting a mismatched portal role fails 403.
	wrongPortalReq := httptest.NewRequest(http.MethodGet, origin+"/v1/auth/portal-token?portal=admin", nil)
	wrongPortalReq.AddCookie(sessCookie)
	wrongPortalRec := httptest.NewRecorder()
	mux.ServeHTTP(wrongPortalRec, wrongPortalReq)
	if wrongPortalRec.Code != http.StatusForbidden {
		t.Fatalf("cross-portal token got %d, want 403", wrongPortalRec.Code)
	}

	// Forgot password delegates cleanly to Core outbox without leaking codes.
	forgot := post("/v1/auth/password/forgot", map[string]any{
		"identifier": "student@lpu.in", "turnstile_token": "tok-forgot",
	})
	if forgot.Code != http.StatusOK || strings.Contains(forgot.Body.String(), "482910") {
		t.Fatalf("forgot response invalid or leaked code: %d %s", forgot.Code, forgot.Body.String())
	}

	// Reset password confirms against Core.
	reset := post("/v1/auth/password/reset", map[string]any{
		"identifier": "student@lpu.in", "code": "482910", "new_password": "NewPassword123",
	})
	if reset.Code != http.StatusOK {
		t.Fatalf("reset failed: %d %s", reset.Code, reset.Body.String())
	}

	// Logout revokes session in Redis & notifies Core, invalidating subsequent portal-token calls.
	rejectLogout.Store(true)
	if rec := post("/v1/auth/logout", nil, sessCookie); rec.Code != http.StatusServiceUnavailable || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("logout should retain its retry credential on Core failure: %d", rec.Code)
	}
	blocked := httptest.NewRecorder()
	mux.ServeHTTP(blocked, ptReq)
	if blocked.Code != http.StatusServiceUnavailable {
		t.Fatalf("revoking session should stop issuing tokens: %d", blocked.Code)
	}
	rejectLogout.Store(false)
	logoutRec := post("/v1/auth/logout", nil, sessCookie)
	if logoutRec.Code != http.StatusOK || !logoutCalled.Load() {
		t.Fatalf("logout failed or did not notify Core: %d called=%v", logoutRec.Code, logoutCalled.Load())
	}
	afterLogoutReq := httptest.NewRequest(http.MethodGet, origin+"/v1/auth/portal-token", nil)
	afterLogoutReq.AddCookie(sessCookie)
	afterLogoutRec := httptest.NewRecorder()
	mux.ServeHTTP(afterLogoutRec, afterLogoutReq)
	if afterLogoutRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session portal-token got %d, want 401", afterLogoutRec.Code)
	}
}
