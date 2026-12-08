package admin

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var now = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func sign(t *testing.T, key *rsa.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestVerifyClaims(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	kf := func(*jwt.Token) (any, error) { return &key.PublicKey, nil }
	base := func() jwt.MapClaims {
		return jwt.MapClaims{
			"iss": "https://accounts.google.com", "aud": "cid", "exp": now.Add(time.Hour).Unix(),
			"email": "Admin@Example.com", "email_verified": true,
		}
	}

	email, err := verifyClaims(sign(t, key, base()), kf, "cid", func() time.Time { return now })
	if err != nil || email != "admin@example.com" {
		t.Fatalf("valid token: %q %v", email, err)
	}

	cases := map[string]func(jwt.MapClaims){
		"wrong audience": func(c jwt.MapClaims) { c["aud"] = "other" },
		"expired":        func(c jwt.MapClaims) { c["exp"] = now.Add(-time.Minute).Unix() },
		"wrong issuer":   func(c jwt.MapClaims) { c["iss"] = "https://evil.example" },
		"unverified":     func(c jwt.MapClaims) { c["email_verified"] = false },
		"no email":       func(c jwt.MapClaims) { delete(c, "email") },
	}
	for name, mutate := range cases {
		c := base()
		mutate(c)
		if _, err := verifyClaims(sign(t, key, c), kf, "cid", func() time.Time { return now }); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: want ErrInvalidToken, got %v", name, err)
		}
	}
	if _, err := verifyClaims(sign(t, other, base()), kf, "cid", func() time.Time { return now }); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("signed by another key: %v", err)
	}
}

func TestAllowlist(t *testing.T) {
	a := ParseAllowlist(" Admin@Example.com , ,b@x.com")
	if !a.Allowed("admin@example.com") || !a.Allowed(" B@X.COM ") || a.Allowed("c@x.com") || a.Allowed("") {
		t.Errorf("allowlist: %v", a)
	}
}

func TestSessions(t *testing.T) {
	clock := now
	s := &Sessions{TTL: time.Hour, Now: func() time.Time { return clock }}
	tok, _, err := s.Create("a@x.com")
	if err != nil {
		t.Fatal(err)
	}
	if e, err := s.Lookup(tok); err != nil || e != "a@x.com" {
		t.Fatalf("lookup: %q %v", e, err)
	}
	if _, err := s.Lookup("nope"); !errors.Is(err, ErrNoSession) {
		t.Errorf("unknown token: %v", err)
	}
	clock = clock.Add(2 * time.Hour)
	if _, err := s.Lookup(tok); !errors.Is(err, ErrNoSession) {
		t.Errorf("expired: %v", err)
	}

	tok2, _, _ := s.Create("a@x.com")
	s.Delete(tok2)
	if _, err := s.Lookup(tok2); !errors.Is(err, ErrNoSession) {
		t.Errorf("deleted: %v", err)
	}

	for i := 0; i < maxSessions+10; i++ {
		_, _, _ = s.Create("a@x.com")
	}
	if len(s.byID) > maxSessions {
		t.Errorf("sessions bounded: %d", len(s.byID))
	}
}
