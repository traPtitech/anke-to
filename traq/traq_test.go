package traq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCacheTTL(t *testing.T) {
	t.Run("seconds beyond duration range fall back like invalid durations", func(t *testing.T) {
		t.Setenv("TRAQ_CACHE_TTL", "9223372037")
		assert.Equal(t, time.Minute, ParseCacheTTL())
	})
	t.Run("default when empty", func(t *testing.T) {
		t.Setenv("TRAQ_CACHE_TTL", "")
		assert.Equal(t, 60*time.Second, ParseCacheTTL())
	})

	t.Run("duration string", func(t *testing.T) {
		t.Setenv("TRAQ_CACHE_TTL", "5s")
		assert.Equal(t, 5*time.Second, ParseCacheTTL())
	})

	t.Run("integer seconds", func(t *testing.T) {
		t.Setenv("TRAQ_CACHE_TTL", "15")
		assert.Equal(t, 15*time.Second, ParseCacheTTL())
	})

	t.Run("zero disables TTL", func(t *testing.T) {
		t.Setenv("TRAQ_CACHE_TTL", "0s")
		assert.Equal(t, time.Duration(0), ParseCacheTTL())
	})

	t.Run("negative or invalid falls back to default", func(t *testing.T) {
		t.Setenv("TRAQ_CACHE_TTL", "-5s")
		assert.Equal(t, 60*time.Second, ParseCacheTTL())

		t.Setenv("TRAQ_CACHE_TTL", "not-a-duration")
		assert.Equal(t, 60*time.Second, ParseCacheTTL())
	})
}

func TestETagCacheTransport_TTLAnd304AndSingleflightAndQueryBypass(t *testing.T) {
	t.Parallel()

	userID := uuid.NewString()
	iconID := uuid.NewString()

	var usersHits atomic.Int32
	var queryHits atomic.Int32
	var return304 atomic.Bool
	var return500 atomic.Bool
	var blockUsers atomic.Bool

	gate := make(chan struct{})
	var closeGateOnce sync.Once

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users" {
			http.NotFound(w, r)
			return
		}
		if r.URL.RawQuery != "" {
			queryHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("ETag", `"q-etag"`)
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":          userID,
					"name":        r.URL.Query().Get("name"),
					"displayName": "Filtered",
					"iconFileId":  iconID,
					"bot":         false,
					"state":       1,
					"updatedAt":   "2026-01-01T00:00:00Z",
				},
			})
			return
		}

		usersHits.Add(1)
		if blockUsers.Load() {
			<-gate
		}
		if return500.Load() {
			http.Error(w, "upstream error", http.StatusInternalServerError)
			return
		}
		if return304.Load() && r.Header.Get("If-None-Match") == `"v1"` {
			w.Header().Set("ETag", `"v1"`)
			w.WriteHeader(http.StatusNotModified)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", `"v1"`)
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":          userID,
				"name":        "alice",
				"displayName": "Alice",
				"iconFileId":  iconID,
				"bot":         false,
				"state":       1,
				"updatedAt":   "2026-01-01T00:00:00Z",
			},
		})
	}))
	defer srv.Close()

	client := NewTraqAPIClientWithCacheTTL(srv.URL, 150*time.Millisecond)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		users, err := client.GetUsersByName(ctx, "alice")
		require.NoError(t, err)
		require.Len(t, users, 1)
		assert.Equal(t, "alice", users[0].Name)
	}
	assert.Equal(t, int32(3), queryHits.Load())

	blockUsers.Store(true)
	const concurrency = 8
	var wg sync.WaitGroup
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			users, err := client.GetUsers(ctx)
			assert.NoError(t, err)
			require.Len(t, users, 1)
			assert.Equal(t, "alice", users[0].Name)
		}()
	}
	time.Sleep(25 * time.Millisecond)
	closeGateOnce.Do(func() { close(gate) })
	wg.Wait()
	blockUsers.Store(false)
	assert.Equal(t, int32(1), usersHits.Load())

	for i := 0; i < 3; i++ {
		users, err := client.GetUsers(ctx)
		require.NoError(t, err)
		require.Len(t, users, 1)
	}
	assert.Equal(t, int32(1), usersHits.Load())

	return304.Store(true)
	time.Sleep(180 * time.Millisecond)
	users, err := client.GetUsers(ctx)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, int32(2), usersHits.Load())

	users, err = client.GetUsers(ctx)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, int32(2), usersHits.Load())

	return304.Store(false)
	return500.Store(true)
	time.Sleep(180 * time.Millisecond)
	_, err = client.GetUsers(ctx)
	require.Error(t, err)
	assert.Equal(t, int32(3), usersHits.Load())

	return500.Store(false)
	return304.Store(true)
	users, err = client.GetUsers(ctx)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, "alice", users[0].Name)
	assert.Equal(t, int32(4), usersHits.Load())
}

func TestETagCacheTransport_TTLZeroBypassAndSizeCap(t *testing.T) {
	t.Parallel()

	userID := uuid.NewString()
	iconID := uuid.NewString()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		assert.Empty(t, r.Header.Get("If-None-Match"))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", `"v1"`)
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":          userID,
				"name":        "alice",
				"displayName": "Alice",
				"iconFileId":  iconID,
				"bot":         false,
				"state":       1,
				"updatedAt":   "2026-01-01T00:00:00Z",
			},
		})
	}))
	defer srv.Close()

	client := NewTraqAPIClientWithCacheTTL(srv.URL, 0)
	for i := 0; i < 3; i++ {
		users, err := client.GetUsers(context.Background())
		require.NoError(t, err)
		require.Len(t, users, 1)
	}
	assert.Equal(t, int32(3), hits.Load())

	t.Run("oversized upstream response fails cleanly", func(t *testing.T) {
		tr := newETagCacheTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Header:     make(http.Header),
				Body:       io.NopCloser(bytes.NewReader(bytes.Repeat([]byte("a"), maxTraqResponseBodyBytes+10))),
				Request:    req,
			}, nil
		}), time.Minute)
		req := httptest.NewRequest(http.MethodGet, "https://example.com/api/v3/users", nil)
		_, err := tr.RoundTrip(req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "exceeded")
	})
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestETagCacheTransport_WithBypassCache(t *testing.T) {
	t.Parallel()

	userID := uuid.NewString()
	iconID := uuid.NewString()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", fmt.Sprintf(`"v%d"`, n))
		name := "alice"
		if n >= 2 {
			name = "bob"
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":          userID,
				"name":        name,
				"displayName": name,
				"iconFileId":  iconID,
				"bot":         false,
				"state":       1,
				"updatedAt":   "2026-01-01T00:00:00Z",
			},
		})
	}))
	defer srv.Close()

	client := NewTraqAPIClientWithCacheTTL(srv.URL, time.Minute)
	users, err := client.GetUsers(context.Background())
	require.NoError(t, err)
	require.Equal(t, "alice", users[0].Name)

	cachedUsers, err := client.GetUsers(context.Background())
	require.NoError(t, err)
	require.Equal(t, "alice", cachedUsers[0].Name)
	assert.Equal(t, int32(1), hits.Load())

	freshUsers, err := client.GetUsers(WithBypassCache(context.Background()))
	require.NoError(t, err)
	require.Equal(t, "bob", freshUsers[0].Name)
	assert.Equal(t, int32(2), hits.Load())
}
