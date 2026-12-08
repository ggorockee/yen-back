package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"github.com/ggorockee/yen-back/server/internal/admin"
	"github.com/ggorockee/yen-back/server/internal/rates"
	"github.com/ggorockee/yen-back/server/internal/rules"
	"github.com/ggorockee/yen-back/server/internal/stores"
	"github.com/ggorockee/yen-back/server/internal/telemetry"
)

// AdminOptions configures /admin/v1 (the admin console at https://yen-back-admin.woohalabs.com).
type AdminOptions struct {
	Verifier  admin.Verifier
	Allowlist admin.Allowlist
	Sessions  *admin.Sessions
	// Origin is the console origin allowed by CORS.
	Origin string
	// GoogleClientID is handed to the console's login button.
	GoogleClientID string
	// CookieSecure must be true in production (HTTPS).
	CookieSecure bool
	// LoginLimit is login attempts per minute per IP (default 5).
	LoginLimit int

	// Status sources.
	Version, Commit string
	StartedAt       time.Time
	StoreMode       string // "memory" or "postgres"
	CollectInterval time.Duration
	Runs            func() []rates.Run
	Places          PlacesStatus
}

// PlacesStatus is the subset of places.Service the status page needs.
type PlacesStatus interface {
	CallsToday() int
	DailyLimit() int
	Enabled() bool
}

const sessionCookie = "ybk_admin"

// StatusResponse is the body of GET /admin/v1/status.
type StatusResponse struct {
	Server struct {
		Version   string    `json:"version"`
		Commit    string    `json:"commit"`
		StartedAt time.Time `json:"started_at"`
		Store     string    `json:"store"`
	} `json:"server"`
	Rates struct {
		Available bool                  `json:"available"`
		BaseDate  string                `json:"base_date,omitempty"`
		FetchedAt *time.Time            `json:"fetched_at,omitempty"`
		Stale     bool                  `json:"stale"`
		Source    string                `json:"source,omitempty"`
		Rates     map[string]rates.Rate `json:"rates,omitempty"`
	} `json:"rates"`
	Collector struct {
		IntervalMinutes int         `json:"interval_minutes"`
		Runs            []rates.Run `json:"runs"`
	} `json:"collector"`
	Places struct {
		Enabled    bool `json:"enabled"`
		CallsToday int  `json:"calls_today"`
		DailyLimit int  `json:"daily_limit"`
	} `json:"places"`
	Rules  rules.Rules `json:"rules"`
	Stores struct {
		Version string `json:"version"`
		Note    string `json:"note"`
		Count   int    `json:"count"`
	} `json:"stores"`
}

func mountAdmin(app *fiber.App, svc RateService, m *telemetry.Metrics, log *slog.Logger, opt *AdminOptions) {
	if opt.LoginLimit == 0 {
		opt.LoginLimit = 5
	}
	g := app.Group("/admin/v1", cors.New(cors.Config{
		AllowOrigins:     opt.Origin,
		AllowCredentials: true,
		AllowMethods:     "GET,POST",
		AllowHeaders:     "Content-Type",
		MaxAge:           600,
	}))

	// 로그인 화면이 쓰는 공개 설정
	g.Get("/config", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"google_client_id": opt.GoogleClientID})
	})

	loginLimiter := limiter.New(limiter.Config{
		Max:        opt.LoginLimit,
		Expiration: time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			m.AdminLogin("rate_limited")
			return fiber.NewError(fiber.StatusTooManyRequests, "too many login attempts")
		},
	})
	g.Post("/auth/google", loginLimiter, func(c *fiber.Ctx) error {
		var req struct {
			Credential string `json:"credential"`
		}
		if err := c.BodyParser(&req); err != nil || req.Credential == "" {
			m.AdminLogin("invalid_token")
			return fiber.NewError(fiber.StatusBadRequest, "credential is required")
		}
		email, err := opt.Verifier.Verify(c.UserContext(), req.Credential)
		if err != nil {
			m.AdminLogin("invalid_token")
			log.Warn("admin login rejected", "reason", "invalid_token", "err", err)
			return fiber.NewError(fiber.StatusUnauthorized, "invalid google credential")
		}
		email = strings.ToLower(strings.TrimSpace(email))
		if !opt.Allowlist.Allowed(email) {
			m.AdminLogin("not_allowed")
			log.Warn("admin login rejected", "reason", "not_allowed", "email", email)
			return fiber.NewError(fiber.StatusForbidden, "this account is not an admin")
		}
		token, expires, err := opt.Sessions.Create(email)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "could not create session")
		}
		m.AdminLogin("success")
		log.Info("admin login", "email", email)
		c.Cookie(sessionCookieFor(opt, token, expires))
		return c.JSON(fiber.Map{"email": email, "expires_at": expires})
	})

	auth := requireSession(opt)
	g.Post("/auth/logout", auth, func(c *fiber.Ctx) error {
		opt.Sessions.Delete(c.Cookies(sessionCookie))
		c.Cookie(sessionCookieFor(opt, "", time.Unix(0, 0)))
		return c.SendStatus(fiber.StatusNoContent)
	})
	g.Get("/me", auth, func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"email": c.Locals("email")})
	})

	g.Get("/status", auth, func(c *fiber.Ctx) error {
		return c.JSON(buildStatus(c.UserContext(), svc, opt))
	})

	// 환율 지금 수집 (평소에는 COLLECT_INTERVAL마다 자동). 이미 받은 기준일이면 수출입은행을 다시 부르지 않는다.
	g.Post("/rates/collect", auth, func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), time.Minute)
		defer cancel()
		res, err := svc.Collect(ctx)
		m.AdminAction("collect")
		log.Info("admin action", "action", "collect", "email", c.Locals("email"), "err", err)
		if err != nil {
			return fiber.NewError(fiber.StatusBadGateway, "collection failed: "+err.Error())
		}
		out := fiber.Map{"status": res.Status, "calls": res.Calls}
		if !res.BaseDate.IsZero() {
			out["base_date"] = res.BaseDate.Format(time.DateOnly)
		}
		return c.JSON(out)
	})
}

func buildStatus(ctx context.Context, svc RateService, opt *AdminOptions) StatusResponse {
	var s StatusResponse
	s.Server.Version, s.Server.Commit, s.Server.StartedAt, s.Server.Store = opt.Version, opt.Commit, opt.StartedAt, opt.StoreMode

	// 저장소가 비어 있으면 공개 API처럼 즉시 수집을 시도할 수 있다(5분에 1회). 화면이 오래 멈추지 않게 제한 시간을 둔다.
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if snap, ok, err := svc.Latest(cctx); err == nil && ok {
		s.Rates.Available = true
		s.Rates.BaseDate = snap.BaseDate.Format(time.DateOnly)
		fetched := snap.FetchedAt
		s.Rates.FetchedAt = &fetched
		s.Rates.Stale = svc.IsStale(snap)
		s.Rates.Source = snap.Source
		s.Rates.Rates = snap.Rates
	}

	s.Collector.IntervalMinutes = int(opt.CollectInterval / time.Minute)
	s.Collector.Runs = []rates.Run{}
	if opt.Runs != nil {
		s.Collector.Runs = opt.Runs()
	}

	if opt.Places != nil {
		s.Places.Enabled = opt.Places.Enabled()
		s.Places.CallsToday = opt.Places.CallsToday()
		s.Places.DailyLimit = opt.Places.DailyLimit()
	}

	s.Rules = rules.Current
	if cat, err := stores.Load(); err == nil {
		s.Stores.Version, s.Stores.Note, s.Stores.Count = cat.Version, cat.Note, len(cat.Stores)
	}
	return s
}

func sessionCookieFor(opt *AdminOptions, token string, expires time.Time) *fiber.Cookie {
	return &fiber.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/admin",
		Expires:  expires,
		HTTPOnly: true,
		Secure:   opt.CookieSecure,
		// 콘솔(yen-back-admin.woohalabs.com)과 API(yen-back.woohalabs.com)는 같은 사이트라 Strict로 충분
		SameSite: fiber.CookieSameSiteStrictMode,
	}
}

func requireSession(opt *AdminOptions) fiber.Handler {
	return func(c *fiber.Ctx) error {
		email, err := opt.Sessions.Lookup(c.Cookies(sessionCookie))
		if errors.Is(err, admin.ErrNoSession) {
			return fiber.NewError(fiber.StatusUnauthorized, "login required")
		}
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "session lookup failed")
		}
		// 세션이 남아 있어도 허용 목록에서 빠진 계정은 차단
		if !opt.Allowlist.Allowed(email) {
			return fiber.NewError(fiber.StatusForbidden, "this account is not an admin")
		}
		c.Locals("email", email)
		return c.Next()
	}
}
