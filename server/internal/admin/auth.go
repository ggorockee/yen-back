// Package admin authenticates admin console users (https://yen-back-admin.woohalabs.com).
//
// Login follows the 리뷰맵·라익찍스 admin consoles: the console obtains a Google
// ID token (OpenID Connect redirect) and sends it once; the server verifies it,
// checks the allowlist (ADMIN_EMAILS) and issues an opaque session cookie.
//
// The server has no database (rates live in memory), so sessions are kept in
// memory too: a restart or redeploy signs everyone out. Only the SHA-256 of the
// session token is held.
package admin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrInvalidToken means the ID token is malformed, expired, for another client or unverified.
	ErrInvalidToken = errors.New("invalid id token")
	// ErrNoSession means the cookie is missing, unknown or expired.
	ErrNoSession = errors.New("no session")
)

// GoogleCertsURL is Google's JWKS endpoint for ID tokens.
const GoogleCertsURL = "https://www.googleapis.com/oauth2/v3/certs"

// Verifier turns a Google ID token into a verified email.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (email string, err error)
}

// Allowlist holds admin emails (lowercase).
type Allowlist map[string]bool

// ParseAllowlist parses a comma-separated email list.
func ParseAllowlist(csv string) Allowlist {
	a := Allowlist{}
	for _, e := range strings.Split(csv, ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			a[e] = true
		}
	}
	return a
}

// Allowed reports whether email may use the console.
func (a Allowlist) Allowed(email string) bool { return a[strings.ToLower(strings.TrimSpace(email))] }

// GoogleVerifier validates Google ID tokens against the published JWKS.
type GoogleVerifier struct {
	clientID string
	keyfunc  jwt.Keyfunc
	now      func() time.Time
}

// NewGoogleVerifier fetches Google's signing keys (refreshed in the background).
func NewGoogleVerifier(ctx context.Context, clientID string) (*GoogleVerifier, error) {
	if clientID == "" {
		return nil, errors.New("admin: GOOGLE_CLIENT_ID is empty")
	}
	k, err := keyfunc.NewDefaultCtx(ctx, []string{GoogleCertsURL})
	if err != nil {
		return nil, fmt.Errorf("admin: google jwks: %w", err)
	}
	return &GoogleVerifier{clientID: clientID, keyfunc: k.Keyfunc, now: time.Now}, nil
}

type googleClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	jwt.RegisteredClaims
}

// Verify checks signature (RS256), audience, issuer, expiry and email_verified.
func (v *GoogleVerifier) Verify(_ context.Context, idToken string) (string, error) {
	return verifyClaims(idToken, v.keyfunc, v.clientID, v.now)
}

func verifyClaims(idToken string, kf jwt.Keyfunc, clientID string, now func() time.Time) (string, error) {
	var c googleClaims
	_, err := jwt.ParseWithClaims(idToken, &c, kf,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(clientID),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(now),
	)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if c.Issuer != "accounts.google.com" && c.Issuer != "https://accounts.google.com" {
		return "", fmt.Errorf("%w: issuer %q", ErrInvalidToken, c.Issuer)
	}
	if !c.EmailVerified || c.Email == "" {
		return "", fmt.Errorf("%w: email not verified", ErrInvalidToken)
	}
	return strings.ToLower(c.Email), nil
}

// Sessions is an in-memory session table keyed by the token hash.
type Sessions struct {
	TTL time.Duration
	Now func() time.Time

	mu   sync.Mutex
	byID map[[sha256.Size]byte]session
}

type session struct {
	email   string
	expires time.Time
}

// maxSessions bounds memory if someone keeps logging in; the oldest-expiring are dropped first.
const maxSessions = 100

// Create returns a new random session token for email.
func (s *Sessions) Create(email string) (token string, expires time.Time, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	expires = s.now().Add(s.TTL)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byID == nil {
		s.byID = map[[sha256.Size]byte]session{}
	}
	s.sweepLocked()
	for len(s.byID) >= maxSessions {
		var oldest [sha256.Size]byte
		first := true
		for k, v := range s.byID {
			if first || v.expires.Before(s.byID[oldest].expires) {
				oldest, first = k, false
			}
		}
		delete(s.byID, oldest)
	}
	s.byID[sha256.Sum256([]byte(token))] = session{email: email, expires: expires}
	return token, expires, nil
}

// Lookup returns the email of a live session.
func (s *Sessions) Lookup(token string) (string, error) {
	if token == "" {
		return "", ErrNoSession
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := sha256.Sum256([]byte(token))
	sess, ok := s.byID[key]
	if !ok {
		return "", ErrNoSession
	}
	if !s.now().Before(sess.expires) {
		delete(s.byID, key)
		return "", ErrNoSession
	}
	return sess.email, nil
}

// Delete ends a session.
func (s *Sessions) Delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.byID, sha256.Sum256([]byte(token)))
}

func (s *Sessions) sweepLocked() {
	now := s.now()
	for k, v := range s.byID {
		if !now.Before(v.expires) {
			delete(s.byID, k)
		}
	}
}

func (s *Sessions) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
