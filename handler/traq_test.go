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
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/controller"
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
					"displayName": "ありす",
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
					"id":           stampID,
					"name":         "thumbsup",
					"creatorId":    userID,
					"createdAt":    "2026-01-01T00:00:00Z",
					"updatedAt":    "2026-01-01T00:00:00Z",
					"fileId":       stampFileID,
					"isUnicode":    false,
					"hasThumbnail": true,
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
		var users []openapi.TraqUser
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &users))
		require.Len(t, users, 1)
		require.NotNil(t, users[0].DisplayName)
		assert.Equal(t, "ありす", *users[0].DisplayName)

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

func TestCurrentUserIsScopedToForwardedIdentity(t *testing.T) {
	t.Parallel()
	alice, bob, icon := uuid.New(), uuid.New(), uuid.New()
	user := func(id uuid.UUID, name string) map[string]any {
		return map[string]any{"id": id, "name": name, "displayName": name, "iconFileId": icon, "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"}
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("name") {
		case "alice":
			_ = json.NewEncoder(w).Encode([]any{user(alice, "alice")})
		case "bob":
			_ = json.NewEncoder(w).Encode([]any{user(bob, "bob")})
		case "absent":
			_ = json.NewEncoder(w).Encode([]any{})
		case "offline":
			w.WriteHeader(http.StatusServiceUnavailable)
		case "malformed":
			row := user(alice, "malformed")
			row["iconFileId"] = "invalid"
			_ = json.NewEncoder(w).Encode([]any{row})
		default:
			t.Errorf("unexpected lookup %s", r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer upstream.Close()
	mw := &controller.Middleware{}
	h := &Handler{Middleware: mw, TraqClient: traqAPI.NewTraqAPIClientWithCacheTTL(upstream.URL, time.Minute)}
	e := echo.New()
	e.Use(mw.SetUserIDMiddleware, mw.TraPMemberAuthenticate)
	openapi.RegisterHandlersWithBaseURL(e, h, "/api")
	for _, tc := range []struct {
		name   string
		status int
		id     uuid.UUID
	}{
		{"alice", 200, alice}, {"bob", 200, bob}, {"absent", 404, uuid.Nil}, {"malformed", 500, uuid.Nil}, {"offline", 500, uuid.Nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/traq/users/me", nil)
			req.Header.Set("X-Forwarded-User", tc.name)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code)
			if tc.status == http.StatusOK {
				var got openapi.TraqUser
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
				assert.Equal(t, openapi.TraqUser{Id: tc.id, Name: tc.name, DisplayName: &tc.name, IconFileId: icon}, got)
			}
		})
	}
}
