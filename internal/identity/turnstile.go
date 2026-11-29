package identity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	turnstileEndpoint = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	turnstileAction   = "login"
)

type turnstileVerifier struct {
	client   *http.Client
	endpoint string
	secret   string
	hostname string
}

func (v turnstileVerifier) verify(ctx context.Context, token, expectedAction string) (bool, error) {
	if token == "" || len(token) > 2048 {
		return false, nil
	}
	form := url.Values{"secret": {v.secret}, "response": {token}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := v.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected Siteverify status %d", resp.StatusCode)
	}
	var result struct {
		Success  bool     `json:"success"`
		Hostname string   `json:"hostname"`
		Action   string   `json:"action"`
		Errors   []string `json:"error-codes"`
	}
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 8192))
	if err := decoder.Decode(&result); err != nil {
		return false, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return false, fmt.Errorf("unexpected Siteverify response body")
	}
	for _, code := range result.Errors {
		switch code {
		case "internal-error", "invalid-input-secret", "missing-input-secret":
			return false, fmt.Errorf("Siteverify could not validate the challenge")
		}
	}
	if expectedAction == "" {
		expectedAction = turnstileAction
	}
	return result.Success && len(result.Errors) == 0 && result.Hostname == v.hostname && result.Action == expectedAction, nil
}
