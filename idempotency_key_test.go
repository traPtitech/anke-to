package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/openapi"
)

// TestIdempotencyKeyHeader は Idempotency-Key ヘッダーが本番と同じルーティング・
// OpenAPI バリデーションを通ってアンケート作成と回答作成に届くことを確認する。
// 冪等性そのものの振る舞いは controller/idempotency_test.go で確認する。
func TestIdempotencyKeyHeader(t *testing.T) {
	e, webhook := newTestServer(t)
	user := "idem" + uuid.NewString()[:8]
	post := func(path string, key string, body any) *httptest.ResponseRecorder {
		t.Helper()
		b, err := json.Marshal(body)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "http://localhost:1323"+path, bytes.NewReader(b))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		req.Header.Set("X-Forwarded-User", user)
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}

	question := openapi.NewQuestion{Title: "Q1"}
	require.NoError(t, question.FromQuestionSettingsText(openapi.QuestionSettingsText{QuestionType: openapi.QuestionSettingsTextQuestionTypeText}))
	newQuestionnaire := openapi.PostQuestionnaireJSONRequestBody{
		Title:                    "idempotency " + user,
		ResponseViewableBy:       openapi.Admins,
		IsPublished:              true,
		IsDuplicateAnswerAllowed: true,
		Target:                   openapi.UsersAndGroups{Users: []string{user}, Groups: []uuid.UUID{}},
		Admin:                    openapi.UsersAndGroups{Users: []string{user}, Groups: []uuid.UUID{}},
		Questions:                []openapi.NewQuestion{question},
	}
	createQuestionnaire := func(key string) openapi.QuestionnaireDetail {
		t.Helper()
		rec := post("/api/questionnaires", key, newQuestionnaire)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var detail openapi.QuestionnaireDetail
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
		t.Cleanup(func() {
			req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("http://localhost:1323/api/questionnaires/%d", detail.QuestionnaireId), nil)
			req.Header.Set("X-Forwarded-User", user)
			e.ServeHTTP(httptest.NewRecorder(), req)
		})
		return detail
	}

	questionnaireKey := uuid.NewString()
	created := createQuestionnaire(questionnaireKey)
	replayed := createQuestionnaire(questionnaireKey)
	assert.Equal(t, created.QuestionnaireId, replayed.QuestionnaireId, "the same key must return the questionnaire created first")
	assert.Len(t, webhook.Messages(), 1, "the creation is announced once")
	assert.NotEqual(t, created.QuestionnaireId, createQuestionnaire("").QuestionnaireId, "without the header every request creates")

	answer := openapi.NewResponseBody{QuestionId: *created.Questions[0].QuestionId}
	require.NoError(t, answer.FromResponseBodyText(openapi.ResponseBodyText{Answer: "a", QuestionType: "Text"}))
	newResponse := openapi.NewResponse{Body: []openapi.NewResponseBody{answer}}
	responsesPath := fmt.Sprintf("/api/questionnaires/%d/responses", created.QuestionnaireId)
	responseKey := uuid.NewString()
	var responseIDs []int
	for range 2 {
		rec := post(responsesPath, responseKey, newResponse)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var response openapi.Response
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		responseIDs = append(responseIDs, response.ResponseId)
	}
	assert.Equal(t, responseIDs[0], responseIDs[1], "the same key must return the response stored first")

	for _, key := range []string{strings.Repeat("a", 65), "has space", "a/b"} {
		t.Run("malformed key "+key+" is rejected with 400", func(t *testing.T) {
			assert.Equal(t, http.StatusBadRequest, post("/api/questionnaires", key, newQuestionnaire).Code)
			assert.Equal(t, http.StatusBadRequest, post(responsesPath, key, newResponse).Code)
		})
	}
}
