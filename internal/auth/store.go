package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidCredentials = errors.New("invalid email/registration ID or password")
	ErrAccountExists      = errors.New("an account with that email or registration ID already exists")
	ErrInvalidInput       = errors.New("please fill in all required fields")
	ErrAuthBusy           = errors.New("authentication is busy; please try again")
	ErrInvalidResetCode   = errors.New("the recovery code is invalid or expired")
)

type Account struct {
	UserID       string   `json:"user_id"`
	TenantID     string   `json:"tenant_id"`
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	RegID        string   `json:"reg_id"`
	Roles        []string `json:"roles"`
	PrimaryRole  string   `json:"primary_role"`
	Salt         []byte   `json:"-"`
	PasswordHash []byte   `json:"-"`
}

type PortalConfig struct {
	PublicSiteURL string
	Destinations  map[string]string
}

func LoadPortalConfig() PortalConfig {
	getEnv := func(key, fallback string) string {
		if val := strings.TrimSpace(os.Getenv(key)); val != "" {
			return strings.TrimRight(val, "/")
		}
		return fallback
	}

	return PortalConfig{
		PublicSiteURL: getEnv("PUBLIC_SITE_URL", "http://localhost:5173"),
		Destinations: map[string]string{
			"student":   getEnv("STUDENT_PORTAL_URL", "http://localhost:3001"),
			"reviewer":  getEnv("REVIEWER_PORTAL_URL", "http://localhost:3002"),
			"committee": getEnv("COMMITTEE_PORTAL_URL", "http://localhost:3003"),
			"admin":     getEnv("ADMIN_PORTAL_URL", "http://localhost:3004"),
			"agency":    getEnv("AGENCY_PORTAL_URL", "http://localhost:3005"),
		},
	}
}

func (pc PortalConfig) DestinationForRole(role string) string {
	if target, ok := pc.Destinations[strings.ToLower(strings.TrimSpace(role))]; ok {
		return target
	}
	return pc.Destinations["student"]
}

type resetEntry struct {
	salt      []byte
	codeHash  [32]byte
	expiresAt time.Time
	attempts  int
}

const (
	resetTTL         = 10 * time.Minute
	maxResetAttempts = 5
)

type UserStore struct {
	mu        sync.RWMutex
	byEmail   map[string]*Account
	byRegID   map[string]*Account
	resets    map[string]*resetEntry
	dummySalt []byte
	dummyHash []byte
	hashSlots chan struct{}
}

func hashPassword(salt []byte, password string) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}

func randomBytes(byteLen int) []byte {
	b := make([]byte, byteLen)
	rand.Read(b)
	return b
}

func generateHexID(byteLen int) string {
	return hex.EncodeToString(randomBytes(byteLen))
}

func NewSeededUserStore() *UserStore {
	store := &UserStore{
		byEmail:   make(map[string]*Account),
		byRegID:   make(map[string]*Account),
		resets:    make(map[string]*resetEntry),
		dummySalt: randomBytes(16),
		dummyHash: randomBytes(32),
		hashSlots: make(chan struct{}, 4),
	}

	seeds := []struct {
		userID   string
		name     string
		email    string
		regID    string
		password string
		role     string
	}{
		{
			userID:   "usr-stu-12204819",
			name:     "Ananya Sharma",
			email:    "student@lpu.in",
			regID:    "12204819",
			password: "Scholar@2026",
			role:     "student",
		},
		{
			userID:   "usr-rev-104",
			name:     "Rajeshwar Nair",
			email:    "reviewer@lpu.in",
			regID:    "EMP-REV-104",
			password: "Reviewer@2026",
			role:     "reviewer",
		},
		{
			userID:   "usr-com-201",
			name:     "Dr. Gurpreet Kaur",
			email:    "committee@lpu.in",
			regID:    "EMP-COM-201",
			password: "Committee@2026",
			role:     "committee",
		},
		{
			userID:   "usr-adm-001",
			name:     "Vikramaditya Mehta",
			email:    "admin@lpu.in",
			regID:    "EMP-ADM-001",
			password: "Admin@2026",
			role:     "admin",
		},
		{
			userID:   "usr-agn-402",
			name:     "Meera Deshmukh",
			email:    "partner@tatatrusts.org",
			regID:    "CSR-402",
			password: "Partner@2026",
			role:     "agency",
		},
	}

	for _, seed := range seeds {
		salt := randomBytes(16)
		acc := &Account{
			UserID:       seed.userID,
			TenantID:     "lpu-main",
			Name:         seed.name,
			Email:        strings.ToLower(seed.email),
			RegID:        strings.ToUpper(seed.regID),
			Roles:        []string{seed.role},
			PrimaryRole:  seed.role,
			Salt:         salt,
			PasswordHash: hashPassword(salt, seed.password),
		}
		store.byEmail[acc.Email] = acc
		store.byRegID[acc.RegID] = acc
	}

	return store
}

func (u *UserStore) Authenticate(identifier, password string) (*Account, error) {
	idClean := strings.TrimSpace(identifier)
	if idClean == "" || password == "" || len(password) > 1024 {
		return nil, ErrInvalidCredentials
	}

	u.mu.RLock()
	acc := u.byEmail[strings.ToLower(idClean)]
	if acc == nil {
		acc = u.byRegID[strings.ToUpper(idClean)]
	}
	u.mu.RUnlock()

	salt, expected := u.dummySalt, u.dummyHash
	if acc != nil {
		salt, expected = acc.Salt, acc.PasswordHash
	}

	select {
	case u.hashSlots <- struct{}{}:
		defer func() { <-u.hashSlots }()
	default:
		return nil, ErrAuthBusy
	}
	candidate := hashPassword(salt, password)
	if subtle.ConstantTimeCompare(candidate, expected) != 1 || acc == nil {
		return nil, ErrInvalidCredentials
	}

	return acc, nil
}

func (u *UserStore) Register(name, email, regID, password, portalHint string) (*Account, error) {
	cleanName := strings.TrimSpace(name)
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	cleanRegID := strings.ToUpper(strings.TrimSpace(regID))

	if cleanName == "" || cleanEmail == "" || !strings.Contains(cleanEmail, "@") || len(password) < 8 || len(password) > 1024 {
		return nil, ErrInvalidInput
	}

	// Self-registration only creates student or partner agency accounts, never staff/admin roles.
	role := "student"
	if strings.EqualFold(strings.TrimSpace(portalHint), "agency") {
		role = "agency"
	}

	if cleanRegID == "" {
		if role == "agency" {
			cleanRegID = "CSR-" + strings.ToUpper(generateHexID(3))
		} else {
			cleanRegID = "LPU-" + strings.ToUpper(generateHexID(3))
		}
	}

	select {
	case u.hashSlots <- struct{}{}:
		defer func() { <-u.hashSlots }()
	default:
		return nil, ErrAuthBusy
	}

	salt := randomBytes(16)
	acc := &Account{
		UserID:       "usr-" + role[:3] + "-" + generateHexID(16),
		TenantID:     "lpu-main",
		Name:         cleanName,
		Email:        cleanEmail,
		RegID:        cleanRegID,
		Roles:        []string{role},
		PrimaryRole:  role,
		Salt:         salt,
		PasswordHash: hashPassword(salt, password),
	}

	u.mu.Lock()
	defer u.mu.Unlock()
	if u.byEmail[cleanEmail] != nil || u.byRegID[cleanRegID] != nil {
		return nil, ErrAccountExists
	}
	u.byEmail[cleanEmail] = acc
	u.byRegID[cleanRegID] = acc

	return acc, nil
}

func (u *UserStore) lookupLocked(identifier string) *Account {
	idClean := strings.TrimSpace(identifier)
	if idClean == "" {
		return nil
	}
	if acc := u.byEmail[strings.ToLower(idClean)]; acc != nil {
		return acc
	}
	return u.byRegID[strings.ToUpper(idClean)]
}

func hashResetCode(salt []byte, code string) [32]byte {
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(":" + code))
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func generateSixDigitCode() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "000000"
	}
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(b[:])%1000000)
}

func maskEmail(email string) string {
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" {
		return ""
	}
	if len(local) <= 2 {
		return local[:1] + "*@" + domain
	}
	return local[:1] + strings.Repeat("*", len(local)-2) + local[len(local)-1:] + "@" + domain
}

// RequestPasswordReset creates a single-use 6-digit recovery code for a matching local preview account.
func (u *UserStore) RequestPasswordReset(identifier string) (code, maskedEmail string, ttl time.Duration, found bool) {
	rawCode := generateSixDigitCode()
	salt := randomBytes(16)
	entry := &resetEntry{
		salt:      salt,
		codeHash:  hashResetCode(salt, rawCode),
		expiresAt: time.Now().Add(resetTTL),
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	acc := u.lookupLocked(identifier)
	if acc == nil {
		return "", "", 0, false
	}
	u.resets[acc.UserID] = entry
	return rawCode, maskEmail(acc.Email), resetTTL, true
}

// CompletePasswordReset validates a recovery code once and updates the account password.
func (u *UserStore) CompletePasswordReset(identifier, code, newPassword string) error {
	cleanCode := strings.TrimSpace(code)
	if len(cleanCode) != 6 || len(newPassword) < 8 || len(newPassword) > 1024 {
		return ErrInvalidResetCode
	}

	select {
	case u.hashSlots <- struct{}{}:
		defer func() { <-u.hashSlots }()
	default:
		return ErrAuthBusy
	}

	newSalt := randomBytes(16)
	newHash := hashPassword(newSalt, newPassword)

	u.mu.Lock()
	defer u.mu.Unlock()

	acc := u.lookupLocked(identifier)
	if acc == nil {
		return ErrInvalidResetCode
	}
	entry := u.resets[acc.UserID]
	if entry == nil || time.Now().After(entry.expiresAt) {
		delete(u.resets, acc.UserID)
		return ErrInvalidResetCode
	}

	candidate := hashResetCode(entry.salt, cleanCode)
	if subtle.ConstantTimeCompare(candidate[:], entry.codeHash[:]) != 1 {
		entry.attempts++
		if entry.attempts >= maxResetAttempts {
			delete(u.resets, acc.UserID)
		}
		return ErrInvalidResetCode
	}

	acc.Salt = newSalt
	acc.PasswordHash = newHash
	delete(u.resets, acc.UserID)
	return nil
}
