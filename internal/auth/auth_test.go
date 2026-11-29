package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginAndRoleRedirects(t *testing.T) {
	svc := NewService("test-secret-2026")

	cases := []struct {
		identifier string
		password   string
		wantRole   string
		wantBase   string
	}{
		{"student@lpu.in", "Scholar@2026", "student", "http://localhost:3001"},
		{"12204819", "Scholar@2026", "student", "http://localhost:3001"},
		{"reviewer@lpu.in", "Reviewer@2026", "reviewer", "http://localhost:3002"},
		{"EMP-COM-201", "Committee@2026", "committee", "http://localhost:3003"},
		{"admin@lpu.in", "Admin@2026", "admin", "http://localhost:3004"},
		{"partner@tatatrusts.org", "Partner@2026", "agency", "http://localhost:3005"},
	}

	for _, tc := range cases {
		body, _ := json.Marshal(LoginRequest{
			Identifier: tc.identifier,
			Password:   tc.password,
		})
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		svc.HandleLogin(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("login %s expected 200, got %d (%s)", tc.identifier, rec.Code, rec.Body.String())
		}

		var resp AuthSessionResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode login response: %v", err)
		}

		if resp.User.PrimaryRole != tc.wantRole {
			t.Fatalf("login %s role got %q, want %q", tc.identifier, resp.User.PrimaryRole, tc.wantRole)
		}
		if resp.PortalBase != tc.wantBase {
			t.Fatalf("login %s portal base got %q, want %q", tc.identifier, resp.PortalBase, tc.wantBase)
		}
		if !strings.HasPrefix(resp.RedirectURL, tc.wantBase+"#") || !strings.Contains(resp.RedirectURL, "cs_token=") {
			t.Fatalf("login %s unexpected redirect url %q", tc.identifier, resp.RedirectURL)
		}

		claims, err := svc.VerifyToken(resp.AccessToken)
		if err != nil {
			t.Fatalf("verify issued JWT for %s: %v", tc.identifier, err)
		}
		if len(claims.Roles) != 1 || claims.Roles[0] != tc.wantRole {
			t.Fatalf("JWT roles mismatch for %s: %v", tc.identifier, claims.Roles)
		}
	}
}

func TestInvalidLoginRejected(t *testing.T) {
	svc := NewService("test-secret-2026")
	body, _ := json.Marshal(LoginRequest{
		Identifier: "student@lpu.in",
		Password:   "WrongPassword123",
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	svc.HandleLogin(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", rec.Code)
	}
}

func TestRegisterEnforcesConsentAndRoleBoundary(t *testing.T) {
	svc := NewService("test-secret-2026")

	// Missing DPDP consent -> 400
	noConsent, _ := json.Marshal(RegisterRequest{
		Name:        "Test Scholar",
		Email:       "newscholar@lpu.in",
		RegID:       "12209999",
		Password:    "StrongPass@2026",
		PortalHint:  "student",
		DPDPConsent: false,
	})
	req1 := httptest.NewRequest(http.MethodPost, "/v1/auth/register", bytes.NewReader(noConsent))
	rec1 := httptest.NewRecorder()
	svc.HandleRegister(rec1, req1)
	if rec1.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when dpdp_consent is false, got %d", rec1.Code)
	}

	// Attempt to self-register with portal_hint=admin must still restrict to student
	adminAttempt, _ := json.Marshal(RegisterRequest{
		Name:        "Attempt Escalate",
		Email:       "escalate@lpu.in",
		RegID:       "12208888",
		Password:    "StrongPass@2026",
		PortalHint:  "admin",
		DPDPConsent: true,
	})
	req2 := httptest.NewRequest(http.MethodPost, "/v1/auth/register", bytes.NewReader(adminAttempt))
	rec2 := httptest.NewRecorder()
	svc.HandleRegister(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid registration, got %d (%s)", rec2.Code, rec2.Body.String())
	}

	var resp AuthSessionResponse
	if err := json.NewDecoder(rec2.Body).Decode(&resp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if resp.User.PrimaryRole != "student" {
		t.Fatalf("self-registration leaked role %q instead of student", resp.User.PrimaryRole)
	}
	if resp.PortalBase != "http://localhost:3001" {
		t.Fatalf("expected student portal redirect, got %q", resp.PortalBase)
	}

	// Validate via session endpoint with Bearer token
	sessReq := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	sessReq.Header.Set("Authorization", "Bearer "+resp.AccessToken)
	sessRec := httptest.NewRecorder()
	svc.HandleSession(sessRec, sessReq)
	if sessRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on session check, got %d", sessRec.Code)
	}
}

func TestForgotAndResetPassword(t *testing.T) {
	svc := NewService("test-secret-2026")

	// Unknown user still gets generic 200 without preview code
	unknownBody, _ := json.Marshal(ForgotPasswordRequest{Identifier: "nobody@lpu.in"})
	unknownReq := httptest.NewRequest(http.MethodPost, "/v1/auth/password/forgot", bytes.NewReader(unknownBody))
	unknownRec := httptest.NewRecorder()
	svc.HandleForgotPassword(unknownRec, unknownReq)
	if unknownRec.Code != http.StatusOK {
		t.Fatalf("unknown forgot expected 200, got %d", unknownRec.Code)
	}
	var unknownResp map[string]any
	_ = json.NewDecoder(unknownRec.Body).Decode(&unknownResp)
	if _, hasCode := unknownResp["dev_preview_code"]; hasCode {
		t.Fatal("unknown account must not receive a preview code")
	}

	// Known user gets 6-digit preview code
	forgotBody, _ := json.Marshal(ForgotPasswordRequest{Identifier: "12204819"})
	forgotReq := httptest.NewRequest(http.MethodPost, "/v1/auth/password/forgot", bytes.NewReader(forgotBody))
	forgotRec := httptest.NewRecorder()
	svc.HandleForgotPassword(forgotRec, forgotReq)
	if forgotRec.Code != http.StatusOK {
		t.Fatalf("forgot expected 200, got %d", forgotRec.Code)
	}
	var forgotResp struct {
		Code string `json:"dev_preview_code"`
	}
	if err := json.NewDecoder(forgotRec.Body).Decode(&forgotResp); err != nil || len(forgotResp.Code) != 6 {
		t.Fatalf("expected 6-digit dev preview code, got %q (%v)", forgotResp.Code, err)
	}

	// Wrong code rejected
	badReset, _ := json.Marshal(ResetPasswordRequest{
		Identifier:  "student@lpu.in",
		Code:        "999999",
		NewPassword: "Updated@2026",
	})
	badReq := httptest.NewRequest(http.MethodPost, "/v1/auth/password/reset", bytes.NewReader(badReset))
	badRec := httptest.NewRecorder()
	svc.HandleResetPassword(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("wrong reset code expected 400, got %d", badRec.Code)
	}

	// Valid code updates password
	okReset, _ := json.Marshal(ResetPasswordRequest{
		Identifier:  "student@lpu.in",
		Code:        forgotResp.Code,
		NewPassword: "Updated@2026",
	})
	okReq := httptest.NewRequest(http.MethodPost, "/v1/auth/password/reset", bytes.NewReader(okReset))
	okRec := httptest.NewRecorder()
	svc.HandleResetPassword(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid reset expected 200, got %d (%s)", okRec.Code, okRec.Body.String())
	}

	// Reusing single-use code rejected
	reuseReq := httptest.NewRequest(http.MethodPost, "/v1/auth/password/reset", bytes.NewReader(okReset))
	reuseRec := httptest.NewRecorder()
	svc.HandleResetPassword(reuseRec, reuseReq)
	if reuseRec.Code != http.StatusBadRequest {
		t.Fatalf("reused reset code expected 400, got %d", reuseRec.Code)
	}

	// Old password fails, new password succeeds
	oldLogin, _ := json.Marshal(LoginRequest{Identifier: "student@lpu.in", Password: "Scholar@2026"})
	oldReq := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(oldLogin))
	oldRec := httptest.NewRecorder()
	svc.HandleLogin(oldRec, oldReq)
	if oldRec.Code != http.StatusUnauthorized {
		t.Fatalf("old password expected 401, got %d", oldRec.Code)
	}

	newLogin, _ := json.Marshal(LoginRequest{Identifier: "student@lpu.in", Password: "Updated@2026"})
	newReq := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(newLogin))
	newRec := httptest.NewRecorder()
	svc.HandleLogin(newRec, newReq)
	if newRec.Code != http.StatusOK {
		t.Fatalf("new password expected 200, got %d", newRec.Code)
	}
}
