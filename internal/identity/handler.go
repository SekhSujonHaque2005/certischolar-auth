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
	}, nil
}

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/auth/oidc/start", s.start)
	mux.HandleFunc("GET /v1/auth/oidc/callback", s.callback)
	mux.HandleFunc("GET /v1/auth/session", s.session)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
}

func (s *Service) key(kind, credential string) string {
	return stateKey(kind, s.config.Origin+"\x00"+s.config.Issuer+"\x00"+s.config.ClientID+"\x00"+credential)
}

func (s *Service) start(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token string `json:"turnstile_token"`
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	body.DisallowUnknownFields()
	if mediaType != "application/json" || body.Decode(&input) != nil || body.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "Invalid sign-in request.")
		return
	}

	verified, err := s.turnstile.verify(r.Context(), input.Token)
	if err != nil {
		slog.Warn("sign-in unavailable", "dependency", "turnstile")
		writeError(w, http.StatusServiceUnavailable, "Verification is temporarily unavailable. Try again.")
		return
	}
	if !verified {
		writeError(w, http.StatusForbidden, "Complete the security check and try again.")
		return
	}
	claimed, err := putState(r.Context(), s.store, s.key("challenge", input.Token), true, transactionTTL)
	if err != nil {
		s.unavailable(w)
		return
	}
	if !claimed {
		writeError(w, http.StatusForbidden, "Complete a new security check and try again.")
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
	if previous := credentialFromCookie(r, sessionCookie); previous != "" {
		if err := deleteState(r.Context(), s.store, s.key("session", previous)); err != nil {
			slog.Warn("sign-in unavailable", "dependency", "session_store")
			redirect("/login?signin=unavailable")
			return
		}
	}
	var randomID [32]byte
	rand.Read(randomID[:])
	sessionID := base64.RawURLEncoding.EncodeToString(randomID[:])
	created, err := putState(r.Context(), s.store, s.key("session", sessionID), claims, sessionTTL)
	if err != nil || !created {
		slog.Warn("sign-in unavailable", "dependency", "session_store")
		redirect("/login?signin=unavailable")
		return
	}
	setCookie(w, sessionCookie, sessionID, sessionTTL)
	slog.Info("sign-in completed", "role", claims.PrimaryRole)
	redirect("/login")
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
		"authenticated": true, "claims": claims, "redirect_url": destination,
	})
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if id := credentialFromCookie(r, sessionCookie); id != "" {
		if err := deleteState(r.Context(), s.store, s.key("session", id)); err != nil {
			s.unavailable(w)
			return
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
