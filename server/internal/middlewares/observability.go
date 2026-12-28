package middlewares

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
)

// HeaderRequestID is the HTTP header used to correlate requests across logs and clients.
const HeaderRequestID = "X-Request-ID"

const unmatchedRouteLabel = "unmatched"

// RequestID returns the correlation ID attached to the current request.
func RequestID(c fiber.Ctx) string {
	if id := requestid.FromContext(c); id != "" {
		return id
	}
	if id := c.GetRespHeader(HeaderRequestID); id != "" {
		return id
	}
	return c.Get(HeaderRequestID)
}

// RouteStat summarizes in-memory HTTP metrics for a single route pattern.
type RouteStat struct {
	Method         string  `json:"method"`
	Route          string  `json:"route"`
	Total          uint64  `json:"total"`
	Errors5xx      uint64  `json:"errors_5xx"`
	Conflicts409   uint64  `json:"conflicts_409"`
	TotalLatencyMs int64   `json:"total_latency_ms"`
	AvgLatencyMs   float64 `json:"avg_latency_ms"`
	MaxLatencyMs   int64   `json:"max_latency_ms"`
}

// MetricsSnapshot is the JSON payload returned by the internal admin metrics endpoint.
type MetricsSnapshot struct {
	GeneratedAt time.Time   `json:"generated_at"`
	Routes      []RouteStat `json:"routes"`
}

type routeKey struct {
	method string
	route  string
}

type routeCounter struct {
	total          uint64
	errors5xx      uint64
	conflicts409   uint64
	totalLatencyMs int64
	maxLatencyMs   int64
}

// RouteMetrics collects bounded per-route counters and latency in memory.
type RouteMetrics struct {
	mu    sync.RWMutex
	stats map[routeKey]*routeCounter
}

// NewRouteMetrics creates an empty in-memory route metrics collector.
func NewRouteMetrics() *RouteMetrics {
	return &RouteMetrics{
		stats: make(map[routeKey]*routeCounter),
	}
}

// Middleware records request count, 5xx errors, 409 conflicts, and latency per route pattern.
func (rm *RouteMetrics) Middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latencyMs := time.Since(start).Milliseconds()

		status := c.Response().StatusCode()
		if err != nil {
			status = errorStatusCode(err)
		}

		route := resolveRoutePattern(c, status)
		rm.record(c.Method(), route, status, latencyMs)
		return err
	}
}

// Handler serves the current metrics snapshot as JSON for restricted admin endpoints.
func (rm *RouteMetrics) Handler() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(rm.Snapshot())
	}
}

// Snapshot returns a sorted point-in-time copy of all collected route metrics.
func (rm *RouteMetrics) Snapshot() MetricsSnapshot {
	rm.mu.RLock()
	routes := make([]RouteStat, 0, len(rm.stats))
	for k, v := range rm.stats {
		avg := 0.0
		if v.total > 0 {
			avg = float64(v.totalLatencyMs) / float64(v.total)
		}
		routes = append(routes, RouteStat{
			Method:         k.method,
			Route:          k.route,
			Total:          v.total,
			Errors5xx:      v.errors5xx,
			Conflicts409:   v.conflicts409,
			TotalLatencyMs: v.totalLatencyMs,
			AvgLatencyMs:   avg,
			MaxLatencyMs:   v.maxLatencyMs,
		})
	}
	rm.mu.RUnlock()

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Total != routes[j].Total {
			return routes[i].Total > routes[j].Total
		}
		if routes[i].Method != routes[j].Method {
			return routes[i].Method < routes[j].Method
		}
		return routes[i].Route < routes[j].Route
	})

	return MetricsSnapshot{
		GeneratedAt: time.Now().UTC(),
		Routes:      routes,
	}
}

func (rm *RouteMetrics) record(method, route string, status int, latencyMs int64) {
	if latencyMs < 0 {
		latencyMs = 0
	}

	key := routeKey{method: method, route: route}
	rm.mu.Lock()
	defer rm.mu.Unlock()

	counter, ok := rm.stats[key]
	if !ok {
		counter = &routeCounter{}
		rm.stats[key] = counter
	}

	counter.total++
	counter.totalLatencyMs += latencyMs
	if latencyMs > counter.maxLatencyMs {
		counter.maxLatencyMs = latencyMs
	}
	if status >= fiber.StatusInternalServerError {
		counter.errors5xx++
	}
	if status == fiber.StatusConflict {
		counter.conflicts409++
	}
}

func resolveRoutePattern(c fiber.Ctx, status int) string {
	r := c.Route()
	if r == nil || r.Path == "" {
		return unmatchedRouteLabel
	}
	if status == fiber.StatusNotFound && r.Path == "/" {
		return unmatchedRouteLabel
	}
	return r.Path
}

func errorStatusCode(err error) int {
	var ve *lib.ErrValidationFailed
	if errors.As(err, &ve) {
		return fiber.StatusUnprocessableEntity
	}

	var fe *fiber.Error
	if errors.As(err, &fe) {
		return fe.Code
	}

	status, _ := apperr.From(err)
	return status
}
