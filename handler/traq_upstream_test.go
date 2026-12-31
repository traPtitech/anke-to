package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/controller"
	traqAPI "github.com/traPtitech/anke-to/traq"
)

type traqEndpoint struct {
	path   string
	handle func(Handler, *echo.Context) error
}

var traqListEndpoints = []traqEndpoint{
	{"/users", Handler.GetTraqUsers},
	{"/groups", Handler.GetTraqGroups},
	{"/stamps", Handler.GetTraqStamps},
	{"/channels", Handler.GetTraqChannels},
}

func newTraqHandler(baseURL string, ttl time.Duration) Handler {
	return Handler{
		TraqClient:     traqAPI.NewTraqAPIClientWithCacheTTL(baseURL, ttl),
		traqCache:      newTraqResponseCache(),
		publicChannels: &publicChannels{},
	}
}

func callTraq(ctx context.Context, t *testing.T, h Handler, ep traqEndpoint) (*httptest.ResponseRecorder, error) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/traq"+ep.path, nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	return rec, ep.handle(h, echo.New().NewContext(req, rec))
}

func httpStatusOf(t *testing.T, err error) int {
	t.Helper()
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	return httpErr.Code
}

func TestTraqListEndpointsReportUpstreamOutageWithoutCachingIt(t *testing.T) {
	t.Parallel()
	id, icon := uuid.NewString(), uuid.NewString()
	healthyBody := map[string]any{
		"/users":    []any{map[string]any{"id": id, "name": "alice", "displayName": "Alice", "iconFileId": icon, "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"}},
		"/groups":   []any{map[string]any{"id": id, "name": "g", "description": "", "type": "", "icon": icon, "members": []any{}, "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z", "admins": []string{}}},
		"/stamps":   []any{map[string]any{"id": id, "name": "s", "creatorId": id, "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z", "fileId": icon, "isUnicode": false, "hasThumbnail": true}},
		"/channels": map[string]any{"public": []any{}, "dm": []any{}},
	}

	for _, ttl := range []time.Duration{0, time.Minute} {
		for _, ep := range traqListEndpoints {
			t.Run(ep.path+" ttl="+ttl.String(), func(t *testing.T) {
				t.Parallel()
				var down atomic.Bool
				down.Store(true)
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if down.Load() {
						http.Error(w, "maintenance", http.StatusServiceUnavailable)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(healthyBody[r.URL.Path])
				}))
				defer srv.Close()
				h := newTraqHandler(srv.URL, ttl)

				_, err := callTraq(context.Background(), t, h, ep)
				assert.Equal(t, http.StatusInternalServerError, httpStatusOf(t, err))

				down.Store(false)
				rec, err := callTraq(context.Background(), t, h, ep)
				require.NoError(t, err, "a failed fetch must not be served from cache after recovery")
				assert.Equal(t, http.StatusOK, rec.Code)
			})
		}
	}
}

func TestTraqListEndpointsRejectMalformedIdentifiers(t *testing.T) {
	t.Parallel()
	good := uuid.NewString()
	user := func(id, icon string) map[string]any {
		return map[string]any{"id": id, "name": "alice", "displayName": "Alice", "iconFileId": icon, "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"}
	}
	group := func(id, member string) map[string]any {
		return map[string]any{"id": id, "name": "g", "description": "", "type": "", "icon": good, "members": []any{map[string]any{"id": member, "role": ""}}, "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z", "admins": []string{}}
	}
	stamp := func(id, file string) map[string]any {
		return map[string]any{"id": id, "name": "s", "creatorId": good, "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z", "fileId": file, "isUnicode": false, "hasThumbnail": true}
	}
	for _, tc := range []struct {
		name string
		ep   traqEndpoint
		body any
	}{
		{"user id", traqListEndpoints[0], []any{user("x", good)}},
		{"user icon", traqListEndpoints[0], []any{user(good, "x")}},
		{"group id", traqListEndpoints[1], []any{group("x", good)}},
		{"group member id", traqListEndpoints[1], []any{group(good, "x")}},
		{"stamp id", traqListEndpoints[2], []any{stamp("x", good)}},
		{"stamp file id", traqListEndpoints[2], []any{stamp(good, "x")}},
		{"channel id", traqListEndpoints[3], map[string]any{"public": []any{map[string]any{"id": "x", "name": "c", "archived": false, "force": false, "topic": "", "children": []string{}}}, "dm": []any{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(tc.body)
			}))
			defer srv.Close()
			_, err := callTraq(context.Background(), t, newTraqHandler(srv.URL, time.Minute), tc.ep)
			assert.Equal(t, http.StatusInternalServerError, httpStatusOf(t, err))
		})
	}
}

func TestTraqListEndpointReturnsWhenCallerGivesUp(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := callTraq(ctx, t, newTraqHandler(srv.URL, time.Minute), traqListEndpoints[0])
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func TestTraqChannelsWithoutListAreEmpty(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`null`))
	}))
	defer srv.Close()
	rec, err := callTraq(context.Background(), t, newTraqHandler(srv.URL, 0), traqListEndpoints[3])
	require.NoError(t, err)
	assert.JSONEq(t, `[]`, rec.Body.String())
}

func TestCurrentUserWithMalformedIDIsServerError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]any{map[string]any{"id": "not-a-uuid", "name": "alice", "displayName": "alice", "iconFileId": uuid.NewString(), "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"}})
	}))
	defer srv.Close()
	mw := &controller.Middleware{}
	h := newTraqHandler(srv.URL, time.Minute)
	h.Middleware = mw
	req := httptest.NewRequest(http.MethodGet, "/api/traq/users/me", nil)
	req.Header.Set("X-Forwarded-User", "alice")
	c := echo.New().NewContext(req, httptest.NewRecorder())
	err := mw.SetUserIDMiddleware(h.GetTraqUsersMe)(c)
	assert.Equal(t, http.StatusInternalServerError, httpStatusOf(t, err))
}
