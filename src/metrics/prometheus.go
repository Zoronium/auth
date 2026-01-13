package metrics

import (
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"
)

var (
	// HTTP Metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "auth_http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// Auth-specific Metrics
	loginAttemptsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_login_attempts_total",
			Help: "Total number of login attempts",
		},
		[]string{"status"}, // success, failure
	)

	tokenRefreshTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_token_refresh_total",
			Help: "Total number of token refreshes",
		},
		[]string{"status"}, // success, failure
	)

	tokenRevocationsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "auth_token_revocations_total",
			Help: "Total number of token revocations",
		},
	)

	activeUsersGauge = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "auth_active_users",
			Help: "Number of active users",
		},
	)
)

// RecordLoginAttempt records a login attempt
func RecordLoginAttempt(success bool) {
	status := "failure"
	if success {
		status = "success"
	}
	loginAttemptsTotal.WithLabelValues(status).Inc()
}

// RecordTokenRefresh records a token refresh
func RecordTokenRefresh(success bool) {
	status := "failure"
	if success {
		status = "success"
	}
	tokenRefreshTotal.WithLabelValues(status).Inc()
}

// RecordTokenRevocation records a token revocation
func RecordTokenRevocation() {
	tokenRevocationsTotal.Inc()
}

// SetActiveUsers sets the active users count
func SetActiveUsers(count float64) {
	activeUsersGauge.Set(count)
}

// PrometheusHandler returns a Fiber handler for Prometheus metrics
func PrometheusHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		handler := fasthttpadaptor.NewFastHTTPHandler(promhttp.Handler())
		handler(c.Context())
		return nil
	}
}
