package main

import (
	"errors"
	"net/http"
	"net/http/pprof"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	echoRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "echo_requests_total",
			Help: "Total number of HTTP requests processed by Echo.",
		},
		[]string{"method", "path", "status"},
	)

	echoRequestDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "echo_request_duration_seconds",
			Help:    "Duration of HTTP requests processed by Echo in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	echoRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "echo_requests_in_flight",
			Help: "Current number of HTTP requests being processed by Echo.",
		},
	)
)

func prometheusMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			echoRequestsInFlight.Inc()
			defer echoRequestsInFlight.Dec()
			start := time.Now()
			err := next(c)
			duration := time.Since(start).Seconds()

			path := c.Path()
			if path == "" {
				path = "unmatched"
			}

			statusCode := c.Response().Status
			if err != nil {
				var httpErr *echo.HTTPError
				if errors.As(err, &httpErr) {
					statusCode = httpErr.Code
				} else if statusCode == 0 || statusCode == http.StatusOK {
					statusCode = http.StatusInternalServerError
				}
			}

			status := strconv.Itoa(statusCode)
			method := normalizeHTTPMethod(c.Request().Method)

			echoRequestsTotal.WithLabelValues(method, path, status).Inc()
			echoRequestDurationSeconds.WithLabelValues(method, path, status).Observe(duration)

			return err
		}
	}
}

func normalizeHTTPMethod(method string) string {
	switch method {
	case http.MethodGet,
		http.MethodHead,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

func newMetricsHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	return mux
}

func newPprofHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

func startMetricsServer(addr string, logger echo.Logger) {
	srv := &http.Server{
		Addr:              addr,
		Handler:           newMetricsHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Errorf("metrics server failed: %+v", err)
	}
}

func startPprofServer(addr string, logger echo.Logger) {
	srv := &http.Server{
		Addr:              addr,
		Handler:           newPprofHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Errorf("pprof server failed: %+v", err)
	}
}
