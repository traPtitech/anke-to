package traq

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageLimit(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 10000, MessageLimit)
}

func TestWebhookPostMessage(t *testing.T) {
	var returnCode atomic.Int32
	returnCode.Store(http.StatusNoContent)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/hook-1", r.URL.Path)
		assert.NotEmpty(t, r.Header.Get("X-TRAQ-Signature"))
		w.WriteHeader(int(returnCode.Load()))
		_, _ = w.Write([]byte("webhook response"))
	}))
	defer srv.Close()

	w := NewWebhook()
	t.Setenv("TRAQ_WEBHOOK_BASE_URL", srv.URL)
	t.Setenv("TRAQ_WEBHOOK_SECRET", "test-secret")

	t.Run("empty TRAQ_WEBHOOK_ID skips HTTP request", func(t *testing.T) {
		t.Setenv("TRAQ_WEBHOOK_ID", "")
		require.NoError(t, w.PostMessage("hello"))
	})

	t.Run("2xx succeeds", func(t *testing.T) {
		t.Setenv("TRAQ_WEBHOOK_ID", "hook-1")
		returnCode.Store(http.StatusNoContent)
		require.NoError(t, w.PostMessage("hello"))
	})

	t.Run("non-2xx returns error", func(t *testing.T) {
		t.Setenv("TRAQ_WEBHOOK_ID", "hook-1")
		returnCode.Store(http.StatusBadGateway)
		err := w.PostMessage("hello")
		require.Error(t, err)
		assert.EqualError(t, err, "webhook request failed with status 502")
	})
}
