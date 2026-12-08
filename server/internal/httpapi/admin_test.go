package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/ggorockee/yen-back/server/internal/admin"
	"github.com/ggorockee/yen-back/server/internal/rates"
)

// fakeVerifier maps a "credential" string straight to an email.
type fakeVerifier map[string]string

func (f fakeVerifier) Verify(_ context.Context, cred string) (string, error) {
	if e, ok := f[cred]; ok {
		return e, nil
	}
	return "", admin.ErrInvalidToken
}

type fakePlacesStatus struct{}

func (fakePlacesStatus) CallsToday() int { return 7 }
func (fakePlacesStatus) DailyLimit() int { return 160 }
func (fakePlacesStatus) Enabled() bool   { return true }

const origin = "https://yen-back-admin.woohalabs.com"

func adminApp(svc RateService) *fiber.App {
	return New(svc, Options{Admin: &AdminOptions{
		Verifier:        fakeVerifier{"good": "Admin@Example.com", "stranger": "other@example.com"},
		Allowlist:       admin.ParseAllowlist("admin@example.com"),
		Sessions:        &admin.Sessions{TTL: time.Hour},
		Origin:          origin,
		GoogleClientID:  "cid",
		CookieSecure:    true,
		Version:         "v1",
		Commit:          "abc",
		StoreMode:       "memory",
		CollectInterval: 30 * time.Minute,
		Runs: func() []rates.Run {
			return []rates.Run{{At: time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), Status: "ok", Message: "saved 2026-12-08 after 1 call(s)"}}
		},
		Places: fakePlacesStatus{},
	}})
}

func call(t *testing.T, app *fiber.App, method, path, body, cookie string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", sessionCookie+"="+cookie)
	}
	req.Header.Set("Origin", origin)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func login(t *testing.T, app *fiber.App, cred string) (*http.Response, string) {
	t.Helper()
	resp, _ := call(t, app, http.MethodPost, "/admin/v1/auth/google", `{"credential":"`+cred+`"}`, "")
	for _, c := range resp.Cookies() {
		if c.Name == sessionCookie {
			if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/admin" {
				t.Errorf("cookie flags: %+v", c)
			}
			return resp, c.Value
		}
	}
	return resp, ""
}

func TestAdminLoginAndStatus(t *testing.T) {
	svc := &fakeService{ok: true, snap: rates.Snapshot{
		BaseDate:  time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
		FetchedAt: time.Date(2026, 12, 8, 2, 30, 0, 0, time.UTC),
		Source:    "koreaexim",
		Rates:     map[string]rates.Rate{"JPY": {KRWPerUnit: 9.3, Raw: "930", Unit: 100}},
	}}
	app := adminApp(svc)

	resp, body := call(t, app, http.MethodGet, "/admin/v1/config", "", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"google_client_id":"cid"`) {
		t.Fatalf("config: %d %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != origin {
		t.Errorf("CORS origin: %q", got)
	}

	if resp, _ := call(t, app, http.MethodGet, "/admin/v1/status", "", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status without session: %d", resp.StatusCode)
	}

	resp, token := login(t, app, "good")
	if resp.StatusCode != http.StatusOK || token == "" {
		t.Fatalf("login: %d", resp.StatusCode)
	}
	if _, body := call(t, app, http.MethodGet, "/admin/v1/me", "", token); !strings.Contains(body, "admin@example.com") {
		t.Errorf("me: %s", body)
	}

	resp, body = call(t, app, http.MethodGet, "/admin/v1/status", "", token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d %s", resp.StatusCode, body)
	}
	var st StatusResponse
	if err := json.Unmarshal([]byte(body), &st); err != nil {
		t.Fatal(err)
	}
	if !st.Rates.Available || st.Rates.BaseDate != "2026-12-08" || st.Collector.IntervalMinutes != 30 ||
		len(st.Collector.Runs) != 1 || st.Places.CallsToday != 7 || st.Places.DailyLimit != 160 ||
		st.Server.Version != "v1" || st.Rules.MinPurchaseExclTaxYen == 0 || st.Stores.Count == 0 {
		t.Errorf("status body: %+v", st)
	}

	resp, body = call(t, app, http.MethodPost, "/admin/v1/rates/collect", "", token)
	if resp.StatusCode != http.StatusOK || svc.collected != 1 || !strings.Contains(body, `"status":"updated"`) {
		t.Errorf("collect: %d %s (collected %d)", resp.StatusCode, body, svc.collected)
	}

	if resp, _ := call(t, app, http.MethodPost, "/admin/v1/auth/logout", "", token); resp.StatusCode != http.StatusNoContent {
		t.Errorf("logout: %d", resp.StatusCode)
	}
	if resp, _ := call(t, app, http.MethodGet, "/admin/v1/me", "", token); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("after logout: %d", resp.StatusCode)
	}
}

func TestAdminLoginRejected(t *testing.T) {
	app := adminApp(&fakeService{})
	if resp, token := login(t, app, "stranger"); resp.StatusCode != http.StatusForbidden || token != "" {
		t.Errorf("not on allowlist: %d %q", resp.StatusCode, token)
	}
	if resp, token := login(t, app, "forged"); resp.StatusCode != http.StatusUnauthorized || token != "" {
		t.Errorf("invalid token: %d %q", resp.StatusCode, token)
	}
	if resp, _ := call(t, app, http.MethodGet, "/admin/v1/status", "", "made-up"); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("unknown cookie: %d", resp.StatusCode)
	}
}

func TestAdminLoginRateLimited(t *testing.T) {
	app := adminApp(&fakeService{})
	var last int
	for i := 0; i < 7; i++ {
		resp, _ := login(t, app, "forged")
		last = resp.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("6th+ attempt within a minute: %d", last)
	}
}

func TestAdminCollectFailure(t *testing.T) {
	app := adminApp(&fakeService{collectErr: errors.New("upstream down")})
	_, token := login(t, app, "good")
	if resp, body := call(t, app, http.MethodPost, "/admin/v1/rates/collect", "", token); resp.StatusCode != http.StatusBadGateway {
		t.Errorf("collect failure: %d %s", resp.StatusCode, body)
	}
}

func TestAdminDisabledByDefault(t *testing.T) {
	resp, _ := call(t, New(&fakeService{}, Options{}), http.MethodGet, "/admin/v1/config", "", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("admin routes without options: %d", resp.StatusCode)
	}
}
