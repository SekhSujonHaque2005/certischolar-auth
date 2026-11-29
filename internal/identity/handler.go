package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

const (
	flowCookie    = "__Host-cs_oidc"
	sessionCookie = "__Host-cs_session"
)

type Service struct {
	config    Config
	store     stateStore
	turnstile turnstileVerifier
	oidc      *oidcClient
	core      *coreClient
	mailer    *resendMailer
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
		mailer:    newResendMailer(config.ResendAPIKey, config.ResendFrom, config.Origin),
	}, nil
}

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/auth/oidc/start", s.start)
	mux.HandleFunc("GET /v1/auth/oidc/callback", s.callback)
	mux.HandleFunc("GET /v1/auth/session", s.session)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
	if s.core != nil {
		mux.HandleFunc("POST /v1/auth/login", s.login)
		mux.HandleFunc("POST /v1/auth/register", s.register)
		mux.HandleFunc("POST /v1/auth/password/forgot", s.forgotPassword)
		mux.HandleFunc("POST /v1/auth/password/reset", s.resetPassword)
	}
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

func (s *Service) establishSession(w http.ResponseWriter, r *http.Request, claims identityClaims) (string, int) {
	if previous := credentialFromCookie(r, sessionCookie); previous != "" {
		if err := deleteState(r.Context(), s.store, s.key("session", previous)); err != nil {
			slog.Warn("sign-in unavailable", "dependency", "session_store")
			return "", http.StatusServiceUnavailable
		}
	}
	var randomID [32]byte
	rand.Read(randomID[:])
	sessionID := base64.RawURLEncoding.EncodeToString(randomID[:])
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
		Token string `json:"turnstile_token"`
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
	tx := loginTransaction{Verifier: oauth2.GenerateVerifier(), Nonce: oauth2.GenerateVerifier(), StartedAt: time.Now().Unix()}
	created, err := putState(r.Context(), s.store, s.key("flow", state), tx, transactionTTL)
	if err != nil || !created {
		s.unavailable(w)
		return
	}
	setCookie(w, flowCookie, state, transactionTTL)
	writeJSON(w, http.StatusOK, map[string]string{"authorization_url": s.oidc.authorizationURL(state, tx)})
}

func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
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
	code := r.URL.Query().Get("code")
	if code == "" || r.URL.Query().Has("error") || json.Unmarshal(data, &tx) != nil {
		redirect("/login?signin=failed")
		return
	}

	claims, err := s.oidc.exchange(r.Context(), code, tx)
	if err != nil {
		slog.Warn("sign-in denied", "stage", "oidc_callback")
		redirect("/login?signin=failed")
		return
	}
	if s.core != nil {
		synced, syncCode, syncErr := s.core.syncOIDC(r.Context(), claims, r)
		if syncErr != nil {
			if syncCode == http.StatusServiceUnavailable {
				slog.Warn("sign-in unavailable", "dependency", "core_identity")
				redirect("/login?signin=unavailable")
			} else {
				slog.Warn("sign-in denied", "stage", "core_oidc_sync")
				redirect("/login?signin=failed")
			}
			return
		}
		claims = synced
	}
	if _, status := s.establishSession(w, r, claims); status != http.StatusOK {
		redirect("/login?signin=unavailable")
		return
	}
	slog.Info("sign-in completed", "role", claims.PrimaryRole)
	redirect("/login")
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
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
	destination, status := s.establishSession(w, r, claims)
	if status != http.StatusOK {
		s.unavailable(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true, "user": claims, "claims": claims, "redirect_url": destination,
	})
}

func (s *Service) register(w http.ResponseWriter, r *http.Request) {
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
		"name":       input.Name,
		"reg_id":     input.RegID,
		"email":      input.Email,
		"password":   input.Password,
		"role":       role,
		"client_ip":  ip,
		"user_agent": ua,
	})
	if err != nil {
		if msg == "" {
			msg = "Could not create your account. Please verify your details."
		}
		writeError(w, code, msg)
		return
	}
	destination, status := s.establishSession(w, r, claims)
	if status != http.StatusOK {
		s.unavailable(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"authenticated": true, "user": claims, "claims": claims, "redirect_url": destination,
	})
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
	issued, code, err := s.core.requestReset(r.Context(), map[string]any{
		"identifier": input.Identifier,
		"client_ip":  ip,
		"user_agent": ua,
	})
	if err != nil || code >= 500 {
		writeError(w, http.StatusServiceUnavailable, "Password recovery is temporarily unavailable. Try again.")
		return
	}
	if issued.Issued {
		if s.mailer == nil {
			slog.Warn("password recovery email skipped", "reason", "mailer_unconfigured")
		} else if err := s.mailer.sendResetCode(r.Context(), issued.Email, issued.Name, issued.Code, issued.ExpiresMinutes); err != nil {
			slog.Warn("password recovery email failed", "error", err)
			writeError(w, http.StatusServiceUnavailable, "Could not deliver recovery email right now. Try again.")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sent":    true,
		"message": "If an active account matches that ID or email, a 6-digit recovery code has been emailed.",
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
	ctx, cancel := context.WithTimeout(r.Context(), redisTimeout)
	defer cancel()
	data, err := s.store.Get(ctx, s.key("session", id)).Bytes()
	if errors.Is(err, redis.Nil) {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	var claims identityClaims
	if err != nil || json.Unmarshal(data, &claims) != nil {
		s.unavailable(w)
		return
	}
	destination, allowed := s.config.Portals[claims.PrimaryRole]
	if !allowed {
		setCookie(w, sessionCookie, "", -1)
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"authenticated": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true, "claims": claims, "user": claims, "redirect_url": destination,
	})
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if id := credentialFromCookie(r, sessionCookie); id != "" {
		var claims identityClaims
		ctx, cancel := context.WithTimeout(r.Context(), redisTimeout)
		if data, err := s.store.Get(ctx, s.key("session", id)).Bytes(); err == nil {
			_ = json.Unmarshal(data, &claims)
		}
		cancel()
		if err := deleteState(r.Context(), s.store, s.key("session", id)); err != nil {
			s.unavailable(w)
			return
		}
		if claims.Email != "" {
			s.core.recordAudit(r.Context(), "LOGOUT", "success", claims.Email, claims.PrimaryRole, "session", "User signed out.", r)
		}
	}
	setCookie(w, sessionCookie, "", -1)
	writeJSON(w, http.StatusOK, map[string]bool{"logged_out": true})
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
