package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/handler"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	"go.uber.org/mock/gomock"
	"gopkg.in/guregu/null.v4"
)

// newCompressionTestServer は本番と同じ共通ミドルウェアの下に回答一覧のストリーミングハンドラを載せる。
// count 件の回答を返し、failAfter 件目を返した後にストレージのエラーを起こす (0 なら起こさない)
func newCompressionTestServer(t *testing.T, count, failAfter int) *httptest.Server {
	t.Helper()
	ctrl := gomock.NewController(t)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	mockRespondent.EXPECT().
		StreamRespondentDetails(gomock.Any(), 1, "", false, "alice", gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ int, _ string, _ bool, _ string, _ *bool, yield func(model.RespondentDetail, bool) error) error {
			for i := range count {
				if failAfter > 0 && i == failAfter {
					return errors.New("storage failure")
				}
				if err := yield(model.RespondentDetail{
					ResponseID:      i + 1,
					TraqID:          "alice",
					QuestionnaireID: 1,
					SubmittedAt:     null.NewTime(now, true),
					ModifiedAt:      now,
					Responses: []model.ResponseBody{
						{QuestionID: 1, QuestionType: "Text", Body: null.NewString(strings.Repeat("回答", 100), true)},
					},
				}, false); err != nil {
					return err
				}
			}
			return nil
		}).AnyTimes()

	mw := controller.NewMiddleware(nil, mockRespondent, nil, mockQuestionnaire)
	h := &handler.Handler{
		Questionnaire: &controller.Questionnaire{IQuestionnaire: mockQuestionnaire, IRespondent: mockRespondent},
		Middleware:    mw,
	}
	e := echo.New()
	e.HideBanner = true
	configureBaseMiddlewares(e)
	e.Use(mw.SetUserIDMiddleware)
	openapi.RegisterHandlersWithBaseURL(e, h, "/api")

	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)
	return srv
}

// newResponsesRequest は回答一覧の GET リクエストを作る
func newResponsesRequest(t *testing.T, srv *httptest.Server, acceptEncoding string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/questionnaires/1/responses", nil)
	require.NoError(t, err)
	// OpenAPI バリデータは spec の servers と Host を照合する
	req.Host = "localhost:1323"
	req.Header.Set("X-Forwarded-User", "alice")
	if acceptEncoding != "" {
		req.Header.Set(echo.HeaderAcceptEncoding, acceptEncoding)
	}
	return req
}

// rawClient は自動展開を切り、圧縮されたままのレスポンスを受け取るクライアント
var rawClient = &http.Client{Transport: &http.Transport{DisableCompression: true}}

// rawGet は回答一覧を GET し、圧縮されたままのレスポンスを返す
func rawGet(t *testing.T, srv *httptest.Server, acceptEncoding string) *http.Response {
	t.Helper()
	res, err := rawClient.Do(newResponsesRequest(t, srv, acceptEncoding))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestResponseCompression(t *testing.T) {
	t.Parallel()

	t.Run("streamed responses are gzipped and decode to the full JSON array", func(t *testing.T) {
		t.Parallel()
		srv := newCompressionTestServer(t, 300, 0)
		res := rawGet(t, srv, "gzip, deflate, br")

		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "gzip", res.Header.Get(echo.HeaderContentEncoding))
		assert.Contains(t, res.Header.Values(echo.HeaderVary), echo.HeaderAcceptEncoding)
		assert.Equal(t, echo.MIMEApplicationJSON, res.Header.Get(echo.HeaderContentType))
		compressed, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		zr, err := gzip.NewReader(bytes.NewReader(compressed))
		require.NoError(t, err)
		plain, err := io.ReadAll(zr)
		require.NoError(t, err)
		var responses []openapi.Response
		require.NoError(t, json.Unmarshal(plain, &responses))
		assert.Len(t, responses, 300)
		assert.Less(t, len(compressed)*5, len(plain), "繰り返しの多い JSON は1/5未満に縮む")
	})

	t.Run("clients without gzip support get plain JSON", func(t *testing.T) {
		t.Parallel()
		srv := newCompressionTestServer(t, 300, 0)
		res := rawGet(t, srv, "")

		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.Empty(t, res.Header.Get(echo.HeaderContentEncoding))
		var responses []openapi.Response
		require.NoError(t, json.NewDecoder(res.Body).Decode(&responses))
		assert.Len(t, responses, 300)
	})

	t.Run("small responses are not compressed", func(t *testing.T) {
		t.Parallel()
		for _, count := range []int{0, 1} {
			srv := newCompressionTestServer(t, count, 0)
			res := rawGet(t, srv, "gzip")
			assert.Equal(t, http.StatusOK, res.StatusCode)
			assert.Empty(t, res.Header.Get(echo.HeaderContentEncoding))
			body, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			assert.Less(t, len(body), responseGzipMinLength)
			var responses []openapi.Response
			require.NoError(t, json.Unmarshal(body, &responses))
			assert.Len(t, responses, count)
		}
	})

	for _, tc := range []struct {
		name      string
		failAfter int
	}{
		// 圧縮を始める前 (MinLength 未満) と始めた後のどちらで失敗しても、完了した応答に見せない
		{"before the compression threshold", 1},
		{"after the compression threshold", 100},
	} {
		t.Run("a storage failure mid-stream aborts the gzipped response "+tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newCompressionTestServer(t, 300, tc.failAfter)
			res, err := rawClient.Do(newResponsesRequest(t, srv, "gzip"))
			if err != nil {
				// ヘッダがまだ送られていなければ、接続ごと切られる
				return
			}
			defer res.Body.Close()
			_, err = io.ReadAll(res.Body)
			assert.ErrorIs(t, err, io.ErrUnexpectedEOF, "the client must see a broken body, not a complete one")
		})
	}

	t.Run("oversized request bodies are still rejected with 413", func(t *testing.T) {
		t.Parallel()
		e := echo.New()
		configureBaseMiddlewares(e)
		e.POST("/api/questionnaires", func(c echo.Context) error {
			_, err := io.ReadAll(c.Request().Body)
			if err != nil {
				return err
			}
			return c.NoContent(http.StatusCreated)
		})
		payload := buildJSONPayloadWithExactSize(t, 2_000_001)
		req := httptest.NewRequest(http.MethodPost, "/api/questionnaires", bytes.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		req.Header.Set(echo.HeaderAcceptEncoding, "gzip")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
		assert.Empty(t, rec.Header().Get(echo.HeaderContentEncoding))
	})
}
