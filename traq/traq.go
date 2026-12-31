package traq

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	traq "github.com/traPtitech/go-traq"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/sync/singleflight"
)

const (
	tokenEnvKey              = "TRAQ_BOT_TOKEN"
	defaultCacheTTL          = 60 * time.Second
	maxTraqResponseBodyBytes = 16 << 20
)

type cacheExpiryRecorderKey struct{}

// 権限展開時に共有キャッシュへ頼るとグループ除外直後の古い権限が DB に残るため、明示的にバイパスできるようにする。
type bypassCacheKey struct{}

func WithBypassCache(ctx context.Context) context.Context {
	return context.WithValue(ctx, bypassCacheKey{}, true)
}

func shouldBypassCache(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(bypassCacheKey{}).(bool)
	return v
}

func WithCacheExpiryRecorder(ctx context.Context, dst *time.Time) context.Context {
	if dst == nil {
		return ctx
	}
	return context.WithValue(ctx, cacheExpiryRecorderKey{}, dst)
}

func recordCacheExpiry(ctx context.Context, expiresAt time.Time) {
	if expiresAt.IsZero() {
		return
	}
	dst, ok := ctx.Value(cacheExpiryRecorderKey{}).(*time.Time)
	if !ok || dst == nil {
		return
	}
	if dst.IsZero() || expiresAt.Before(*dst) {
		*dst = expiresAt
	}
}

func ParseCacheTTL() time.Duration {
	raw := strings.TrimSpace(os.Getenv("TRAQ_CACHE_TTL"))
	if raw == "" {
		return defaultCacheTTL
	}
	ttl, err := time.ParseDuration(raw)
	if err == nil {
		if ttl < 0 {
			return defaultCacheTTL
		}
		return ttl
	}
	if secs, err := strconv.ParseInt(raw, 10, 64); err == nil && secs >= 0 && secs <= math.MaxInt64/int64(time.Second) {
		return time.Duration(secs) * time.Second
	}
	return defaultCacheTTL
}

// ErrNotFound は、traQ に存在しないか Bot から見えないことを表す。
var ErrNotFound = errors.New("not found in traQ")

func notFoundOr(res *http.Response, err error) error {
	if res != nil && (res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusForbidden) {
		return errors.Join(ErrNotFound, err)
	}
	return err
}

type APIClient struct {
	client   *traq.APIClient
	token    string
	cacheTTL time.Duration
}

func NewTraqAPIClient() *APIClient {
	return NewTraqAPIClientWithBaseURL(strings.TrimSpace(os.Getenv("TRAQ_API_BASE_URL")))
}

func NewTraqAPIClientWithBaseURL(baseURL string) *APIClient {
	return NewTraqAPIClientWithCacheTTL(baseURL, ParseCacheTTL())
}

func NewTraqAPIClientWithCacheTTL(baseURL string, cacheTTL time.Duration) *APIClient {
	cfg := traq.NewConfiguration()
	if baseURL != "" {
		cfg.Servers = traq.ServerConfigurations{{URL: baseURL}}
	}
	cfg.HTTPClient = &http.Client{
		Timeout: 30 * time.Second,
		// キャッシュに当たったリクエストは traQ へ送らないので、スパンも作らない
		Transport: newETagCacheTransport(otelhttp.NewTransport(http.DefaultTransport), cacheTTL),
	}

	return &APIClient{
		client:   traq.NewAPIClient(cfg),
		token:    os.Getenv(tokenEnvKey),
		cacheTTL: cacheTTL,
	}
}

func (t *APIClient) CacheTTL() time.Duration {
	if t == nil {
		return 0
	}
	return t.cacheTTL
}

func (t *APIClient) authContext(ctx context.Context) context.Context {
	if t.token == "" {
		return ctx
	}
	return context.WithValue(ctx, traq.ContextAccessToken, t.token)
}

func (t *APIClient) GetGroupMembers(ctx context.Context, groupID string) ([]traq.UserGroupMember, error) {
	v, _, err := t.client.GroupAPI.GetUserGroupMembers(t.authContext(ctx), groupID).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetUserTraqID(ctx context.Context, userUUID string) (string, error) {
	v, _, err := t.client.UserAPI.GetUser(t.authContext(ctx), userUUID).Execute()
	if err != nil {
		return "", err
	}
	return v.Name, nil
}

func (t *APIClient) GetGroupName(ctx context.Context, groupID string) (string, error) {
	v, _, err := t.client.GroupAPI.GetUserGroup(t.authContext(ctx), groupID).Execute()
	if err != nil {
		return "", err
	}
	return v.Name, nil
}

func (t *APIClient) GetUsers(ctx context.Context) ([]traq.User, error) {
	v, _, err := t.client.UserAPI.GetUsers(t.authContext(ctx)).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetUsersByName(ctx context.Context, name string) ([]traq.User, error) {
	v, _, err := t.client.UserAPI.GetUsers(t.authContext(ctx)).Name(name).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetGroups(ctx context.Context) ([]traq.UserGroup, error) {
	v, _, err := t.client.GroupAPI.GetUserGroups(t.authContext(ctx)).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetStamps(ctx context.Context) ([]traq.StampWithThumbnail, error) {
	v, _, err := t.client.StampAPI.GetStamps(t.authContext(ctx)).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetChannels(ctx context.Context) (*traq.ChannelList, error) {
	v, _, err := t.client.ChannelAPI.GetChannels(t.authContext(ctx)).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetUser(ctx context.Context, userUUID string) (*traq.UserDetail, error) {
	v, _, err := t.client.UserAPI.GetUser(t.authContext(ctx), userUUID).Execute()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (t *APIClient) GetMessage(ctx context.Context, messageID string) (*traq.Message, error) {
	v, res, err := t.client.MessageAPI.GetMessage(t.authContext(ctx), messageID).Execute()
	if err != nil {
		return nil, notFoundOr(res, err)
	}
	return v, nil
}

func (t *APIClient) GetFileMeta(ctx context.Context, fileID string) (*traq.FileInfo, error) {
	v, res, err := t.client.FileAPI.GetFileMeta(t.authContext(ctx), fileID).Execute()
	if err != nil {
		return nil, notFoundOr(res, err)
	}
	return v, nil
}

// OpenFileThumbnail はサムネイル画像の応答を返す。呼び出し元が Body を閉じる。
// 生成されたクライアントは画像を一時ファイルに書き出すため、使わずに直接受け取る。
func (t *APIClient) OpenFileThumbnail(ctx context.Context, fileID string) (*http.Response, error) {
	cfg := t.client.GetConfig()
	baseURL, err := cfg.ServerURLWithContext(ctx, "FileAPIService.GetThumbnailImage")
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/files/"+url.PathEscape(fileID)+"/thumbnail?type=image", nil)
	if err != nil {
		return nil, err
	}
	if t.token != "" {
		req.Header.Set("Authorization", "Bearer "+t.token)
	}
	res, err := cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, notFoundOr(res, fmt.Errorf("traq returned %s for a thumbnail", res.Status))
	}
	return res, nil
}

type cacheEntry struct {
	etag      string
	body      []byte
	header    http.Header
	expiresAt time.Time
}

type responseSnapshot struct {
	statusCode int
	status     string
	header     http.Header
	body       []byte
	expiresAt  time.Time
}

func (s responseSnapshot) toHTTPResponse(req *http.Request) *http.Response {
	header := s.header.Clone()
	if header == nil {
		header = make(http.Header)
	}
	return &http.Response{
		StatusCode:    s.statusCode,
		Status:        s.status,
		Header:        header,
		Body:          io.NopCloser(bytes.NewReader(s.body)),
		ContentLength: int64(len(s.body)),
		Request:       req,
	}
}

type etagCacheTransport struct {
	base  http.RoundTripper
	ttl   time.Duration
	sf    singleflight.Group
	mu    sync.RWMutex
	cache map[string]cacheEntry
}

func newETagCacheTransport(base http.RoundTripper, ttl time.Duration) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &etagCacheTransport{
		base:  base,
		ttl:   ttl,
		cache: map[string]cacheEntry{},
	}
}

func (t *etagCacheTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.ttl <= 0 || shouldBypassCache(req.Context()) || req.Method != http.MethodGet || req.URL.RawQuery != "" || !isETagTargetPath(req.URL.Path) {
		return t.base.RoundTrip(req)
	}

	cacheKey := req.URL.String()
	if cached, ok := t.getFreshCache(cacheKey, time.Now()); ok {
		recordCacheExpiry(req.Context(), cached.expiresAt)
		return snapshotFromCache(cached).toHTTPResponse(req), nil
	}

	ch := t.sf.DoChan(cacheKey, func() (any, error) {
		now := time.Now()
		if cached, ok := t.getFreshCache(cacheKey, now); ok {
			return snapshotFromCache(cached), nil
		}

		// singleflight で合流した他の待機リクエストまで巻き込んで失敗させないよう、呼び出し元の context キャンセルから独立させる
		fetchCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		existing, hasCache := t.getCache(cacheKey)
		nextReq := req.Clone(fetchCtx)
		if hasCache && existing.etag != "" {
			nextReq.Header.Set("If-None-Match", existing.etag)
		}

		resp, err := t.base.RoundTrip(nextReq)
		if err != nil {
			// 期限切れ後に古いグループ情報等を返すと権限管理が壊れるため、上流エラー時はキャッシュへフォールバックしない
			return nil, err
		}

		if resp.StatusCode == http.StatusNotModified {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxTraqResponseBodyBytes))
			resp.Body.Close()
			if updated, ok := t.refreshCache(cacheKey, resp.Header.Get("ETag"), time.Now()); ok {
				return snapshotFromCache(updated), nil
			}
			return responseSnapshot{
				statusCode: resp.StatusCode,
				status:     resp.Status,
				header:     resp.Header.Clone(),
			}, nil
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxTraqResponseBodyBytes+1))
		resp.Body.Close()
		if readErr == nil && len(body) > maxTraqResponseBodyBytes {
			readErr = fmt.Errorf("traq response body exceeded %d bytes", maxTraqResponseBodyBytes)
		}
		if readErr != nil {
			return nil, readErr
		}

		if resp.StatusCode != http.StatusOK {
			return responseSnapshot{
				statusCode: resp.StatusCode,
				status:     resp.Status,
				header:     resp.Header.Clone(),
				body:       body,
			}, nil
		}

		etag := resp.Header.Get("ETag")
		expiresAt := time.Now().Add(t.ttl)
		t.setCache(cacheKey, cacheEntry{
			etag:      etag,
			body:      append([]byte(nil), body...),
			header:    resp.Header.Clone(),
			expiresAt: expiresAt,
		})

		return responseSnapshot{
			statusCode: resp.StatusCode,
			status:     resp.Status,
			header:     resp.Header.Clone(),
			body:       body,
			expiresAt:  expiresAt,
		}, nil
	})

	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		snap := res.Val.(responseSnapshot)
		recordCacheExpiry(req.Context(), snap.expiresAt)
		return snap.toHTTPResponse(req), nil
	}
}

func (t *etagCacheTransport) getCache(key string) (cacheEntry, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	entry, ok := t.cache[key]
	return entry, ok
}

func (t *etagCacheTransport) getFreshCache(key string, now time.Time) (cacheEntry, bool) {
	if t.ttl <= 0 {
		return cacheEntry{}, false
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	entry, ok := t.cache[key]
	if !ok || !now.Before(entry.expiresAt) {
		return cacheEntry{}, false
	}
	return entry, true
}

func (t *etagCacheTransport) setCache(key string, entry cacheEntry) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cache[key] = entry
}

func (t *etagCacheTransport) refreshCache(key, newETag string, now time.Time) (cacheEntry, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.cache[key]
	if !ok {
		return cacheEntry{}, false
	}
	if newETag != "" {
		entry.etag = newETag
	}
	if t.ttl > 0 {
		entry.expiresAt = now.Add(t.ttl)
	}
	t.cache[key] = entry
	return entry, true
}

func snapshotFromCache(entry cacheEntry) responseSnapshot {
	header := entry.header.Clone()
	if header == nil {
		header = make(http.Header)
	}
	header.Set("X-AnkeTo-Cache", "hit")
	return responseSnapshot{
		statusCode: http.StatusOK,
		status:     "200 OK",
		header:     header,
		body:       entry.body,
		expiresAt:  entry.expiresAt,
	}
}

func isETagTargetPath(path string) bool {
	trimmed := strings.TrimRight(path, "/")
	switch {
	case strings.HasSuffix(trimmed, "/users"):
		return true
	case strings.HasSuffix(trimmed, "/groups"):
		return true
	case strings.HasSuffix(trimmed, "/stamps"):
		return true
	case strings.HasSuffix(trimmed, "/channels"):
		return true
	default:
		return false
	}
}
