package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	traqAPI "github.com/traPtitech/anke-to/traq"
)

// quoteUpstream は、公開チャンネル general/dev と、Bot だけが見られるチャンネルを持つ traQ。
type quoteUpstream struct {
	id, author, public, hidden uuid.UUID
	channelID                  any
	authorID, iconID           string
	contentType                string
	thumbnails                 []any
	fail                       map[string]int
	channels                   any
	hits                       atomic.Int32
}

func newQuoteUpstream() *quoteUpstream {
	u := &quoteUpstream{
		id: uuid.New(), author: uuid.New(), public: uuid.New(), hidden: uuid.New(),
		iconID: uuid.NewString(), contentType: "image/png", fail: map[string]int{},
		thumbnails: []any{
			map[string]any{"type": "waveform", "mime": "image/svg+xml", "width": 1, "height": 1},
			map[string]any{"type": "image", "mime": "image/png", "width": 360, "height": 180},
		},
	}
	u.channelID, u.authorID = u.public.String(), u.author.String()
	return u
}

func (u *quoteUpstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const at = "2026-01-01T00:00:00Z"
	if status, ok := u.fail[r.URL.Path]; ok {
		http.Error(w, "{}", status)
		return
	}
	root := uuid.NewString()
	channel := func(id, name string, parent any) map[string]any {
		return map[string]any{"id": id, "parentId": parent, "name": name, "archived": false, "force": false, "topic": "", "children": []string{}}
	}
	var body any
	switch r.URL.Path {
	case "/messages/" + u.id.String():
		u.hits.Add(1)
		body = map[string]any{"id": u.id, "userId": u.author, "channelId": u.channelID, "content": "secret or not", "createdAt": at, "updatedAt": at, "pinned": false, "stamps": []any{}, "threadId": nil}
	case "/files/" + u.id.String() + "/meta":
		body = map[string]any{"id": u.id, "name": "map.png", "mime": "image/png", "size": 1, "md5": "", "isAnimatedImage": false, "createdAt": at, "thumbnails": u.thumbnails, "thumbnail": nil, "channelId": u.channelID, "uploaderId": nil}
	case "/files/" + u.id.String() + "/thumbnail":
		w.Header().Set("Content-Type", u.contentType)
		_, _ = w.Write([]byte("image bytes"))
		return
	case "/channels":
		if u.channels != nil {
			body = u.channels
			break
		}
		body = map[string]any{"public": []any{channel(root, "general", nil), channel(u.public.String(), "dev", root)}, "dm": []any{}}
	case "/users/" + u.author.String():
		body = map[string]any{"id": u.authorID, "name": "alice", "displayName": "Alice", "iconFileId": u.iconID, "bot": true, "state": 1, "updatedAt": at, "twitterId": "", "lastOnline": nil, "tags": []any{}, "groups": []any{}, "bio": "", "homeChannel": nil}
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

type quoteCall func(Handler, *echo.Context, uuid.UUID) error

var quoteCalls = map[string]quoteCall{
	"message":   func(h Handler, c *echo.Context, id uuid.UUID) error { return h.GetTraqMessage(c, id) },
	"file":      func(h Handler, c *echo.Context, id uuid.UUID) error { return h.GetTraqFile(c, id) },
	"thumbnail": func(h Handler, c *echo.Context, id uuid.UUID) error { return h.GetTraqFileThumbnail(c, id) },
}

func quoteHandler(t testing.TB, u *quoteUpstream) Handler {
	t.Helper()
	srv := httptest.NewServer(u)
	t.Cleanup(srv.Close)
	return newTraqHandler(srv.URL, time.Minute)
}

func callQuote(h Handler, call quoteCall, id uuid.UUID) (*httptest.ResponseRecorder, error) {
	rec := httptest.NewRecorder()
	return rec, call(h, echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec), id)
}

func TestTraqMessageAndFileInPublicChannel(t *testing.T) {
	t.Parallel()
	u := newQuoteUpstream()
	h := quoteHandler(t, u)

	for range 2 {
		rec, err := callQuote(h, quoteCalls["message"], u.id)
		require.NoError(t, err)
		assert.JSONEq(t, `{"id":"`+u.id.String()+`","content":"secret or not","channel_path":"/general/dev","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","author":{"id":"`+u.author.String()+`","name":"alice","display_name":"Alice","icon_file_id":"`+u.iconID+`","is_bot":true}}`, rec.Body.String())
	}
	assert.Equal(t, int32(1), u.hits.Load(), "messages are cached")

	rec, err := callQuote(h, quoteCalls["file"], u.id)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+u.id.String()+`","name":"map.png","mime":"image/png","thumbnail":{"width":360,"height":180}}`, rec.Body.String())

	rec, err = callQuote(h, quoteCalls["thumbnail"], u.id)
	require.NoError(t, err)
	assert.Equal(t, "image bytes", rec.Body.String())
	assert.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.True(t, strings.HasPrefix(rec.Header().Get("Cache-Control"), "private"))
}

func TestTraqFileWithoutThumbnailSize(t *testing.T) {
	t.Parallel()
	u := newQuoteUpstream()
	u.thumbnails = []any{map[string]any{"type": "image", "mime": "image/png"}}
	rec, err := callQuote(quoteHandler(t, u), quoteCalls["file"], u.id)
	require.NoError(t, err)
	assert.NotContains(t, rec.Body.String(), "thumbnail")
}

// Bot には取得できても、公開チャンネルのものでなければ存在を明かさない
func TestTraqMessageAndFileOutsidePublicChannelsAreHidden(t *testing.T) {
	t.Parallel()
	for name, call := range quoteCalls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := newQuoteUpstream()
			u.channelID = u.hidden.String()
			rec, err := callQuote(quoteHandler(t, u), call, u.id)
			assert.Equal(t, http.StatusNotFound, httpStatusOf(t, err))
			assert.Empty(t, rec.Body.String())
		})
	}
	t.Run("file without channel", func(t *testing.T) {
		t.Parallel()
		u := newQuoteUpstream()
		u.channelID = nil
		_, err := callQuote(quoteHandler(t, u), quoteCalls["file"], u.id)
		assert.Equal(t, http.StatusNotFound, httpStatusOf(t, err))
	})
}

func TestTraqQuoteFailures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, call string
		change     func(*quoteUpstream)
		want       int
	}{
		{"missing message", "message", func(u *quoteUpstream) { u.fail["/messages/"+u.id.String()] = 404 }, 404},
		{"forbidden message", "message", func(u *quoteUpstream) { u.fail["/messages/"+u.id.String()] = 403 }, 404},
		{"message outage", "message", func(u *quoteUpstream) { u.fail["/messages/"+u.id.String()] = 503 }, 500},
		{"channel outage", "message", func(u *quoteUpstream) { u.fail["/channels"] = 503 }, 500},
		{"no channel list", "message", func(u *quoteUpstream) { u.channels = json.RawMessage("null") }, 404},
		{"malformed channel", "message", func(u *quoteUpstream) {
			u.channels = map[string]any{"public": []any{map[string]any{"id": "x", "parentId": nil, "name": "c", "archived": false, "force": false, "topic": "", "children": []string{}}}, "dm": []any{}}
		}, 500},
		{"author outage", "message", func(u *quoteUpstream) { u.fail["/users/"+u.author.String()] = 503 }, 500},
		{"malformed author", "message", func(u *quoteUpstream) { u.authorID = "x" }, 500},
		{"malformed icon", "message", func(u *quoteUpstream) { u.iconID = "x" }, 500},
		{"missing file", "file", func(u *quoteUpstream) { u.fail["/files/"+u.id.String()+"/meta"] = 404 }, 404},
		{"missing thumbnail", "thumbnail", func(u *quoteUpstream) { u.fail["/files/"+u.id.String()+"/thumbnail"] = 404 }, 404},
		{"thumbnail outage", "thumbnail", func(u *quoteUpstream) { u.fail["/files/"+u.id.String()+"/thumbnail"] = 503 }, 500},
		{"scriptable thumbnail", "thumbnail", func(u *quoteUpstream) { u.contentType = "image/svg+xml" }, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			u := newQuoteUpstream()
			tc.change(u)
			_, err := callQuote(quoteHandler(t, u), quoteCalls[tc.call], u.id)
			assert.Equal(t, tc.want, httpStatusOf(t, err))
		})
	}
}

func TestTraqResponseCacheDropsExpiredEntries(t *testing.T) {
	t.Parallel()
	cache := newTraqResponseCache()
	cache.entries["old"] = cachedTraqJSON{expiresAt: time.Now().Add(-time.Second)}
	cache.set("new", []byte("{}"), time.Now().Add(time.Minute))
	assert.NotContains(t, cache.entries, "old")
	assert.Contains(t, cache.entries, "new")
}

func TestPublicChannelsAreReusedUntilTheyExpire(t *testing.T) {
	t.Parallel()
	u := newQuoteUpstream()
	u.fail["/channels"] = http.StatusServiceUnavailable
	h := quoteHandler(t, u)
	h.publicChannels.pathByID = map[string]string{"known": "/general"}
	h.publicChannels.expiresAt = time.Now().Add(time.Minute)

	path, err := h.publicChannelPath(context.Background(), "known")
	require.NoError(t, err, "期限内は一覧を取り直さない")
	assert.Equal(t, "/general", path)

	// 期限切れの一覧で公開と判断し続けない
	h.publicChannels.expiresAt = time.Now()
	_, err = h.publicChannelPath(context.Background(), "known")
	require.Error(t, err)
	assert.NotErrorIs(t, err, traqAPI.ErrNotFound)
}
