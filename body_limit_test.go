package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildJSONPayloadWithExactSize(t *testing.T, targetBytes int) []byte {
	t.Helper()
	base := map[string]any{
		"title":                       "Size Test",
		"description":                 "",
		"questions":                   []any{},
		"admin":                       map[string]any{"users": []string{"alice"}, "groups": []string{}},
		"target":                      map[string]any{"users": []string{}, "groups": []string{}},
		"is_published":                false,
		"is_anonymous":                false,
		"is_duplicate_answer_allowed": false,
		"response_viewable_by":        "anyone",
	}
	raw, err := json.Marshal(base)
	require.NoError(t, err)
	padLen := targetBytes - len(raw)
	require.GreaterOrEqual(t, padLen, 0)
	base["description"] = strings.Repeat("a", padLen)
	padded, err := json.Marshal(base)
	require.NoError(t, err)
	require.Equal(t, targetBytes, len(padded))
	return padded
}

func TestRequestBodyLimitWithOpenAPIValidator(t *testing.T) {
	t.Parallel()

	// Echo の BodyLimit("2M") は 2MiB ではなく 10 進の 2,000,000 バイト境界で判定する
	const twoMB = 2_000_000

	newTestEcho := func() *echo.Echo {
		e := echo.New()
		configureBaseMiddlewares(e)
		e.POST("/api/questionnaires", func(c echo.Context) error {
			body, err := io.ReadAll(c.Request().Body)
			if err != nil {
				return err
			}
			return c.JSON(http.StatusCreated, map[string]int{"bytes": len(body)})
		})
		return e
	}

	t.Run("accepts under 2MB", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho()
		payload := buildJSONPayloadWithExactSize(t, twoMB-1024)
		req := httptest.NewRequest(http.MethodPost, "http://localhost:1323/api/questionnaires", bytes.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	})

	t.Run("accepts exact 2MB", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho()
		payload := buildJSONPayloadWithExactSize(t, twoMB)
		req := httptest.NewRequest(http.MethodPost, "http://localhost:1323/api/questionnaires", bytes.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	})

	t.Run("rejects over 2MB with Content-Length", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho()
		payload := buildJSONPayloadWithExactSize(t, twoMB+1)
		req := httptest.NewRequest(http.MethodPost, "http://localhost:1323/api/questionnaires", bytes.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
	})

	t.Run("rejects chunked streaming request over 2MB without Content-Length", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho()
		srv := httptest.NewServer(e)
		defer srv.Close()

		payload := buildJSONPayloadWithExactSize(t, twoMB+1024)
		pr, pw := io.Pipe()
		go func() {
			_, _ = pw.Write(payload)
			_ = pw.Close()
		}()

		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/api/questionnaires", pr)
		require.NoError(t, err)
		req.Host = "localhost:1323"
		req.ContentLength = -1
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		resp, err := srv.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
	})
}
