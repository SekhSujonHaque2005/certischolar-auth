package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultResendEndpoint = "https://api.resend.com/emails"

type resendMailer struct {
	apiKey     string
	from       string
	authOrigin string
	endpoint   string
	http       *http.Client
}

func newResendMailer(apiKey, from, authOrigin string) *resendMailer {
	if strings.TrimSpace(apiKey) == "" {
		return nil
	}
	return &resendMailer{
		apiKey:     strings.TrimSpace(apiKey),
		from:       from,
		authOrigin: strings.TrimRight(authOrigin, "/"),
		endpoint:   defaultResendEndpoint,
		http:       &http.Client{Timeout: 6 * time.Second},
	}
}

func (m *resendMailer) sendResetCode(ctx context.Context, toEmail, fullName, code string, ttlMinutes int) error {
	if m == nil {
		return errors.New("email delivery not configured")
	}
	resetURL := fmt.Sprintf(
		"%s/reset-password?email=%s&code=%s",
		m.authOrigin,
		url.QueryEscape(toEmail),
		url.QueryEscape(code),
	)
	greeting := html.EscapeString(strings.TrimSpace(fullName))
	if greeting == "" {
		greeting = "Scholar"
	}

	htmlBody := fmt.Sprintf(
		`<div style="font-family:Arial,sans-serif;max-width:520px;margin:0 auto;color:#16171b;">
		<h2 style="margin-bottom:8px;">CertiScholar Password Recovery</h2>
		<p>Hello %s,</p>
		<p>Use this 6-digit verification code within %d minutes to reset your CertiScholar password:</p>
		<p style="font-size:28px;font-weight:700;letter-spacing:6px;background:#f7f7f7;padding:14px 18px;border-radius:10px;display:inline-block;">%s</p>
		<p><a href="%s" style="color:#ff5a2b;font-weight:600;">Open Password Reset Form</a></p>
		<p style="font-size:12px;color:#5d5d63;">If you did not request this, you can safely ignore this email.</p>
		</div>`,
		greeting,
		ttlMinutes,
		html.EscapeString(code),
		html.EscapeString(resetURL),
	)
	textBody := fmt.Sprintf(
		"CertiScholar Password Recovery\n\nCode: %s (expires in %d minutes)\nReset link: %s\n",
		code, ttlMinutes, resetURL,
	)

	payload, err := json.Marshal(map[string]any{
		"from":    m.from,
		"to":      []string{toEmail},
		"subject": "Your CertiScholar password recovery code",
		"html":    htmlBody,
		"text":    textBody,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend API returned status %d", resp.StatusCode)
	}
	return nil
}
