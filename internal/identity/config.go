package identity

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Origin          string
	Hostname        string
	SiteKey         string
	TurnstileKey    string
	Issuer          string
	ClientID        string
	ClientSecret    string
	Assurance       string
	ACRClaim        string
	GroupsClaim     string
	RoleGroups      map[string]string
	PublicSiteURL   string
	RecoveryURL     string
	CoreURL         string
	CoreSecret      string
	PortalJWTSecret string
	Portals         map[string]string
	Redis           *redis.Options
}

func LoadConfig() (Config, error) {
	required := []string{
		"AUTH_PUBLIC_ORIGIN", "TURNSTILE_SITE_KEY", "TURNSTILE_SECRET_KEY",
		"OIDC_ISSUER", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_REQUIRED_ACR",
		"OIDC_ROLE_GROUPS", "AUTH_REDIS_URL", "PUBLIC_SITE_URL",
	}
	settings := make(map[string]string, len(required))
	for _, name := range required {
		value, err := readSetting(name)
		if err != nil {
			return Config{}, err
		}
		if value == "" {
			return Config{}, fmt.Errorf("%s is required in production", name)
		}
		settings[name] = value
	}

	origin, err := httpsURL(settings["AUTH_PUBLIC_ORIGIN"])
	if err != nil || origin.Path != "" || origin.Port() != "" ||
		origin.Host != strings.ToLower(origin.Host) {
		return Config{}, errors.New("AUTH_PUBLIC_ORIGIN must be an HTTPS origin with a lowercase hostname and no port or trailing slash")
	}
	if _, err := httpsURL(settings["OIDC_ISSUER"]); err != nil {
		return Config{}, errors.New("OIDC_ISSUER must be an HTTPS URL")
	}
	if _, err := httpsURL(settings["PUBLIC_SITE_URL"]); err != nil {
		return Config{}, errors.New("PUBLIC_SITE_URL must be an HTTPS URL")
	}
	// Cloudflare's published dummy keys work on every hostname and belong only in tests.
	if isTurnstileTestKey(settings["TURNSTILE_SITE_KEY"]) {
		return Config{}, errors.New("Turnstile test site keys are forbidden in production")
	}
	if isTurnstileTestKey(settings["TURNSTILE_SECRET_KEY"]) {
		return Config{}, errors.New("Turnstile test secret keys are forbidden in production")
	}
	options, err := redis.ParseURL(settings["AUTH_REDIS_URL"])
	if err != nil || options.TLSConfig == nil || options.TLSConfig.InsecureSkipVerify || options.Password == "" {
		return Config{}, errors.New("AUTH_REDIS_URL must use verified TLS and Redis authentication")
	}
	options.TLSConfig.MinVersion = tls.VersionTLS12
	options.DialTimeout = redisTimeout
	options.ReadTimeout = redisTimeout
	options.WriteTimeout = redisTimeout
	options.ContextTimeoutEnabled = true
	// Never retry a command whose outcome may be unknown, especially GETDEL.
	options.MaxRetries = -1

	var groups map[string]string
	if err := json.Unmarshal([]byte(settings["OIDC_ROLE_GROUPS"]), &groups); err != nil || len(groups) == 0 {
		return Config{}, errors.New("OIDC_ROLE_GROUPS must map IdP group identifiers to CertiScholar roles")
	}
	portals := make(map[string]string)
	for group, role := range groups {
		switch role {
		case "student", "reviewer", "committee", "admin", "agency":
		default:
			return Config{}, errors.New("OIDC_ROLE_GROUPS contains an unknown CertiScholar role")
		}
		if strings.TrimSpace(group) == "" {
			return Config{}, errors.New("OIDC_ROLE_GROUPS contains an empty group identifier")
		}
		name := strings.ToUpper(role) + "_PORTAL_URL"
		value := strings.TrimSpace(os.Getenv(name))
		if _, err := httpsURL(value); err != nil {
			return Config{}, fmt.Errorf("%s must be an HTTPS URL for each mapped role", name)
		}
		portals[role] = value
	}
	for _, role := range []string{"student", "reviewer", "committee", "admin", "agency"} {
		if portals[role] != "" {
			continue
		}
		value := strings.TrimSpace(os.Getenv(strings.ToUpper(role) + "_PORTAL_URL"))
		if value != "" {
			if _, err := httpsURL(value); err == nil {
				portals[role] = value
			}
		}
	}

	recoveryURL := strings.TrimSpace(os.Getenv("OIDC_RECOVERY_URL"))
	if recoveryURL != "" {
		if _, err := httpsURL(recoveryURL); err != nil {
			return Config{}, errors.New("OIDC_RECOVERY_URL must be an HTTPS URL")
		}
	}

	acrClaim := strings.TrimSpace(os.Getenv("OIDC_ACR_CLAIM"))
	if acrClaim == "" {
		acrClaim = "acr"
	}
	groupsClaim := strings.TrimSpace(os.Getenv("OIDC_GROUPS_CLAIM"))
	if groupsClaim == "" {
		groupsClaim = "groups"
	}
	coreURL := strings.TrimRight(strings.TrimSpace(os.Getenv("CORE_INTERNAL_URL")), "/")
	coreSecret, err := readSetting("CORE_INTERNAL_SECRET")
	if err != nil {
		return Config{}, err
	}
	if coreURL != "" {
		if _, err := httpsURL(coreURL); err != nil {
			return Config{}, errors.New("CORE_INTERNAL_URL must be an HTTPS URL")
		}
		if coreSecret == "" {
			return Config{}, errors.New("CORE_INTERNAL_SECRET is required when CORE_INTERNAL_URL is set")
		}
	}
	portalJWTSecret, err := readSetting("AUTH_JWT_SECRET")
	if err != nil {
		return Config{}, err
	}
	if coreURL != "" && (len(portalJWTSecret) < 32 || portalJWTSecret == coreSecret) {
		return Config{}, errors.New("AUTH_JWT_SECRET must be a separate secret of at least 32 bytes when Core is configured")
	}

	return Config{
		Origin: settings["AUTH_PUBLIC_ORIGIN"], Hostname: origin.Hostname(),
		SiteKey: settings["TURNSTILE_SITE_KEY"], TurnstileKey: settings["TURNSTILE_SECRET_KEY"],
		Issuer: settings["OIDC_ISSUER"], ClientID: settings["OIDC_CLIENT_ID"],
		ClientSecret: settings["OIDC_CLIENT_SECRET"], Assurance: settings["OIDC_REQUIRED_ACR"],
		ACRClaim: acrClaim, GroupsClaim: groupsClaim,
		RoleGroups: groups, PublicSiteURL: settings["PUBLIC_SITE_URL"], RecoveryURL: recoveryURL,
		CoreURL: coreURL, CoreSecret: coreSecret, PortalJWTSecret: portalJWTSecret,
		Portals: portals, Redis: options,
	}, nil
}

func readSetting(name string) (string, error) {
	value, path := os.Getenv(name), os.Getenv(name+"_FILE")
	if path == "" {
		return strings.TrimSpace(value), nil
	}
	if value != "" {
		return "", fmt.Errorf("configure only one of %s or %s_FILE", name, name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("cannot read %s_FILE", name)
	}
	return strings.TrimSpace(string(data)), nil
}

func httpsURL(value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.ForceQuery || u.RawQuery != "" || strings.Contains(value, "#") {
		return nil, errors.New("invalid HTTPS URL")
	}
	return u, nil
}

func portalOrigin(destination string) string {
	u, err := httpsURL(destination)
	if err != nil {
		return ""
	}
	return u.Scheme + "://" + strings.ToLower(u.Host)
}

func (c Config) PortalOrigins() []string {
	origins := make([]string, 0, len(c.Portals))
	for _, destination := range c.Portals {
		origins = append(origins, portalOrigin(destination))
	}
	return origins
}

func isTurnstileTestKey(key string) bool {
	return strings.HasPrefix(key, "1x00000000000000000000") ||
		strings.HasPrefix(key, "2x00000000000000000000") ||
		strings.HasPrefix(key, "3x00000000000000000000")
}
