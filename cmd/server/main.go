package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/certischolar/certischolar-auth/internal/auth"
	"github.com/certischolar/certischolar-auth/internal/identity"
	"github.com/certischolar/certischolar-auth/internal/tenant"
	"github.com/certischolar/certischolar-auth/internal/web"
	"github.com/redis/go-redis/v9"
)

func registerHealth(mux *http.ServeMux, ready func(context.Context) error) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":    "UP",
			"service":   "certischolar-auth",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		ok := ready(ctx) == nil
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		json.NewEncoder(w).Encode(map[string]bool{"ready": ok})
	})
}

// loadDevEnv populates unset local preview variables from path without overriding AUTH_MODE.
func loadDevEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && ((val[0] == '\'' && val[len(val)-1] == '\'') || (val[0] == '"' && val[len(val)-1] == '"')) {
			val = val[1 : len(val)-1]
		}
		if key == "" || key == "AUTH_MODE" || os.Getenv(key) != "" {
			continue
		}
		os.Setenv(key, val)
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Warning reading %s: %v", path, err)
	}
}

func registerDevelopment(mux *http.ServeMux) {
	loadDevEnv(".env.development")
	var key [32]byte
	rand.Read(key[:])
	service := auth.NewService(base64.RawURLEncoding.EncodeToString(key[:]))
	mux.HandleFunc("POST /v1/auth/login", service.HandleLogin)
	mux.HandleFunc("POST /v1/auth/register", service.HandleRegister)
	mux.HandleFunc("POST /v1/auth/password/forgot", service.HandleForgotPassword)
	mux.HandleFunc("POST /v1/auth/password/reset", service.HandleResetPassword)
	mux.HandleFunc("POST /v1/auth/logout", service.HandleLogout)
	mux.HandleFunc("GET /v1/auth/session", service.HandleSession)
	mux.HandleFunc("GET /v1/auth/portals", service.HandlePortalsInfo)
	mux.HandleFunc("POST /v1/auth/validate", service.HandleValidateToken)
	web.RegisterRoutes(mux)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	address, origin := ":"+port, ""
	var portalOrigins []string
	switch os.Getenv("AUTH_MODE") {
	case "development":
		address = "127.0.0.1:" + port
		registerHealth(mux, func(context.Context) error { return nil })
		registerDevelopment(mux)
		log.Print("Local preview mode is active")
	case "", "production":
		config, err := identity.LoadConfig()
		if err != nil {
			log.Fatal(err)
		}
		store := redis.NewClient(config.Redis)
		defer store.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		service, err := identity.NewService(ctx, config, store)
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		registerHealth(mux, func(ctx context.Context) error {
			if err := store.Ping(ctx).Err(); err != nil {
				return err
			}
			return service.CoreReady(ctx)
		})
		service.RegisterRoutes(mux)
		if config.CoreURL != "" {
			web.RegisterHybridRoutes(mux, config.SiteKey, config.PublicSiteURL)
		} else {
			web.RegisterIdentityRoutes(mux, config.SiteKey, config.PublicSiteURL, config.RecoveryURL)
		}
		origin = config.Origin
		portalOrigins = config.PortalOrigins()
	default:
		log.Fatal("AUTH_MODE must be production or development")
	}
	if override := os.Getenv("AUTH_LISTEN_ADDR"); override != "" {
		address = override
	}

	server := &http.Server{
		Addr:              address,
		Handler:           tenant.Middleware(mux, origin, portalOrigins...),
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 * 1024,
	}

	go func() {
		log.Printf("[CertiScholar-Auth] Server listening on %s", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("[CertiScholar-Auth] Initiating graceful shutdown...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced shutdown error: %v", err)
	}
	log.Println("[CertiScholar-Auth] Server stopped cleanly.")
}
