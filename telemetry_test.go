package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTracingEnabled(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"no endpoint", map[string]string{}, false},
		{"blank endpoint", map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": " "}, false},
		{"generic endpoint", map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://alloy:4318"}, true},
		{"traces endpoint", map[string]string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "http://alloy:4318/v1/traces"}, true},
		{"disabled", map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://alloy:4318", "OTEL_SDK_DISABLED": "TRUE"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tracingEnabled(lookupFrom(tt.env)))
		})
	}
}

func TestSetupTracingWithoutEndpointIsNoop(t *testing.T) {
	shutdown, err := setupTracing(context.Background(), lookupFrom(map[string]string{}))
	require.NoError(t, err)
	assert.NoError(t, shutdown(context.Background()))
}

// tracedServer は API と同じミドルウェア構成の echo を、スパンを recorder に記録するハンドラーで包む
func tracedServer(t *testing.T, logs *bytes.Buffer) (http.Handler, *tracetest.SpanRecorder) {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))

	e := echo.New()
	e.Use(newRequestLogger(newLogger("production", logs), "production"))
	e.Use(traceRouteMiddleware())
	e.GET("/api/questionnaires/:questionnaireID", func(c *echo.Context) error {
		switch c.Param("questionnaireID") {
		case "missing":
			return echo.NewHTTPError(http.StatusNotFound, "")
		case "broken":
			return errors.New("database is down")
		}
		return c.String(http.StatusOK, "ok")
	})
	return newAPIHandler(e,
		otelhttp.WithTracerProvider(tp),
		otelhttp.WithPropagators(propagation.TraceContext{}),
	), recorder
}

func serve(handler http.Handler, path string, header http.Header) int {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

func TestAPIHandlerTracing(t *testing.T) {
	t.Parallel()

	t.Run("names spans after the route, not the URL", func(t *testing.T) {
		t.Parallel()
		handler, recorder := tracedServer(t, &bytes.Buffer{})
		require.Equal(t, http.StatusOK, serve(handler, "/api/questionnaires/42", nil))

		spans := recorder.Ended()
		require.Len(t, spans, 1)
		assert.Equal(t, "GET /api/questionnaires/:questionnaireID", spans[0].Name())
		assert.Contains(t, spans[0].Attributes(), attribute.String("http.route", "/api/questionnaires/:questionnaireID"))
	})

	t.Run("continues the trace started in the browser", func(t *testing.T) {
		t.Parallel()
		handler, recorder := tracedServer(t, &bytes.Buffer{})
		const traceID = "4bf92f3577b34da6a3ce929d0e0e4736"
		req := httptest.NewRequest(http.MethodGet, "/api/questionnaires/1", nil)
		req.Header.Set("Traceparent", "00-"+traceID+"-00f067aa0ba902b7-01")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		spans := recorder.Ended()
		require.Len(t, spans, 1)
		assert.Equal(t, traceID, spans[0].SpanContext().TraceID().String())
		assert.Equal(t, `traceparent;desc="00-`+traceID+"-"+spans[0].SpanContext().SpanID().String()+`-01"`, rec.Header().Get("Server-Timing"),
			"the browser can link its resource timing to this trace")
		assert.Equal(t, "00f067aa0ba902b7", spans[0].Parent().SpanID().String())
	})

	t.Run("does not expose unsampled traces", func(t *testing.T) {
		t.Parallel()
		handler, _ := tracedServer(t, &bytes.Buffer{})
		req := httptest.NewRequest(http.MethodGet, "/api/questionnaires/1", nil)
		req.Header.Set("Traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-00")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Empty(t, rec.Header().Get("Server-Timing"))
	})

	t.Run("marks server errors only", func(t *testing.T) {
		t.Parallel()
		handler, recorder := tracedServer(t, &bytes.Buffer{})
		assert.Equal(t, http.StatusNotFound, serve(handler, "/api/questionnaires/missing", nil))
		assert.Equal(t, http.StatusInternalServerError, serve(handler, "/api/questionnaires/broken", nil))

		spans := recorder.Ended()
		require.Len(t, spans, 2)
		assert.Equal(t, codes.Unset, spans[0].Status().Code, "a 404 is an expected outcome, not a failure")
		assert.Equal(t, codes.Error, spans[1].Status().Code)
		// 説明は otelhttp が応答コードから設定し直すため、原因は exception イベントで残す
		require.Len(t, spans[1].Events(), 1)
		assert.Contains(t, spans[1].Events()[0].Attributes, attribute.String("exception.message", "database is down"))
	})

	t.Run("names unmatched routes without the raw URL", func(t *testing.T) {
		t.Parallel()
		handler, recorder := tracedServer(t, &bytes.Buffer{})
		serve(handler, "/api/no/such/path/123", nil)
		spans := recorder.Ended()
		require.Len(t, spans, 1)
		assert.NotContains(t, spans[0].Name(), "123")
	})
}

func TestRequestLogCarriesTraceID(t *testing.T) {
	t.Parallel()
	logs := &bytes.Buffer{}
	handler, recorder := tracedServer(t, logs)
	serve(handler, "/api/questionnaires/broken", nil)

	var entry map[string]any
	require.NoError(t, json.Unmarshal(logs.Bytes(), &entry), logs.String())
	spans := recorder.Ended()
	require.Len(t, spans, 1)
	assert.Equal(t, spans[0].SpanContext().TraceID().String(), entry["trace_id"])
	assert.Equal(t, "/api/questionnaires/:questionnaireID", entry["route"])
	assert.Equal(t, float64(http.StatusInternalServerError), entry["status"])
	assert.Equal(t, "ERROR", entry["level"])
	assert.Equal(t, "database is down", entry["error"])
	assert.Contains(t, entry, "latency_ms")
	assert.Contains(t, entry, "remote_ip")
	assert.Contains(t, entry, "user_agent")
}

func TestRequestLogInTestEnvironment(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	e := echo.New()
	e.Use(newRequestLogger(newLogger("test", &logs), "test"))
	e.GET("/items/:id", func(c *echo.Context) error {
		if c.Param("id") == "broken" {
			return errors.New("database is down")
		}
		return c.NoContent(http.StatusOK)
	})
	headers := http.Header{"User-Agent": {"test-browser"}}
	for _, tc := range []struct {
		id     string
		status int
		want   string
	}{
		{"42", http.StatusOK, `level=INFO msg=request method=GET uri="/items/42?page=2" status=200`},
		{"broken", http.StatusInternalServerError, `level=ERROR msg=request method=GET uri="/items/broken?page=2" status=500 error="database is down"`},
	} {
		logs.Reset()
		require.Equal(t, tc.status, serve(e, "http://example.test/items/"+tc.id+"?page=2", headers))
		assert.True(t, strings.HasSuffix(strings.TrimSpace(logs.String()), tc.want), logs.String())
	}
}

func TestLoggerFormat(t *testing.T) {
	t.Parallel()
	var prod, staging, dev bytes.Buffer
	newLogger("production", &prod).Info("hello")
	newLogger("staging", &staging).Info("hello")
	newLogger("dev", &dev).Info("hello")
	assert.True(t, json.Valid(prod.Bytes()), "production logs are JSON so Loki can extract fields")
	assert.True(t, json.Valid(staging.Bytes()), "anke-to-dev runs with ENV=staging")
	assert.True(t, strings.HasPrefix(dev.String(), "time="), "local logs stay readable")
	assert.NotContains(t, prod.String(), "trace_id", "no trace id outside a request")
}
