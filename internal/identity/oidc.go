package identity

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type oidcClient struct {
	oauth       oauth2.Config
	verifier    *oidc.IDTokenVerifier
	httpClient  *http.Client
	assurance   string
	acrClaim    string
	groupsClaim string
	roleGroups  map[string]string
}

type loginTransaction struct {
	Verifier  string `json:"verifier"`
	Nonce     string `json:"nonce"`
	StartedAt int64  `json:"started_at"`
	Portal    string `json:"portal,omitempty"`
}

type identityClaims struct {
	UserID           string   `json:"user_id,omitempty"`
	SessionID        string   `json:"sid,omitempty"`
	SessionStartedAt int64    `json:"session_started_at,omitempty"`
	SessionVersion   string   `json:"session_version,omitempty"`
	Subject          string   `json:"sub,omitempty"`
	Issuer           string   `json:"iss,omitempty"`
	TenantID         string   `json:"tenant_id"`
	Email            string   `json:"email"`
	RegID            string   `json:"reg_id,omitempty"`
	Name             string   `json:"name,omitempty"`
	GivenName        string   `json:"given_name,omitempty"`
	FamilyName       string   `json:"family_name,omitempty"`
	Nickname         string   `json:"nickname,omitempty"`
	Picture          string   `json:"picture,omitempty"`
	Assurance        string   `json:"acr,omitempty"`
	AuthTime         int64    `json:"auth_time,omitempty"`
	Groups           []string `json:"groups,omitempty"`
	PrimaryRole      string   `json:"primary_role"`
}

type providerClaims struct {
	AuthorizedParty string   `json:"azp"`
	Assurance       string   `json:"acr"`
	AuthTime        int64    `json:"auth_time"`
	Email           string   `json:"email"`
	EmailVerified   bool     `json:"email_verified"`
	Name            string   `json:"name"`
	GivenName       string   `json:"given_name"`
	FamilyName      string   `json:"family_name"`
	Nickname        string   `json:"nickname"`
	Picture         string   `json:"picture"`
	Groups          []string `json:"groups"`
}

func newOIDCClient(ctx context.Context, config Config, client *http.Client) (*oidcClient, error) {
	ctx = oidc.ClientContext(ctx, client)
	provider, err := oidc.NewProvider(ctx, config.Issuer)
	if err != nil {
		return nil, errors.New("cannot discover the configured OIDC issuer")
	}
	var metadata struct {
		JWKS string `json:"jwks_uri"`
	}
	if err := provider.Claims(&metadata); err != nil {
		return nil, errors.New("cannot read OIDC provider metadata")
	}
	endpoints := provider.Endpoint()
	endpoints.AuthStyle = oauth2.AuthStyleInHeader
	for _, raw := range []string{endpoints.AuthURL, endpoints.TokenURL, metadata.JWKS} {
		if _, err := httpsURL(raw); err != nil {
			return nil, errors.New("OIDC authorization, token and JWKS endpoints must use HTTPS")
		}
	}
	acrClaim := config.ACRClaim
	if acrClaim == "" {
		acrClaim = "acr"
	}
	groupsClaim := config.GroupsClaim
	if groupsClaim == "" {
		groupsClaim = "groups"
	}
	return &oidcClient{
		oauth: oauth2.Config{
			ClientID: config.ClientID, ClientSecret: config.ClientSecret, Endpoint: endpoints,
			RedirectURL: config.Origin + "/v1/auth/oidc/callback",
			Scopes:      []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier:   provider.VerifierContext(ctx, &oidc.Config{ClientID: config.ClientID}),
		httpClient: client, assurance: config.Assurance,
		acrClaim: acrClaim, groupsClaim: groupsClaim, roleGroups: config.RoleGroups,
	}, nil
}

func (c *oidcClient) authorizationURL(state string, tx loginTransaction) string {
	return c.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(tx.Verifier), oidc.Nonce(tx.Nonce),
		oauth2.SetAuthURLParam("acr_values", c.assurance),
		oauth2.SetAuthURLParam("max_age", "0"),
	)
}

func (c *oidcClient) exchange(ctx context.Context, code string, tx loginTransaction) (identityClaims, error) {
	ctx = oidc.ClientContext(ctx, c.httpClient)
	token, err := c.oauth.Exchange(ctx, code, oauth2.VerifierOption(tx.Verifier))
	if err != nil {
		return identityClaims{}, err
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return identityClaims{}, errors.New("missing ID token")
	}
	idToken, err := c.verifier.Verify(ctx, raw)
	if err != nil {
		return identityClaims{}, err
	}
	var claims providerClaims
	if err := idToken.Claims(&claims); err != nil {
		return identityClaims{}, err
	}
	if err := applyClaimOverrides(idToken, &claims, c.acrClaim, c.groupsClaim); err != nil {
		return identityClaims{}, err
	}
	return c.authorize(idToken, claims, tx)
}

func applyClaimOverrides(idToken *oidc.IDToken, claims *providerClaims, acrClaim, groupsClaim string) error {
	if acrClaim == "acr" && groupsClaim == "groups" {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := idToken.Claims(&raw); err != nil {
		return err
	}
	if acrClaim != "acr" {
		claims.Assurance = ""
		if v, ok := raw[acrClaim]; ok {
			if err := json.Unmarshal(v, &claims.Assurance); err != nil {
				return err
			}
		}
	}
	if groupsClaim != "groups" {
		claims.Groups = nil
		if v, ok := raw[groupsClaim]; ok {
			if err := json.Unmarshal(v, &claims.Groups); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *oidcClient) authorize(token *oidc.IDToken, claims providerClaims, tx loginTransaction) (identityClaims, error) {
	if subtle.ConstantTimeCompare([]byte(token.Nonce), []byte(tx.Nonce)) != 1 ||
		len(token.Audience) != 1 ||
		(claims.AuthorizedParty != "" && claims.AuthorizedParty != c.oauth.ClientID) ||
		claims.Assurance != c.assurance || claims.AuthTime <= 0 ||
		claims.AuthTime < tx.StartedAt-60 || claims.AuthTime > time.Now().Unix()+60 ||
		token.Subject == "" || !claims.EmailVerified || claims.Email == "" {
		return identityClaims{}, errors.New("ID token does not meet the authentication policy")
	}
	role := ""
	for _, group := range claims.Groups {
		if mapped := c.roleGroups[group]; mapped != "" {
			if role != "" && role != mapped {
				return identityClaims{}, errors.New("conflicting portal assignments")
			}
			role = mapped
		}
	}
	if role == "" {
		return identityClaims{}, errors.New("no portal assignment")
	}
	return identityClaims{
		Subject:     token.Subject,
		Issuer:      token.Issuer,
		TenantID:    "lpu-main",
		Email:       claims.Email,
		Name:        claims.Name,
		GivenName:   claims.GivenName,
		FamilyName:  claims.FamilyName,
		Nickname:    claims.Nickname,
		Picture:     claims.Picture,
		Assurance:   claims.Assurance,
		AuthTime:    claims.AuthTime,
		Groups:      claims.Groups,
		PrimaryRole: role,
	}, nil
}
