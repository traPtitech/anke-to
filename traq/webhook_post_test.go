package traq

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookPostMessageSignsBodyForTraQ(t *testing.T) {
	const secret, message = "test-secret", "## 新しいアンケート\nhttps://anke-to.trap.jp/questionnaires/1"
	var got *http.Request
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	t.Setenv("TRAQ_WEBHOOK_BASE_URL", srv.URL+"/")
	t.Setenv("TRAQ_WEBHOOK_SECRET", secret)
	t.Setenv("TRAQ_WEBHOOK_ID", " hook-1 ")

	require.NoError(t, NewWebhook().PostMessage(message))

	require.NotNil(t, got)
	assert.Equal(t, http.MethodPost, got.Method)
	assert.Equal(t, "/hook-1", got.URL.Path, "trailing slash and surrounding spaces are normalised")
	assert.Equal(t, "1", got.URL.Query().Get("embed"))
	assert.Equal(t, "text/plain; charset=UTF-8", got.Header.Get("Content-Type"))
	assert.Equal(t, message, string(gotBody))
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(message))
	assert.Equal(t, hex.EncodeToString(mac.Sum(nil)), got.Header.Get("X-TRAQ-Signature"))
}

func TestWebhookPostMessageReportsTransportFailures(t *testing.T) {
	t.Setenv("TRAQ_WEBHOOK_SECRET", "s")
	t.Setenv("TRAQ_WEBHOOK_ID", "hook-1")

	t.Run("unparsable base URL", func(t *testing.T) {
		t.Setenv("TRAQ_WEBHOOK_BASE_URL", "http://bad host\x7f")
		assert.EqualError(t, NewWebhook().PostMessage("hello"), "failed to create webhook request")
	})

	t.Run("unreachable server", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		addr := ln.Addr().String()
		require.NoError(t, ln.Close())
		t.Setenv("TRAQ_WEBHOOK_BASE_URL", "http://"+addr)
		assert.EqualError(t, NewWebhook().PostMessage("hello"), "failed to send webhook request")
	})

	t.Run("connection dropped mid response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("partial"))
		}))
		defer srv.Close()
		t.Setenv("TRAQ_WEBHOOK_BASE_URL", srv.URL)
		assert.EqualError(t, NewWebhook().PostMessage("hello"), "failed to read response body")
	})
}
