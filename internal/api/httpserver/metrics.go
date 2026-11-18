package httpserver

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	reqCount = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "weir_api_requests_total",
		Help: "API HTTP requests",
	}, []string{"method", "route", "status"})
	reqLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "weir_api_request_duration_seconds",
		Help:    "API HTTP request latency",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})
	authFailures = promauto.NewCounter(prometheus.CounterOpts{
		Name: "weir_api_auth_failures_total",
		Help: "API authentication failures",
	})
)

// Metrics wraps handlers with Prometheus instrumentation.
func Metrics(route string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		code := strconv.Itoa(sw.status)
		reqCount.WithLabelValues(r.Method, route, code).Inc()
		reqLatency.WithLabelValues(r.Method, route).Observe(time.Since(start).Seconds())
		if sw.status == http.StatusUnauthorized {
			authFailures.Inc()
		}
	})
}

// MetricsHandler exposes /metrics.
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}
