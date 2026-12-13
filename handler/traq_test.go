package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/openapi"
	traqAPI "github.com/traPtitech/anke-to/traq"
)

func TestTraqEndpointsCacheAndSingleflight(t *testing.T) {
	t.Parallel()

	userID := uuid.NewString()
	iconID := uuid.NewString()
	groupID := uuid.NewString()
	stampID := uuid.NewString()
	stampFileID := uuid.NewString()
	channelID := uuid.NewString()

	var usersHits, groupsHits, stampsHits, channelsHits atomic.Int32
	gate := make(chan struct{})
	var closeGateOnce sync.Once

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/users":
			usersHits.Add(1)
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
		case "/groups":
			groupsHits.Add(1)
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":          groupID,
					"name":        "SysAd",
					"description": "",
					"type":        "",
					"icon":        iconID,
					"members": []map[string]any{
						{"id": userID, "role": "admin"},
					},
					"createdAt": "2026-01-01T00:00:00Z",
					"updatedAt": "2026-01-01T00:00:00Z",
					"admins":    []string{userID},
				},
			})
		case "/stamps":
			stampsHits.Add(1)
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":        stampID,
					"name":      "thumbsup",
					"creatorId": userID,
					"createdAt": "2026-01-01T00:00:00Z",
					"updatedAt": "2026-01-01T00:00:00Z",
					"fileId":    stampFileID,
					"isUnicode": false,
				},
			})
		case "/channels":
			channelsHits.Add(1)
			<-gate
			_ = json.NewEncoder(w).Encode(map[string]any{
				"public": []map[string]any{
					{
						"id":       channelID,
						"parentId": nil,
						"archived": false,
						"force":    false,
						"topic":    "",
						"name":     "general",
						"children": []string{},
					},
				},
				"dm": []any{},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	h := Handler{
		TraqClient: traqAPI.NewTraqAPIClientWithCacheTTL(srv.URL, 200*time.Millisecond),
		traqCache:  newTraqResponseCache(),
	}

	e := echo.New()

	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/traq/users", nil)
		require.NoError(t, h.GetTraqUsers(e.NewContext(req, rec)))
		assert.Equal(t, http.StatusOK, rec.Code)

		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "/api/traq/groups", nil)
		require.NoError(t, h.GetTraqGroups(e.NewContext(req, rec)))
		assert.Equal(t, http.StatusOK, rec.Code)

		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "/api/traq/stamps", nil)
		require.NoError(t, h.GetTraqStamps(e.NewContext(req, rec)))
		assert.Equal(t, http.StatusOK, rec.Code)
	}
	assert.Equal(t, int32(1), usersHits.Load())
	assert.Equal(t, int32(1), groupsHits.Load())
	assert.Equal(t, int32(1), stampsHits.Load())

	const concurrency = 10
	var wg sync.WaitGroup
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/traq/channels", nil)
			err := h.GetTraqChannels(e.NewContext(req, rec))
			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, rec.Code)
			var channels openapi.TraqChannels
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &channels))
			require.Len(t, channels, 1)
			assert.Equal(t, "/general", *channels[0].Path)
		}()
	}

	time.Sleep(25 * time.Millisecond)
	closeGateOnce.Do(func() { close(gate) })
	wg.Wait()
	assert.Equal(t, int32(1), channelsHits.Load())

	time.Sleep(250 * time.Millisecond)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/traq/users", nil)
	require.NoError(t, h.GetTraqUsers(e.NewContext(req, rec)))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, int32(2), usersHits.Load())

	unifiedHandler := Handler{
		TraqClient: traqAPI.NewTraqAPIClientWithCacheTTL(srv.URL, 200*time.Millisecond),
		traqCache:  newTraqResponseCache(),
	}
	beforeUnified := usersHits.Load()
	_, err := unifiedHandler.TraqClient.GetUsers(t.Context())
	require.NoError(t, err)
	assert.Equal(t, beforeUnified+1, usersHits.Load())

	time.Sleep(120 * time.Millisecond)
	rec = httptest.NewRecorder()
	require.NoError(t, unifiedHandler.GetTraqUsers(e.NewContext(httptest.NewRequest(http.MethodGet, "/api/traq/users", nil), rec)))
	assert.Equal(t, beforeUnified+1, usersHits.Load())

	time.Sleep(110 * time.Millisecond)
	rec = httptest.NewRecorder()
	require.NoError(t, unifiedHandler.GetTraqUsers(e.NewContext(httptest.NewRequest(http.MethodGet, "/api/traq/users", nil), rec)))
	assert.Equal(t, beforeUnified+2, usersHits.Load())

	uncached := Handler{
		TraqClient: traqAPI.NewTraqAPIClientWithCacheTTL(srv.URL, 0),
		traqCache:  newTraqResponseCache(),
	}
	beforeUncached := usersHits.Load()
	for i := 0; i < 2; i++ {
		rec = httptest.NewRecorder()
		require.NoError(t, uncached.GetTraqUsers(e.NewContext(httptest.NewRequest(http.MethodGet, "/api/traq/users", nil), rec)))
	}
	assert.Equal(t, beforeUncached+2, usersHits.Load())
}
