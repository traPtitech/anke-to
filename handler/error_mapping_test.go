package handler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
	"go.uber.org/mock/gomock"
)

type handlerMocks struct {
	questionnaire *mock_model.MockIQuestionnaire
	respondent    *mock_model.MockIRespondent
	transaction   *mock_model.MockITransaction
}

// newHandlerServer は認可ミドルウェアを挟まず、生成ルーターにハンドラだけを載せる。
// withIdentity=false はユーザー特定ミドルウェアの登録漏れを再現する。
func newHandlerServer(t *testing.T, withIdentity bool) (*echo.Echo, handlerMocks) {
	t.Helper()
	ctrl := gomock.NewController(t)
	m := handlerMocks{
		questionnaire: mock_model.NewMockIQuestionnaire(ctrl),
		respondent:    mock_model.NewMockIRespondent(ctrl),
		transaction:   mock_model.NewMockITransaction(ctrl),
	}
	m.transaction.EXPECT().Do(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ *sql.TxOptions, f func(context.Context) error) error {
			return f(ctx)
		}).AnyTimes()

	mw := controller.NewMiddleware(nil, m.respondent, nil, m.questionnaire)
	query := controller.NewQuestionnaireQuery(m.questionnaire, m.respondent, nil)
	h := &Handler{
		QuestionnaireQuery:   query,
		QuestionnaireCommand: controller.NewQuestionnaireCommand(m.questionnaire, nil, nil, nil, m.transaction, nil, nil, nil, query, nil),
		RemindStatus:         controller.NewRemindStatus(m.questionnaire, nil, nil),
		Response:             controller.NewResponse(m.questionnaire, m.respondent, nil, nil, m.transaction, nil),
		Middleware:           mw,
	}
	e := echo.New()
	if withIdentity {
		e.Use(mw.SetUserIDMiddleware)
	}
	openapi.RegisterHandlersWithBaseURL(e, h, "/api")
	return e, m
}

func serve(e *echo.Echo, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("X-Forwarded-User", "alice")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestUserScopedEndpointsFailClosedWithoutIdentity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/questionnaires", ""},
		{http.MethodPost, "/api/questionnaires", `{}`},
		{http.MethodGet, "/api/questionnaires/1/myRemindStatus", ""},
		{http.MethodPatch, "/api/questionnaires/1/myRemindStatus", `{"is_remind_enabled":true}`},
		{http.MethodGet, "/api/questionnaires/1/responses", ""},
		{http.MethodPost, "/api/questionnaires/1/responses", `{"is_draft":false,"body":[]}`},
		{http.MethodGet, "/api/responses/myResponses", ""},
		{http.MethodGet, "/api/traq/users/me", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			t.Parallel()
			// モックに期待を設定しないので、DB 層へ到達した時点でテストが失敗する
			e, _ := newHandlerServer(t, false)
			rec := serve(e, tc.method, tc.path, tc.body)
			assert.Equal(t, http.StatusInternalServerError, rec.Code)
		})
	}
}

func TestMalformedJSONBodyIsRejectedBeforeTouchingStorage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/questionnaires"},
		{http.MethodPatch, "/api/questionnaires/1"},
		{http.MethodPatch, "/api/questionnaires/1/myRemindStatus"},
		{http.MethodPost, "/api/questionnaires/1/responses"},
		{http.MethodPatch, "/api/responses/1"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			t.Parallel()
			e, _ := newHandlerServer(t, true)
			rec := serve(e, tc.method, tc.path, `{"title":`)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}

func TestGetQuestionnairesMapsStorageErrorsToStatus(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"invalid search regex", model.ErrInvalidRegex, http.StatusBadRequest},
		{"page beyond last", fmt.Errorf("wrapped: %w", model.ErrTooLargePageNum), http.StatusBadRequest},
		{"unknown sort key", model.ErrInvalidSortParam, http.StatusBadRequest},
		{"query timeout", model.ErrDeadlineExceeded, http.StatusServiceUnavailable},
		{"explicit http error is kept", echo.NewHTTPError(http.StatusTeapot, ""), http.StatusTeapot},
		{"unexpected failure", errors.New("connection reset"), http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e, m := newHandlerServer(t, true)
			m.questionnaire.EXPECT().GetQuestionnaires(gomock.Any(), gomock.Cond(func(cond usecase.QuestionnaireSearch) bool { return cond.UserID == "alice" })).
				Return(model.QuestionnairePage{}, tc.err)
			rec := serve(e, http.MethodGet, "/api/questionnaires", "")
			assert.Equal(t, tc.status, rec.Code)
			if tc.status == http.StatusInternalServerError {
				assert.JSONEq(t, `{"message":"failed to get questionnaires"}`, rec.Body.String())
			}
		})
	}
}

func TestQuestionnaireEndpointsPropagateNotFoundAndFailures(t *testing.T) {
	t.Parallel()
	notFoundInfo := func(m handlerMocks) {
		m.questionnaire.EXPECT().GetQuestionnaireInfo(gomock.Any(), 1).
			Return(nil, model.ErrRecordNotFound)
	}
	notFoundIsPublished := func(m handlerMocks) {
		m.questionnaire.EXPECT().GetQuestionnaireIsPublished(gomock.Any(), 1).Return(false, model.ErrRecordNotFound)
	}
	for _, tc := range []struct {
		name         string
		method, path string
		body         string
		setup        func(handlerMocks)
		status       int
	}{
		{"get missing questionnaire", http.MethodGet, "/api/questionnaires/1", "", notFoundInfo, http.StatusNotFound},
		{"get questionnaire storage failure", http.MethodGet, "/api/questionnaires/1", "", func(m handlerMocks) {
			m.questionnaire.EXPECT().GetQuestionnaireInfo(gomock.Any(), 1).
				Return(nil, errors.New("db down"))
		}, http.StatusInternalServerError},
		{"edit missing questionnaire", http.MethodPatch, "/api/questionnaires/1", `{}`, notFoundInfo, http.StatusNotFound},
		{"close missing questionnaire", http.MethodPost, "/api/questionnaires/1/close", "", func(m handlerMocks) {
			m.questionnaire.EXPECT().UpdateQuestionnaireLimit(gomock.Any(), 1, gomock.Any()).Return(model.ErrNoRecordUpdated)
		}, http.StatusNotFound},
		{"delete storage failure", http.MethodDelete, "/api/questionnaires/1", "", func(m handlerMocks) {
			m.questionnaire.EXPECT().DeleteQuestionnaire(gomock.Any(), 1).Return(errors.New("db down"))
		}, http.StatusInternalServerError},
		{"remind status of missing questionnaire", http.MethodGet, "/api/questionnaires/1/myRemindStatus", "", notFoundIsPublished, http.StatusNotFound},
		{"edit remind status of missing questionnaire", http.MethodPatch, "/api/questionnaires/1/myRemindStatus", `{"is_remind_enabled":false}`, notFoundIsPublished, http.StatusNotFound},
		{"respond to missing questionnaire", http.MethodPost, "/api/questionnaires/1/responses", `{"is_draft":false,"body":[]}`, func(m handlerMocks) {
			m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "alice", 1).Return(nil, model.ErrRecordNotFound)
		}, http.StatusNotFound},
		{"my responses page beyond last", http.MethodGet, "/api/responses/myResponses?page=99", "", func(m handlerMocks) {
			m.respondent.EXPECT().GetMyResponseGroups(gomock.Any(), "alice", gomock.Any(), gomock.Any(), 99).Return(nil, 0, model.ErrTooLargePageNum)
		}, http.StatusBadRequest},
		{"get missing response", http.MethodGet, "/api/responses/1", "", func(m handlerMocks) {
			m.respondent.EXPECT().GetRespondentDetail(gomock.Any(), 1).Return(model.RespondentDetail{}, model.ErrRecordNotFound)
		}, http.StatusNotFound},
		{"delete missing response", http.MethodDelete, "/api/responses/1", "", func(m handlerMocks) {
			m.respondent.EXPECT().GetRespondent(gomock.Any(), 1).Return(nil, model.ErrRecordNotFound)
		}, http.StatusNotFound},
		{"edit missing response", http.MethodPatch, "/api/responses/1", `{"is_draft":false,"body":[]}`, func(m handlerMocks) {
			m.questionnaire.EXPECT().GetQuestionnaireLimitByResponseID(gomock.Any(), 1).Return(null.Time{}, model.ErrRecordNotFound)
		}, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e, m := newHandlerServer(t, true)
			tc.setup(m)
			rec := serve(e, tc.method, tc.path, tc.body)
			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
		})
	}
}
