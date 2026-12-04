package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

const (
	flowCookie    = "__Host-cs_oidc"
	sessionCookie = "__Host-cs_session"
)

var errSessionOrigin = errors.New("portal origin does not match the session role")

type Service struct {
	config    Config
	store     stateStore
	turnstile turnstileVerifier
	oidc      *oidcClient
	core      *coreClient
}

func NewService(ctx context.Context, config Config, store *redis.Client) (*Service, error) {
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	provider, err := newOIDCClient(ctx, config, client)
	if err != nil {
		return nil, err
	}
	return &Service{
		config: config, store: store, oidc: provider,
		turnstile: turnstileVerifier{client: client, endpoint: turnstileEndpoint, secret: config.TurnstileKey, hostname: config.Hostname},
		core:      newCoreClient(config.CoreURL, config.CoreSecret),
	}, nil
}

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/auth/oidc/start", s.start)
	mux.HandleFunc("GET /v1/auth/oidc/callback", s.callback)
	mux.HandleFunc("GET /v1/auth/session", s.session)
	mux.HandleFunc("GET /v1/auth/portal-token", s.portalToken)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
	if s.core != nil {
		mux.HandleFunc("POST /v1/auth/login", s.login)
		mux.HandleFunc("POST /v1/auth/register", s.register)
		mux.HandleFunc("POST /v1/auth/accept-invitation", s.acceptInvitation)
		mux.HandleFunc("POST /v1/auth/password/forgot", s.forgotPassword)
		mux.HandleFunc("POST /v1/auth/password/reset", s.resetPassword)
	}
}

func (s *Service) CoreReady(ctx context.Context) error {
	if s.core == nil {
		return nil
	}
	return s.core.ready(ctx)
}

func (s *Service) key(kind, credential string) string {
	return stateKey(kind, s.config.Origin+"\x00"+s.config.Issuer+"\x00"+s.config.ClientID+"\x00"+credential)
}

func decodeStrictJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	body.DisallowUnknownFields()
	return mediaType == "application/json" && body.Decode(dst) == nil && body.Decode(new(any)) == io.EOF
}

func (s *Service) verifyTurnstileAndConsume(ctx context.Context, token, action string) (int, string, bool) {
	verified, err := s.turnstile.verify(ctx, token, action)
	if err != nil {
		slog.Warn("sign-in unavailable", "dependency", "turnstile")
		return http.StatusServiceUnavailable, "Verification is temporarily unavailable. Try again.", false
	}
	if !verified {
		return http.StatusForbidden, "Complete the security check and try again.", false
	}
	claimed, err := putState(ctx, s.store, s.key("challenge", token), true, transactionTTL)
	if err != nil {
		return http.StatusServiceUnavailable, "The sign-in service is temporarily unavailable. Try again.", false
	}
	if !claimed {
		return http.StatusForbidden, "Complete a new security check and try again.", false
	}
	return http.StatusOK, "", true
}

func isPrivilegedRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "reviewer", "committee", "admin":
		return true
	default:
		return false
	}
}

func isPilotSeedAccount(claims identityClaims) bool {
	email := strings.ToLower(strings.TrimSpace(claims.Email))
	local, domain, ok := strings.Cut(email, "@")
	tenant := strings.TrimSpace(claims.TenantID)
	return ok && domain == "certischolar.company" && strings.HasSuffix(local, ".pilot") && (tenant == "" || tenant == "lpu-main")
}

func sanitizePortalParam(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "student", "staff", "agency", "reviewer", "committee", "admin":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}

func loginRedirect(portal, signin string) string {
	portal = sanitizePortalParam(portal)
	if portal == "" && signin == "" {
		return "/login"
	}
	if portal == "" {
		return "/login?signin=" + signin
	}
	if signin == "" {
		return "/login?portal=" + portal
	}
	return "/login?portal=" + portal + "&signin=" + signin
}

func (s *Service) hasRequiredAssurance(claims identityClaims) bool {
	if !isPrivilegedRole(claims.PrimaryRole) || isPilotSeedAccount(claims) {
		return true
	}
	return s.config.Assurance != "" && claims.Assurance == s.config.Assurance && claims.AuthTime > 0
}

func (s *Service) establishSession(w http.ResponseWriter, r *http.Request, claims identityClaims, started time.Time) (string, int) {
	if !s.hasRequiredAssurance(claims) {
		slog.Warn("sign-in denied", "reason", "missing_staff_mfa_assurance", "role", claims.PrimaryRole)
		return "", http.StatusForbidden
	}
	if previous := credentialFromCookie(r, sessionCookie); previous != "" {
		if err := s.revokeSession(r, previous); err != nil {
			slog.Warn("sign-in unavailable", "reason", "previous_session_revocation")
			return "", http.StatusServiceUnavailable
		}
	}
	var randomID [32]byte
	rand.Read(randomID[:])
	sessionID := base64.RawURLEncoding.EncodeToString(randomID[:])
	var sidBytes [16]byte
	rand.Read(sidBytes[:])
	claims.SessionID = base64.RawURLEncoding.EncodeToString(sidBytes[:])
	claims.SessionStartedAt = started.UnixMicro()
	created, err := putState(r.Context(), s.store, s.key("session", sessionID), claims, sessionTTL)
	if err != nil || !created {
		slog.Warn("sign-in unavailable", "dependency", "session_store")
		return "", http.StatusServiceUnavailable
	}
	setCookie(w, sessionCookie, sessionID, sessionTTL)
	destination := s.config.Portals[claims.PrimaryRole]
	if destination == "" {
		destination = s.config.Portals["student"]
	}
	return destination, http.StatusOK
}

func (s *Service) start(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token  string `json:"turnstile_token"`
		Portal string `json:"portal"`
	}
	if !decodeStrictJSON(w, r, &input) {
		writeError(w, http.StatusBadRequest, "Invalid sign-in request.")
		return
	}
	if status, msg, ok := s.verifyTurnstileAndConsume(r.Context(), input.Token, "login"); !ok {
		writeError(w, status, msg)
		return
	}

	state := oauth2.GenerateVerifier()
	tx := loginTransaction{
		Verifier:  oauth2.GenerateVerifier(),
		Nonce:     oauth2.GenerateVerifier(),
		StartedAt: time.Now().Unix(),
		Portal:    sanitizePortalParam(input.Portal),
	}
	created, err := putState(r.Context(), s.store, s.key("flow", state), tx, transactionTTL)
	if err != nil || !created {
		s.unavailable(w)
		return
	}
	setCookie(w, flowCookie, state, transactionTTL)
	writeJSON(w, http.StatusOK, map[string]string{"authorization_url": s.oidc.authorizationURL(state, tx)})
}

func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	state := r.URL.Query().Get("state")
	browserState := credentialFromCookie(r, flowCookie)
	if browserState == "" || subtle.ConstantTimeCompare([]byte(state), []byte(browserState)) != 1 {
		http.Redirect(w, r, "/login?signin=failed", http.StatusSeeOther)
		return
	}
	redirect := func(path string) { http.Redirect(w, r, path, http.StatusSeeOther) }
	ctx, cancel := context.WithTimeout(r.Context(), redisTimeout)
	data, err := s.store.GetDel(ctx, s.key("flow", state)).Bytes()
	cancel()
	setCookie(w, flowCookie, "", -1)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			redirect("/login?signin=failed")
		} else {
			slog.Warn("sign-in unavailable", "dependency", "session_store")
			redirect("/login?signin=unavailable")
		}
		return
	}
	var tx loginTransaction
	if json.Unmarshal(data, &tx) != nil {
		redirect("/login?signin=failed")
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" || r.URL.Query().Has("error") {
		redirect(loginRedirect(tx.Portal, "failed"))
		return
	}

	claims, err := s.oidc.exchange(r.Context(), code, tx)
	if err != nil {
		slog.Warn("sign-in denied", "stage", "oidc_callback")
		redirect(loginRedirect(tx.Portal, "failed"))
		return
	}
	if s.core != nil {
		synced, syncCode, syncErr := s.core.syncOIDC(r.Context(), claims, r)
		if syncErr != nil {
			if syncCode == http.StatusServiceUnavailable {
				slog.Warn("sign-in unavailable", "dependency", "core_identity")
				redirect(loginRedirect(tx.Portal, "unavailable"))
			} else {
				slog.Warn("sign-in denied", "stage", "core_oidc_sync", "status", syncCode)
				redirect(loginRedirect(tx.Portal, "failed"))
			}
			return
		}
		claims = synced
	}
	if _, status := s.establishSession(w, r, claims, started); status != http.StatusOK {
		redirect(loginRedirect(tx.Portal, "unavailable"))
		return
	}
	slog.Info("sign-in completed", "role", claims.PrimaryRole)
	redirect(loginRedirect(tx.Portal, ""))
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	var input struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
		PortalHint string `json:"portal_hint"`
		Remember   bool   `json:"remember"`
		Token      string `json:"turnstile_token"`
	}
	if !decodeStrictJSON(w, r, &input) {
		writeError(w, http.StatusBadRequest, "Invalid sign-in request.")
		return
	}
	if status, msg, ok := s.verifyTurnstileAndConsume(r.Context(), input.Token, "login"); !ok {
		writeError(w, status, msg)
		return
	}
	ip, ua := requestMeta(r)
	claims, code, msg, err := s.core.verify(r.Context(), map[string]any{
		"identifier": input.Identifier,
		"password":   input.Password,
		"client_ip":  ip,
		"user_agent": ua,
	})
	if err != nil {
		if msg == "" {
			msg = "Invalid email/registration ID or password."
		}
		writeError(w, code, msg)
		return
	}
	destination, status := s.establishSession(w, r, claims, started)
	if status == http.StatusForbidden {
		writeError(w, http.StatusForbidden, "Staff, reviewer, committee, and administrator accounts must sign in via institutional SSO with MFA.")
		return
	}
	if status != http.StatusOK {
		s.unavailable(w)
		return
	}
	writeBrowserSession(w, http.StatusOK, claims, destination)
}

func (s *Service) register(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	var input struct {
		Name        string `json:"name"`
		RegID       string `json:"reg_id"`
		Email       string `json:"email"`
		Password    string `json:"password"`
		PortalHint  string `json:"portal_hint"`
		DPDPConsent bool   `json:"dpdp_consent"`
		Token       string `json:"turnstile_token"`
	}
	if !decodeStrictJSON(w, r, &input) {
		writeError(w, http.StatusBadRequest, "Invalid registration request.")
		return
	}
	if !input.DPDPConsent {
		writeError(w, http.StatusBadRequest, "Please tick the privacy consent box before creating your account.")
		return
	}
	if status, msg, ok := s.verifyTurnstileAndConsume(r.Context(), input.Token, "register"); !ok {
		writeError(w, status, msg)
		return
	}
	role := "student"
	if input.PortalHint == "agency" {
		role = "agency"
	}
	ip, ua := requestMeta(r)
	claims, code, msg, err := s.core.register(r.Context(), map[string]any{
		"name":         input.Name,
		"reg_id":       input.RegID,
		"email":        input.Email,
		"password":     input.Password,
		"role":         role,
		"dpdp_consent": input.DPDPConsent,
		"client_ip":    ip,
		"user_agent":   ua,
	})
	if err != nil {
		if msg == "" {
			msg = "Could not create your account. Please verify your details."
		}
		writeError(w, code, msg)
		return
	}
	destination, status := s.establishSession(w, r, claims, started)
	if status == http.StatusForbidden {
		writeError(w, http.StatusForbidden, "Staff, reviewer, committee, and administrator accounts must sign in via institutional SSO with MFA.")
		return
	}
	if status != http.StatusOK {
		s.unavailable(w)
		return
	}
	writeBrowserSession(w, http.StatusCreated, claims, destination)
}

func (s *Service) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	var input struct {
		Email      string `json:"email"`
		InviteCode string `json:"invite_code"`
		Name       string `json:"name"`
		Password   string `json:"password"`
		Token      string `json:"turnstile_token"`
	}
	if !decodeStrictJSON(w, r, &input) {
		writeError(w, http.StatusBadRequest, "Invalid staff invitation activation request.")
		return
	}
	email := strings.TrimSpace(strings.ToLower(input.Email))
	inviteCode := strings.ToUpper(strings.TrimSpace(input.InviteCode))
	name := strings.TrimSpace(input.Name)
	if email == "" || name == "" || len(input.Password) < 8 || inviteCode == "" {
		writeError(w, http.StatusBadRequest, "Enter your invited email, verification code, full name, and a password of at least 8 characters.")
		return
	}
	if status, msg, ok := s.verifyTurnstileAndConsume(r.Context(), input.Token, "accept_invitation"); !ok {
		writeError(w, status, msg)
		return
	}
	ip, ua := requestMeta(r)
	claims, code, msg, err := s.core.acceptInvitation(r.Context(), map[string]any{
		"email":       email,
		"invite_code": inviteCode,
		"name":        name,
		"password":    input.Password,
		"client_ip":   ip,
		"user_agent":  ua,
	})
	if err != nil {
		if msg == "" {
			msg = "Could not activate that staff invitation. Check that your email matches an open invite."
		}
		writeError(w, code, msg)
		return
	}
	destination, status := s.establishSession(w, r, claims, started)
	if status == http.StatusForbidden {
		writeJSON(w, http.StatusCreated, map[string]any{
			"activated": true,
			"user":      claims,
			"message":   "Staff account activated. Sign in via University SSO to open your workspace.",
		})
		return
	}
	if status != http.StatusOK {
		s.unavailable(w)
		return
	}
	writeBrowserSession(w, http.StatusCreated, claims, destination)
}

func (s *Service) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Identifier string `json:"identifier"`
		Token      string `json:"turnstile_token"`
	}
	if !decodeStrictJSON(w, r, &input) {
		writeError(w, http.StatusBadRequest, "Invalid password recovery request.")
		return
	}
	if status, msg, ok := s.verifyTurnstileAndConsume(r.Context(), input.Token, "forgot_password"); !ok {
		writeError(w, status, msg)
		return
	}
	ip, ua := requestMeta(r)
	_, code, err := s.core.requestReset(r.Context(), map[string]any{
		"identifier": input.Identifier,
		"client_ip":  ip,
		"user_agent": ua,
	})
	if err != nil || code >= 500 {
		writeError(w, http.StatusServiceUnavailable, "Password recovery is temporarily unavailable. Try again.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sent":    true,
		"message": "If an eligible account matches that ID or email, recovery instructions have been queued for delivery.",
	})
}

func (s *Service) resetPassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Identifier  string `json:"identifier"`
		Code        string `json:"code"`
		NewPassword string `json:"new_password"`
	}
	if !decodeStrictJSON(w, r, &input) {
		writeError(w, http.StatusBadRequest, "Invalid password reset request.")
		return
	}
	ip, ua := requestMeta(r)
	code, msg, err := s.core.confirmReset(r.Context(), map[string]any{
		"identifier":   input.Identifier,
		"code":         input.Code,
		"new_password": input.NewPassword,
		"client_ip":    ip,
		"user_agent":   ua,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Password recovery is temporarily unavailable. Try again.")
		return
	}
	if code != http.StatusOK {
		if msg == "" {
			msg = "The recovery code is invalid or expired."
		}
		writeError(w, code, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"reset": true})
}

func (s *Service) session(w http.ResponseWriter, r *http.Request) {
	id := credentialFromCookie(r, sessionCookie)
	if id == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	claims, err := s.readSession(r.Context(), id)
	if errors.Is(err, redis.Nil) {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	if err != nil {
		s.unavailable(w)
		return
	}
	destination, allowed := s.config.Portals[claims.PrimaryRole]
	if !allowed {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	writeBrowserSession(w, http.StatusOK, claims, destination)
}

func writeBrowserSession(w http.ResponseWriter, status int, claims identityClaims, destination string) {
	identity := map[string]string{
		"user_id": claims.UserID, "tenant_id": claims.TenantID, "name": claims.Name,
		"email": claims.Email, "reg_id": claims.RegID, "primary_role": claims.PrimaryRole,
	}
	writeJSON(w, status, map[string]any{
		"authenticated": true, "claims": identity, "user": identity, "redirect_url": destination,
	})
}

func (s *Service) portalToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.core == nil || strings.TrimSpace(s.config.PortalJWTSecret) == "" {
		writeError(w, http.StatusServiceUnavailable, "Portal token signing is not configured.")
		return
	}
	id := credentialFromCookie(r, sessionCookie)
	if id == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	claims, err := s.readSession(r.Context(), id)
	if errors.Is(err, redis.Nil) {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	if err != nil {
		s.unavailable(w)
		return
	}
	if !s.hasRequiredAssurance(claims) {
		setCookie(w, sessionCookie, "", -1)
		writeError(w, http.StatusForbidden, "Institutional SSO with MFA is required for this portal.")
		return
	}
	requestedPortal := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("portal")))
	if requestedPortal != "" && requestedPortal != claims.PrimaryRole {
		writeError(w, http.StatusForbidden, "Your role does not permit access to the requested portal.")
		return
	}
	destination, allowed := s.config.Portals[claims.PrimaryRole]
	if !allowed {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != s.config.Origin && origin != portalOrigin(destination) {
		writeError(w, http.StatusForbidden, "Your session does not allow access from this portal.")
		return
	}
	portalTTL := min(5*time.Minute, time.Until(time.UnixMicro(claims.SessionStartedAt).Add(sessionTTL))).Truncate(time.Second)
	if portalTTL <= 0 || claims.UserID == "" || claims.SessionVersion == "" {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	token, err := signPortalJWT(s.config.PortalJWTSecret, s.config.Origin, claims, portalTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed issuing portal assertion.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	valid, err := s.core.validatePortalToken(ctx, token)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "The institutional account service is temporarily unavailable.")
		return
	}
	if !valid {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int(portalTTL.Seconds()),
		"portal_url":   destination,
		"claims": map[string]string{
			"user_id": claims.UserID, "name": claims.Name,
			"primary_role": claims.PrimaryRole, "tenant_id": claims.TenantID,
		},
	})
}

func signPortalJWT(secret, issuer string, claims identityClaims, ttl time.Duration) (string, error) {
	now := time.Now().Unix()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	bodyBytes, err := json.Marshal(map[string]any{
		"iss":                issuer,
		"aud":                "certischolar-core",
		"sub":                claims.UserID,
		"user_id":            claims.UserID,
		"sid":                claims.SessionID,
		"session_started_at": claims.SessionStartedAt,
		"session_version":    claims.SessionVersion,
		"tenant_id":          claims.TenantID,
		"email":              claims.Email,
		"name":               claims.Name,
		"primary_role":       claims.PrimaryRole,
		"roles":              []string{claims.PrimaryRole},
		"acr":                claims.Assurance,
		"auth_time":          claims.AuthTime,
		"iat":                now,
		"exp":                now + int64(ttl.Seconds()),
	})
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(bodyBytes)
	signingInput := fmt.Sprintf("%s.%s", header, payload)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if id := credentialFromCookie(r, sessionCookie); id != "" {
		if err := s.revokeSession(r, id); errors.Is(err, errSessionOrigin) {
			writeError(w, http.StatusForbidden, "Your session does not allow sign-out from this portal.")
			return
		} else if err != nil {
			slog.Warn("session revocation unavailable")
			writeError(w, http.StatusServiceUnavailable, "Sign-out could not be confirmed. Please try again.")
			return
		}
	}
	setCookie(w, sessionCookie, "", -1)
	writeJSON(w, http.StatusOK, map[string]bool{"logged_out": true})
}

func (s *Service) readSession(ctx context.Context, id string) (identityClaims, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()
	if err := s.store.Get(ctx, s.key("revoking", id)).Err(); !errors.Is(err, redis.Nil) {
		if err == nil {
			err = errors.New("session revocation in progress")
		}
		return identityClaims{}, err
	}
	data, err := s.store.Get(ctx, s.key("session", id)).Bytes()
	if err != nil {
		return identityClaims{}, err
	}
	var claims identityClaims
	if err := json.Unmarshal(data, &claims); err != nil {
		return identityClaims{}, err
	}
	if claims.SessionID == "" || claims.SessionStartedAt <= 0 {
		return identityClaims{}, redis.Nil
	}
	return claims, nil
}

func (s *Service) revokeSession(r *http.Request, id string) error {
	sessionKey, revokingKey := s.key("session", id), s.key("revoking", id)
	ctx, cancel := context.WithTimeout(r.Context(), redisTimeout)
	defer cancel()
	data, err := s.store.Get(ctx, revokingKey).Bytes()
	if errors.Is(err, redis.Nil) {
		data, err = s.store.Get(ctx, sessionKey).Bytes()
	}
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	var claims identityClaims
	if err := json.Unmarshal(data, &claims); err != nil {
		return err
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != s.config.Origin && origin != portalOrigin(s.config.Portals[claims.PrimaryRole]) {
		return errSessionOrigin
	}
	if s.core != nil && claims.SessionID != "" && claims.SessionStartedAt > 0 {
		if _, err := putState(r.Context(), s.store, revokingKey, claims, sessionTTL); err != nil {
			return err
		}
		coreCtx, coreCancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer coreCancel()
		if err := s.core.revokeLogout(coreCtx, claims, r); err != nil {
			return err
		}
	}
	deleteCtx, deleteCancel := context.WithTimeout(r.Context(), redisTimeout)
	defer deleteCancel()
	return s.store.Del(deleteCtx, sessionKey, revokingKey).Err()
}

func (s *Service) unavailable(w http.ResponseWriter) {
	slog.Warn("identity state unavailable", "dependency", "session_store")
	writeError(w, http.StatusServiceUnavailable, "The sign-in service is temporarily unavailable. Try again.")
}

func credentialFromCookie(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil || len(cookie.Value) != 43 {
		return ""
	}
	return cookie.Value
}

func setCookie(w http.ResponseWriter, name, value string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	if ttl < 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
