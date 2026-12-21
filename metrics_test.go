package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readCounterValue(t *testing.T, c prometheus.Counter) float64 {
	t.Helper()
	var m dto.Metric
	require.NoError(t, c.Write(&m))
	return m.GetCounter().GetValue()
}

func readGaugeValue(t *testing.T, g prometheus.Gauge) float64 {
	t.Helper()
	var m dto.Metric
	require.NoError(t, g.Write(&m))
	return m.GetGauge().GetValue()
}

func TestPrometheusMiddlewareAndHandler(t *testing.T) {
	e := echo.New()
	e.Use(prometheusMiddleware())
	e.GET("/api/test-metrics/:id", func(c *echo.Context) error {
		if c.Param("id") == "abort" {
			panic(http.ErrAbortHandler)
		}
		if c.Param("id") == "notfound" {
			return echo.NewHTTPError(http.StatusNotFound, "not found")
		}
		if c.Param("id") == "boom" {
			return errors.New("unexpected")
		}
		return c.String(http.StatusOK, "ok")
	})

	t.Run("200 OK increments labeled counter", func(t *testing.T) {
		before := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "/api/test-metrics/:id", "200"))

		req := httptest.NewRequest(http.MethodGet, "/api/test-metrics/123", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		after := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "/api/test-metrics/:id", "200"))
		assert.Equal(t, before+1, after)
	})

	t.Run("HTTPError 404 is recorded under its HTTP code", func(t *testing.T) {
		before := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "/api/test-metrics/:id", "404"))

		req := httptest.NewRequest(http.MethodGet, "/api/test-metrics/notfound", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		after := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "/api/test-metrics/:id", "404"))
		assert.Equal(t, before+1, after)
	})

	t.Run("unexpected error is recorded as 500", func(t *testing.T) {
		before := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "/api/test-metrics/:id", "500"))

		req := httptest.NewRequest(http.MethodGet, "/api/test-metrics/boom", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		after := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "/api/test-metrics/:id", "500"))
		assert.Equal(t, before+1, after)
	})

	t.Run("unmatched path avoids raw URL cardinality", func(t *testing.T) {
		before := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "unmatched", "404"))

		req := httptest.NewRequest(http.MethodGet, "/no/such/path/999", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		after := readCounterValue(t, echoRequestsTotal.WithLabelValues(http.MethodGet, "unmatched", "404"))
		assert.Equal(t, before+1, after)
	})

	t.Run("unmatched HTTP method is normalized to OTHER", func(t *testing.T) {
		before := readCounterValue(t, echoRequestsTotal.WithLabelValues("OTHER", "/api/test-metrics/:id", "405"))

		req := httptest.NewRequest("PROPFIND", "/api/test-metrics/123", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		after := readCounterValue(t, echoRequestsTotal.WithLabelValues("OTHER", "/api/test-metrics/:id", "405"))
		assert.Equal(t, before+1, after)
	})

	t.Run("/metrics endpoint serves Prometheus and Go runtime metrics", func(t *testing.T) {
		handler := newMetricsHandler()
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		body := rec.Body.String()
		assert.Contains(t, body, "echo_requests_total")
		assert.Contains(t, body, "echo_request_duration_seconds_bucket")
		assert.Contains(t, body, "echo_requests_in_flight")
		assert.Contains(t, body, "go_goroutines")
	})

	t.Run("pprof handler uses dedicated mux scoped to pprof endpoints", func(t *testing.T) {
		http.DefaultServeMux.HandleFunc("/secret-default-mux", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTeapot)
		})

		handler := newPprofHandler()
		recPprof := httptest.NewRecorder()
		handler.ServeHTTP(recPprof, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
		assert.Equal(t, http.StatusOK, recPprof.Code)

		recLeak := httptest.NewRecorder()
		handler.ServeHTTP(recLeak, httptest.NewRequest(http.MethodGet, "/secret-default-mux", nil))
		assert.Equal(t, http.StatusNotFound, recLeak.Code)
	})

	t.Run("panic in handler still decrements in-flight gauge", func(t *testing.T) {
		before := readGaugeValue(t, echoRequestsInFlight)
		req := httptest.NewRequest(http.MethodGet, "/api/test-metrics/abort", nil)
		rec := httptest.NewRecorder()
		assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
			e.ServeHTTP(rec, req)
		})
		after := readGaugeValue(t, echoRequestsInFlight)
		assert.Equal(t, before, after)
	})
}
