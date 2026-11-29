package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Claims struct {
	Subject     string   `json:"sub"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name,omitempty"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	PrimaryRole string   `json:"primary_role,omitempty"`
	IssuedAt    int64    `json:"iat"`
	ExpiresAt   int64    `json:"exp"`
}

type LoginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
	PortalHint string `json:"portal_hint"`
	Remember   bool   `json:"remember"`
}

type RegisterRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	RegID       string `json:"reg_id"`
	Password    string `json:"password"`
	PortalHint  string `json:"portal_hint"`
	DPDPConsent bool   `json:"dpdp_consent"`
}

type ForgotPasswordRequest struct {
	Identifier string `json:"identifier"`
}

type ResetPasswordRequest struct {
	Identifier  string `json:"identifier"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

type AuthUserView struct {
	UserID      string   `json:"user_id"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	RegID       string   `json:"reg_id"`
	Roles       []string `json:"roles"`
	PrimaryRole string   `json:"primary_role"`
}

type AuthSessionResponse struct {
	AccessToken string       `json:"access_token"`
	TokenType   string       `json:"token_type"`
	ExpiresIn   int64        `json:"expires_in"`
	TenantID    string       `json:"tenant_id"`
	User        AuthUserView `json:"user"`
	RedirectURL string       `json:"redirect_url"`
	PortalBase  string       `json:"portal_base"`
}

const SessionCookieName = "cs_access_token"

type Service struct {
	secretKey []byte
	store     *UserStore
	portals   PortalConfig
}

func NewService(secret string) *Service {
	return &Service{
		secretKey: []byte(secret),
		store:     NewSeededUserStore(),
		portals:   LoadPortalConfig(),
	}
}

func (s *Service) SignToken(c Claims) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)

	unsignedToken := fmt.Sprintf("%s.%s", header, payload)
	h := hmac.New(sha256.New, s.secretKey)
	h.Write([]byte(unsignedToken))
	sig := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	return fmt.Sprintf("%s.%s", unsignedToken, sig), nil
}

func (s *Service) VerifyToken(tokenStr string) (*Claims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed jwt")
	}

	unsignedToken := fmt.Sprintf("%s.%s", parts[0], parts[1])
	h := hmac.New(sha256.New, s.secretKey)
	h.Write([]byte(unsignedToken))
	expectedSig := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, errors.New("invalid signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid payload encoding")
	}

	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("invalid claims format")
	}

	if time.Now().Unix() >= claims.ExpiresAt {
		return nil, errors.New("token expired")
	}

	return &claims, nil
}

func (s *Service) buildSessionResponse(acc *Account, ttl time.Duration) (AuthSessionResponse, error) {
	now := time.Now()
	claims := Claims{
		Subject:     acc.UserID,
		TenantID:    acc.TenantID,
		Name:        acc.Name,
		Email:       acc.Email,
		Roles:       acc.Roles,
		PrimaryRole: acc.PrimaryRole,
		IssuedAt:    now.Unix(),
		ExpiresAt:   now.Add(ttl).Unix(),
	}

	tokenStr, err := s.SignToken(claims)
	if err != nil {
		return AuthSessionResponse{}, err
	}

	portalBase := s.portals.DestinationForRole(acc.PrimaryRole)
	frag := url.Values{}
	frag.Set("cs_token", tokenStr)
	frag.Set("cs_role", acc.PrimaryRole)
	redirectURL := fmt.Sprintf("%s#%s", portalBase, frag.Encode())

	return AuthSessionResponse{
		AccessToken: tokenStr,
		TokenType:   "Bearer",
		ExpiresIn:   int64(ttl.Seconds()),
		TenantID:    acc.TenantID,
		User: AuthUserView{
			UserID:      acc.UserID,
			TenantID:    acc.TenantID,
			Name:        acc.Name,
			Email:       acc.Email,
			RegID:       acc.RegID,
			Roles:       acc.Roles,
			PrimaryRole: acc.PrimaryRole,
		},
		RedirectURL: redirectURL,
		PortalBase:  portalBase,
	}, nil
}

func setSessionCookie(w http.ResponseWriter, token string, maxAgeSeconds int) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAgeSeconds,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (s *Service) HandleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req LoginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	acc, err := s.store.Authenticate(req.Identifier, req.Password)
	if err != nil {
		status := http.StatusUnauthorized
		if errors.Is(err, ErrAuthBusy) {
			status = http.StatusServiceUnavailable
		}
		writeJSONError(w, status, err.Error())
		return
	}

	ttl := 2 * time.Hour
	if req.Remember {
		ttl = 24 * time.Hour
	}

	resp, err := s.buildSessionResponse(acc, ttl)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to sign token")
		return
	}

	setSessionCookie(w, resp.AccessToken, int(ttl.Seconds()))
	json.NewEncoder(w).Encode(resp)
}

func (s *Service) HandleRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req RegisterRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !req.DPDPConsent {
		writeJSONError(w, http.StatusBadRequest, "privacy consent is required to create an account")
		return
	}

	acc, err := s.store.Register(req.Name, req.Email, req.RegID, req.Password, req.PortalHint)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrAccountExists) {
			status = http.StatusConflict
		}
		if errors.Is(err, ErrAuthBusy) {
			status = http.StatusServiceUnavailable
		}
		writeJSONError(w, status, err.Error())
		return
	}

	ttl := 2 * time.Hour
	resp, err := s.buildSessionResponse(acc, ttl)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to sign token")
		return
	}

	setSessionCookie(w, resp.AccessToken, int(ttl.Seconds()))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (s *Service) HandleLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	setSessionCookie(w, "", -1)
	json.NewEncoder(w).Encode(map[string]bool{"logged_out": true})
}

func (s *Service) HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req ForgotPasswordRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Identifier) == "" {
		writeJSONError(w, http.StatusBadRequest, "enter your registration number or university email")
		return
	}

	code, masked, ttl, ok := s.store.RequestPasswordReset(req.Identifier)
	resp := map[string]any{
		"ok":      true,
		"message": "If an institutional account matches those details, a 6-digit recovery code is ready.",
	}
	if ok {
		resp["dev_preview_code"] = code
		resp["masked_email"] = masked
		resp["expires_in_seconds"] = int(ttl.Seconds())
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *Service) HandleResetPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req ResetPasswordRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Identifier) == "" || len(req.NewPassword) < 8 {
		writeJSONError(w, http.StatusBadRequest, "enter your recovery code and a new password of at least 8 characters")
		return
	}
	if err := s.store.CompletePasswordReset(req.Identifier, req.Code, req.NewPassword); err != nil {
		writeJSONError(w, http.StatusBadRequest, "The recovery code is invalid or expired. Request a new code and try again.")
		return
	}
	json.NewEncoder(w).Encode(map[string]bool{"reset": true})
}

func extractTokenFromRequest(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}
	if cookie, err := r.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	return ""
}

func (s *Service) HandleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	tokenStr := extractTokenFromRequest(r)
	if tokenStr == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"authenticated": false})
		return
	}

	claims, err := s.VerifyToken(tokenStr)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"authenticated": false, "error": err.Error()})
		return
	}

	role := claims.PrimaryRole
	if role == "" && len(claims.Roles) > 0 {
		role = claims.Roles[0]
	}

	json.NewEncoder(w).Encode(map[string]any{
		"authenticated": true,
		"claims":        claims,
		"redirect_url":  s.portals.DestinationForRole(role),
	})
}

func (s *Service) HandlePortalsInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"public_site_url": s.portals.PublicSiteURL,
		"destinations":    s.portals.Destinations,
	})
}

func (s *Service) HandleValidateToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	tokenStr := extractTokenFromRequest(r)
	if tokenStr == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "missing token"})
		return
	}

	claims, err := s.VerifyToken(tokenStr)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error(), "valid": "false"})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"valid":  true,
		"claims": claims,
	})
}
