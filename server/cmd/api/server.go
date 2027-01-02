package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/getsentry/sentry-go"
	sentryfiber "github.com/gofiber/contrib/v3/sentry"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/lib/emailqueue"
	"eventin/internal/middlewares"
	"eventin/internal/models"
	"eventin/internal/repositories"
	"eventin/internal/web"
)

// serve runs the HTTP server until SIGINT/SIGTERM, then drains in-flight
// requests before returning.
func serve(app *app.Application) error {
	server, err := newServer(app)
	if err != nil {
		return err
	}
	// A no-op unless newServer initialised Sentry.
	defer sentry.Flush(5 * time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worker := emailqueue.NewWorker(
		emailJobStoreAdapter{repo: &app.Repositories.EmailJob},
		newMailSender(app.Config.Auth, siteBranding(app.Config, &app.Repositories.Organizer, app.Logger)),
		emailqueue.WorkerOptions{Logger: app.Logger},
	)
	go worker.Start(ctx)

	app.Logger.Info("starting server", "port", app.Config.App.Port, "env", app.Config.App.Env, "auth", authBasePath)
	return server.Listen(fmt.Sprintf(":%d", app.Config.App.Port), fiber.ListenConfig{GracefulContext: ctx})
}

// newServer builds the Fiber app with its middleware and routes.
func newServer(app *app.Application) (*fiber.App, error) {
	proxies := splitCSV(app.Config.App.TrustedProxies)

	server := fiber.New(fiber.Config{
		AppName:          app.Config.App.Name,
		ErrorHandler:     middlewares.ErrorHandler(app.Logger),
		TrustProxy:       len(proxies) > 0,
		TrustProxyConfig: fiber.TrustProxyConfig{Proxies: proxies},
		ProxyHeader:      fiber.HeaderXForwardedFor,
		// Without it c.IP() is the raw header, which a client prefixes with
		// whatever it likes, so every request gets a fresh rate-limit key.
		EnableIPValidation: true,
		// Bound how long a slow client can hold a connection.
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		// Reject oversized request bodies before they are read into memory.
		// Fiber's own default is 4 MiB; keeping it explicit documents the cap.
		BodyLimit: 4 * 1024 * 1024,
	})

	// Middleware
	server.Use(recover.New())
	server.Use(logger.New())
	server.Use(helmet.New())
	server.Use(requestid.New())
	metrics := middlewares.NewRouteMetrics()
	server.Use(metrics.Middleware())
	server.Use(compress.New())

	// Sentry reports panics, and only when a DSN is configured.
	if dsn := app.Config.Sentry.Dsn; dsn != "" {
		if err := sentry.Init(sentryClientOptions(dsn, app.Config.App.Env, nil)); err != nil {
			return nil, fmt.Errorf("init sentry: %w", err)
		}

		server.Use(sentryfiber.New(sentryfiber.Config{
			Repanic:         true,
			WaitForDelivery: true,
			Timeout:         5 * time.Second,
		}))
	}

	origins := splitCSV(app.Config.App.CORSAllowedOrigins)

	// CSRF: the session cookie is SameSite=Lax, which a sibling subdomain can
	// get around. This covers Authula's routes too, as they are mounted here.
	server.Use(middlewares.CrossOrigin(origins))

	// Authula answers CORS for its own routes from the same origin list, so
	// the Fiber middleware skips them to avoid duplicate headers.
	if len(origins) > 0 {
		server.Use(cors.New(cors.Config{
			Next:             func(c fiber.Ctx) bool { return strings.HasPrefix(c.Path(), authBasePath) },
			AllowOrigins:     origins,
			AllowCredentials: true,
			// Without this a browser client cannot read the marker that says a
			// write was replayed instead of applied (see middlewares.Idempotency).
			ExposeHeaders: []string{middlewares.HeaderIdempotentReplayed, middlewares.HeaderRequestID},
		}))
	}

	routes(server, app, metrics)

	pages := spaPageSource{
		events: &app.Repositories.Event,
		series: &repositories.PublicSeriesRepository{BaseRepository: repositories.BaseRepository{DB: app.DB}},
		site:   &repositories.PublicSiteRepository{BaseRepository: repositories.BaseRepository{DB: app.DB}},
	}
	// Crawler files are served even by an API-only binary.
	server.Get("/robots.txt", web.Robots(app.Config.TicketOrigin()))
	server.Get("/sitemap.xml", web.Sitemap(app.Config.TicketOrigin(), pages))
	server.Get("/site.webmanifest", web.Manifest(pages))

	// The SPA is registered after the API so it only ever answers routes the
	// router did not match. A binary built without the web bundle still runs.
	spa, err := web.Handler(app.Config.TicketOrigin(), pages)
	if err != nil {
		if !errors.Is(err, web.ErrNoBuild) {
			return nil, err
		}
		app.Logger.Warn("serving API only", "reason", err)
	} else {
		server.Use(spa)
	}

	return server, nil
}

func sentryClientOptions(dsn, env string, transport sentry.Transport) sentry.ClientOptions {
	return sentry.ClientOptions{
		Dsn:         dsn,
		Environment: env,
		Transport:   transport,
		BeforeSend:  scrubSentryEvent,
	}
}

var apiKeyPattern = regexp.MustCompile(`evk_[A-Za-z0-9_\-]+`)

func redactAPIKey(s string) string {
	return apiKeyPattern.ReplaceAllString(s, "[redacted-api-key]")
}

func scrubAPIKeyMap(m map[string]any) {
	for k, v := range m {
		if strings.EqualFold(k, middlewares.HeaderAPIKey) {
			delete(m, k)
			continue
		}
		if s, ok := v.(string); ok {
			m[k] = redactAPIKey(s)
		}
	}
}

func scrubSentryRequest(req *sentry.Request) {
	if req == nil {
		return
	}
	for k, v := range req.Headers {
		if strings.EqualFold(k, middlewares.HeaderAPIKey) {
			delete(req.Headers, k)
			continue
		}
		req.Headers[k] = redactAPIKey(v)
	}
	req.URL = redactAPIKey(req.URL)
	req.QueryString = redactAPIKey(req.QueryString)
	req.Cookies = redactAPIKey(req.Cookies)
	req.Data = redactAPIKey(req.Data)
}

// scrubSentryEvent strips X-API-Key headers and raw evk_... keys from Sentry
// events before they leave the process.
func scrubSentryEvent(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	if event == nil {
		return nil
	}
	event.Message = redactAPIKey(event.Message)
	scrubSentryRequest(event.Request)
	for i := range event.Exception {
		event.Exception[i].Value = redactAPIKey(event.Exception[i].Value)
	}
	for _, ctx := range event.Contexts {
		scrubAPIKeyMap(ctx)
	}
	for _, b := range event.Breadcrumbs {
		if b == nil {
			continue
		}
		b.Message = redactAPIKey(b.Message)
		scrubAPIKeyMap(b.Data)
	}
	return event
}

// spaPageSource gives the SPA head the same visibility rules as the public API.
type spaPageSource struct {
	events *repositories.EventRepository
	series *repositories.PublicSeriesRepository
	site   *repositories.PublicSiteRepository
}

func (s spaPageSource) PublicEvent(ctx context.Context, slug string) (models.Event, error) {
	return s.events.Public(ctx, slug)
}

func (s spaPageSource) PublicSeries(ctx context.Context, slug string) (models.PublicSeriesDetail, error) {
	return s.series.GetPublicBySlug(ctx, slug)
}

func (s spaPageSource) PublicSite(ctx context.Context) (web.Site, error) {
	site, err := s.site.Get(ctx)
	if err != nil {
		return web.Site{}, err
	}
	return web.Site{
		AppName:     site.AppName,
		Description: site.Description,
		LogoFile:    site.LogoFile,
		IconFile:    site.IconFile,
		HeroFile:    site.HeroFile,
		HeroHidden:  site.HeroHidden,
		Storefront:  site.Storefront,
	}, nil
}

func (s spaPageSource) PublicEventSlugs(ctx context.Context) ([]string, error) {
	return s.events.PublicSlugs(ctx)
}

func (s spaPageSource) PublicSeriesSlugs(ctx context.Context) ([]string, error) {
	return s.series.PublicSlugs(ctx)
}

type emailJobStoreAdapter struct {
	repo *repositories.EmailJobRepository
}

func (a emailJobStoreAdapter) Claim(ctx context.Context, now, staleBefore time.Time, limit int) ([]emailqueue.Job, error) {
	rows, err := a.repo.Claim(ctx, now, staleBefore, limit)
	if err != nil {
		return nil, err
	}
	out := make([]emailqueue.Job, len(rows))
	for i, r := range rows {
		out[i] = emailqueue.Job{
			ID:            r.ID,
			Recipient:     r.Recipient,
			Subject:       r.Subject,
			Payload:       r.Payload,
			Status:        r.Status,
			Attempts:      r.Attempts,
			MaxAttempts:   r.MaxAttempts,
			NextAttemptAt: r.NextAttemptAt,
			LockedAt:      r.LockedAt,
			SentAt:        r.SentAt,
			LastError:     r.LastError,
		}
	}
	return out, nil
}

func (a emailJobStoreAdapter) MarkSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return a.repo.MarkSent(ctx, id, sentAt)
}

func (a emailJobStoreAdapter) MarkRetry(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, lastError string, now time.Time) error {
	return a.repo.MarkRetry(ctx, id, nextAttemptAt, lastError, now)
}

func (a emailJobStoreAdapter) MarkFailed(ctx context.Context, id uuid.UUID, lastError string, now time.Time) error {
	return a.repo.MarkFailed(ctx, id, lastError, now)
}
