package traq

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTraqAPIClientIsConfiguredFromEnvironment(t *testing.T) {
	var gotAuth atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth.Store(r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	t.Setenv("TRAQ_API_BASE_URL", "  "+srv.URL+"  ")
	t.Setenv("TRAQ_BOT_TOKEN", "bot-token")
	t.Setenv("TRAQ_CACHE_TTL", "7s")

	client := NewTraqAPIClient()

	assert.Equal(t, 7*time.Second, client.CacheTTL())
	users, err := client.GetUsers(context.Background())
	require.NoError(t, err)
	assert.Empty(t, users)
	assert.Equal(t, "Bearer bot-token", gotAuth.Load())
}

func TestNilClientHasNoCache(t *testing.T) {
	t.Parallel()
	var client *APIClient
	assert.Zero(t, client.CacheTTL())
}

func TestAPIClientSurfacesUpstreamErrors(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	client := NewTraqAPIClientWithCacheTTL(srv.URL, time.Minute)
	ctx := context.Background()
	const id = "0190e7a4-0000-7000-8000-000000000000"

	for name, call := range map[string]func() error{
		"GetGroupMembers": func() error { _, err := client.GetGroupMembers(ctx, id); return err },
		"GetUserTraqID":   func() error { _, err := client.GetUserTraqID(ctx, id); return err },
		"GetGroupName":    func() error { _, err := client.GetGroupName(ctx, id); return err },
		"GetUsers":        func() error { _, err := client.GetUsers(ctx); return err },
		"GetUsersByName":  func() error { _, err := client.GetUsersByName(ctx, "alice"); return err },
		"GetGroups":       func() error { _, err := client.GetGroups(ctx); return err },
		"GetStamps":       func() error { _, err := client.GetStamps(ctx); return err },
		"GetChannels":     func() error { _, err := client.GetChannels(ctx); return err },
		"GetUser":         func() error { _, err := client.GetUser(ctx, id); return err },
		"GetMessage":      func() error { _, err := client.GetMessage(ctx, id); return err },
		"GetFileMeta":     func() error { _, err := client.GetFileMeta(ctx, id); return err },
		"OpenThumbnail":   func() error { _, err := client.OpenFileThumbnail(ctx, id); return err }, //nolint:bodyclose // 失敗時は応答を返さない
	} {
		t.Run(name, func(t *testing.T) {
			assert.ErrorContains(t, call(), "500")
		})
	}
}

func okUsersResponse(req *http.Request, etag string) *http.Response {
	h := http.Header{"Content-Type": {"application/json"}}
	if etag != "" {
		h.Set("ETag", etag)
	}
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: h, Body: io.NopCloser(strings.NewReader(`[]`)), Request: req}
}

func TestETagCacheTransport_NetworkErrorIsNotCached(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	tr := newETagCacheTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if calls.Add(1) == 1 {
			return nil, errors.New("connection refused")
		}
		return okUsersResponse(req, `"v1"`), nil
	}), time.Minute)

	_, err := tr.RoundTrip(httptest.NewRequest(http.MethodGet, "https://traq.example/api/v3/users", nil))
	require.ErrorContains(t, err, "connection refused")

	resp, err := tr.RoundTrip(httptest.NewRequest(http.MethodGet, "https://traq.example/api/v3/users", nil))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Empty(t, resp.Header.Get("X-AnkeTo-Cache"), "fresh fetch, not a cache hit")
	assert.Equal(t, int32(2), calls.Load())
}

func TestETagCacheTransport_Unsolicited304IsPassedThrough(t *testing.T) {
	t.Parallel()
	tr := newETagCacheTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		assert.Empty(t, req.Header.Get("If-None-Match"), "nothing cached yet, so no conditional request")
		return &http.Response{StatusCode: http.StatusNotModified, Status: "304 Not Modified", Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
	}), time.Minute)

	resp, err := tr.RoundTrip(httptest.NewRequest(http.MethodGet, "https://traq.example/api/v3/users", nil))
	require.NoError(t, err)
	defer resp.Body.Close()
	// キャッシュが無いのに本文を捏造して 200 にしない
	assert.Equal(t, http.StatusNotModified, resp.StatusCode)
	assert.Empty(t, resp.Header.Get("X-AnkeTo-Cache"))
}

func TestETagCacheTransport_CancelledCallerDoesNotFailOtherWaiters(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	var calls atomic.Int32
	tr := newETagCacheTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		<-release
		return okUsersResponse(req, ""), nil
	}), time.Minute)

	type result struct {
		resp *http.Response
		err  error
	}
	patient := make(chan result, 1)
	go func() {
		resp, err := tr.RoundTrip(httptest.NewRequest(http.MethodGet, "https://traq.example/api/v3/users", nil))
		patient <- result{resp, err}
	}()
	require.Eventually(t, func() bool { return calls.Load() == 1 }, time.Second, time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	impatient := make(chan error, 1)
	go func() {
		_, err := tr.RoundTrip(httptest.NewRequest(http.MethodGet, "https://traq.example/api/v3/users", nil).WithContext(ctx))
		impatient <- err
	}()
	cancel()
	select {
	case err := <-impatient:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled caller kept waiting for the shared upstream request")
	}

	close(release)
	res := <-patient
	require.NoError(t, res.err)
	defer res.resp.Body.Close()
	assert.Equal(t, http.StatusOK, res.resp.StatusCode)
	assert.Equal(t, int32(1), calls.Load())
}

func TestCacheExpiryRecorderKeepsEarliestExpiry(t *testing.T) {
	t.Parallel()
	base := context.Background()
	assert.Equal(t, base, WithCacheExpiryRecorder(base, nil), "nil destination leaves context untouched")

	var got time.Time
	ctx := WithCacheExpiryRecorder(base, &got)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	recordCacheExpiry(ctx, t0.Add(time.Minute))
	recordCacheExpiry(ctx, t0)
	recordCacheExpiry(ctx, t0.Add(time.Hour))
	recordCacheExpiry(ctx, time.Time{})
	assert.Equal(t, t0, got)
}

func TestETagCacheTransport_DefaultTransport(t *testing.T) {
	t.Parallel()
	tr := newETagCacheTransport(nil, time.Minute)
	assert.Same(t, http.DefaultTransport, tr.(*etagCacheTransport).base)
}

func TestETagCacheTransport_CacheEligibility(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		method, path string
		cacheable    bool
	}{
		{"GET", "/users/", true},
		{"GET", "/groups", true},
		{"GET", "/stamps", true},
		{"GET", "/channels", true},
		{"GET", "/users/alice", false},
		{"GET", "/groups/1/members", false},
		{"POST", "/users", false},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var calls atomic.Int32
			tr := newETagCacheTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				calls.Add(1)
				// ヘッダーがない応答も TTL 内は再利用できる。
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
			}), time.Minute)

			for i := range 2 {
				req := httptest.NewRequest(tc.method, "https://traq.example/api/v3"+tc.path, nil)
				resp, err := tr.RoundTrip(req)
				require.NoError(t, err)
				resp.Body.Close()
				if tc.cacheable {
					require.NotNil(t, resp.Header)
					assert.Empty(t, resp.Header.Get("X-Caller"), "each caller gets independent headers")
					resp.Header.Set("X-Caller", "local")
				}
				if tc.cacheable && i == 1 {
					assert.Equal(t, "hit", resp.Header.Get("X-AnkeTo-Cache"))
					assert.Equal(t, int32(1), calls.Load())
				} else {
					assert.Empty(t, resp.Header.Get("X-AnkeTo-Cache"))
					assert.Equal(t, int32(i+1), calls.Load())
				}
			}
		})
	}
}

func TestETagCacheTransport_ExpiredEntryOnNetworkFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const groups = `[{"name":"admins"}]`
		offline := errors.New("upstream unavailable")
		var calls atomic.Int32
		tr := newETagCacheTransport(roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			switch calls.Add(1) {
			case 1:
				resp := okUsersResponse(req, `"v1"`)
				resp.Body = io.NopCloser(strings.NewReader(groups))
				return resp, nil
			case 2:
				assert.Equal(t, `"v1"`, req.Header.Get("If-None-Match"))
				return nil, offline
			default:
				assert.Equal(t, `"v1"`, req.Header.Get("If-None-Match"))
				return &http.Response{StatusCode: http.StatusNotModified, Body: http.NoBody}, nil
			}
		}), time.Minute)

		get := func() (*http.Response, error) {
			return tr.RoundTrip(httptest.NewRequest(http.MethodGet, "https://traq.example/api/v3/groups", nil))
		}
		first, err := get()
		require.NoError(t, err)
		first.Body.Close()
		time.Sleep(time.Minute)

		// 通信失敗時には期限切れのグループ情報を返さず、次のリクエストで再検証する。
		resp, err := get()
		require.ErrorIs(t, err, offline)
		require.Nil(t, resp)

		revalidated, err := get()
		require.NoError(t, err)
		defer revalidated.Body.Close()
		assert.Equal(t, int32(3), calls.Load())
		assert.Equal(t, http.StatusOK, revalidated.StatusCode)
		body, err := io.ReadAll(revalidated.Body)
		require.NoError(t, err)
		assert.Equal(t, groups, string(body))
	})
}

func TestOpenFileThumbnail(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		_, _ = w.Write([]byte("image"))
	}))
	t.Setenv("TRAQ_BOT_TOKEN", "bot-token")
	client := NewTraqAPIClientWithCacheTTL(srv.URL, time.Minute)

	res, err := client.OpenFileThumbnail(context.Background(), "file-id")
	require.NoError(t, err)
	defer res.Body.Close()
	assert.Equal(t, "/files/file-id/thumbnail?type=image", got.URL.String())
	assert.Equal(t, "Bearer bot-token", got.Header.Get("Authorization"))

	srv.Close()
	_, err = client.OpenFileThumbnail(context.Background(), "file-id") //nolint:bodyclose // 失敗時は応答を返さない
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound, "通信の失敗を、存在しないことと取り違えない")
}
