package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

type coreClient struct {
	baseURL string
	secret  string
	http    *http.Client
}

type coreUserResponse struct {
	User  identityClaims `json:"user"`
	Error string         `json:"error"`
}

type coreResetIssueResponse struct {
	Issued         bool   `json:"issued"`
	OutboxID       string `json:"outbox_id"`
	ExpiresMinutes int    `json:"expires_minutes"`
	Error          string `json:"error"`
}

func newCoreClient(baseURL, secret string) *coreClient {
	if strings.TrimSpace(baseURL) == "" {
		return nil
	}
	return &coreClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		secret:  secret,
		http: &http.Client{
			Timeout: 8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func requestMeta(r *http.Request) (string, string) {
	ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))
	if ip == "" {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip = strings.TrimSpace(strings.Split(forwarded, ",")[0])
		}
	}
	return ip, strings.TrimSpace(r.UserAgent())
}

func (c *coreClient) postJSON(ctx context.Context, path string, payload any, out any) (int, string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return 0, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", c.secret)

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return resp.StatusCode, "", err
	}
	if out != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err := json.Unmarshal(body, out); err != nil {
			return resp.StatusCode, "", err
		}
	}
	var errPayload struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &errPayload)
	return resp.StatusCode, errPayload.Error, nil
}

func (c *coreClient) register(ctx context.Context, payload map[string]any) (identityClaims, int, string, error) {
	var res coreUserResponse
	code, msg, err := c.postJSON(ctx, "/internal/v1/auth/register", payload, &res)
	if err != nil {
		return identityClaims{}, http.StatusServiceUnavailable, "The institutional account service is temporarily unavailable.", err
	}
	if code != http.StatusCreated {
		return identityClaims{}, code, msg, errors.New("core registration rejected")
	}
	res.User.Assurance, res.User.AuthTime = "", 0
	return res.User, code, "", nil
}

func (c *coreClient) acceptInvitation(ctx context.Context, payload map[string]any) (identityClaims, int, string, error) {
	var res coreUserResponse
	code, msg, err := c.postJSON(ctx, "/internal/v1/auth/accept-invitation", payload, &res)
	if err != nil {
		return identityClaims{}, http.StatusServiceUnavailable, "The institutional account service is temporarily unavailable.", err
	}
	if code != http.StatusCreated {
		return identityClaims{}, code, msg, errors.New("core invitation activation rejected")
	}
	res.User.Assurance, res.User.AuthTime = "", 0
	return res.User, code, "", nil
}

func (c *coreClient) verify(ctx context.Context, payload map[string]any) (identityClaims, int, string, error) {
	var res coreUserResponse
	code, msg, err := c.postJSON(ctx, "/internal/v1/auth/verify", payload, &res)
	if err != nil {
		return identityClaims{}, http.StatusServiceUnavailable, "The institutional account service is temporarily unavailable.", err
	}
	if code != http.StatusOK {
		return identityClaims{}, code, msg, errors.New("core credential check failed")
	}
	res.User.Assurance, res.User.AuthTime = "", 0
	return res.User, code, "", nil
}

func (c *coreClient) syncOIDC(ctx context.Context, claims identityClaims, r *http.Request) (identityClaims, int, error) {
	ip, ua := requestMeta(r)
	var res coreUserResponse
	code, _, err := c.postJSON(ctx, "/internal/v1/auth/oidc-sync", map[string]any{
		"sub":          claims.Subject,
		"iss":          claims.Issuer,
		"email":        claims.Email,
		"name":         claims.Name,
		"given_name":   claims.GivenName,
		"family_name":  claims.FamilyName,
		"nickname":     claims.Nickname,
		"picture":      claims.Picture,
		"acr":          claims.Assurance,
		"auth_time":    claims.AuthTime,
		"groups":       claims.Groups,
		"primary_role": claims.PrimaryRole,
		"tenant_id":    claims.TenantID,
		"client_ip":    ip,
		"user_agent":   ua,
	}, &res)
	if err != nil {
		return claims, http.StatusServiceUnavailable, err
	}
	if code != http.StatusOK {
		return claims, code, errors.New("oidc sync rejected")
	}
	if res.User.TenantID != claims.TenantID || (res.User.PrimaryRole != claims.PrimaryRole && !isPilotSeedAccount(res.User)) {
		return claims, http.StatusForbidden, errors.New("OIDC assignment differs from Core")
	}
	res.User.Assurance, res.User.AuthTime = claims.Assurance, claims.AuthTime
	return res.User, http.StatusOK, nil
}

func (c *coreClient) requestReset(ctx context.Context, payload map[string]any) (coreResetIssueResponse, int, error) {
	var res coreResetIssueResponse
	code, _, err := c.postJSON(ctx, "/internal/v1/auth/password-reset/request", payload, &res)
	return res, code, err
}

func (c *coreClient) confirmReset(ctx context.Context, payload map[string]any) (int, string, error) {
	code, msg, err := c.postJSON(ctx, "/internal/v1/auth/password-reset/confirm", payload, nil)
	return code, msg, err
}

func (c *coreClient) revokeLogout(ctx context.Context, claims identityClaims, r *http.Request) error {
	ip, ua := requestMeta(r)
	var response struct {
		Revoked bool `json:"revoked"`
	}
	status, _, err := c.postJSON(ctx, "/internal/v1/auth/logout", map[string]any{
		"sid":         claims.SessionID,
		"user_id":     claims.UserID,
		"email":       claims.Email,
		"ttl_seconds": int(sessionTTL.Seconds()),
		"client_ip":   ip,
		"user_agent":  ua,
	}, &response)
	if err != nil {
		return err
	}
	if status != http.StatusOK || !response.Revoked {
		return errors.New("core session revocation was rejected")
	}
	return nil
}

func (c *coreClient) validatePortalToken(ctx context.Context, token string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/auth/session/", nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.http.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		var result struct {
			Authenticated bool `json:"authenticated"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&result); err != nil {
			return false, err
		}
		return result.Authenticated, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return false, nil
	default:
		return false, errors.New("core session validation unavailable")
	}
}

func (c *coreClient) ready(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/readyz", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return errors.New("Core is not ready")
	}
	return nil
}

func (c *coreClient) recordAudit(ctx context.Context, eventType, outcome, email, role, provider, detail string, r *http.Request) {
	if c == nil {
		return
	}
	ip, ua := requestMeta(r)
	_, _, _ = c.postJSON(ctx, "/internal/v1/auth/audit", map[string]any{
		"event_type": eventType,
		"outcome":    outcome,
		"email":      email,
		"role":       role,
		"provider":   provider,
		"detail":     detail,
		"client_ip":  ip,
		"user_agent": ua,
	}, nil)
}
