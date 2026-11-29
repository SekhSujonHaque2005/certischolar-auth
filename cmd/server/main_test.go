package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDevEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env.development")
	content := "# comment\n\nTURNSTILE_SITE_KEY='test-key'\nPUBLIC_SITE_URL=\"http://localhost:5173\"\nAUTH_MODE=production\nEXISTING_VAR=from-file\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("TURNSTILE_SITE_KEY", "")
	t.Setenv("PUBLIC_SITE_URL", "")
	t.Setenv("AUTH_MODE", "development")
	t.Setenv("EXISTING_VAR", "from-shell")

	loadDevEnv(envPath)

	if got := os.Getenv("TURNSTILE_SITE_KEY"); got != "test-key" {
		t.Fatalf("TURNSTILE_SITE_KEY = %q, want test-key", got)
	}
	if got := os.Getenv("PUBLIC_SITE_URL"); got != "http://localhost:5173" {
		t.Fatalf("PUBLIC_SITE_URL = %q, want http://localhost:5173", got)
	}
	if got := os.Getenv("AUTH_MODE"); got != "development" {
		t.Fatalf("AUTH_MODE = %q, want development", got)
	}
	if got := os.Getenv("EXISTING_VAR"); got != "from-shell" {
		t.Fatalf("EXISTING_VAR = %q, want from-shell", got)
	}
}
