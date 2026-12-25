package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/handler"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	"go.uber.org/mock/gomock"
)

func TestPublicResponseSortKeys(t *testing.T) {
	t.Parallel()
	e := echo.New()
	configureBaseMiddlewares(e, "test")
	e.GET("/api/questionnaires/:questionnaireID/responses", func(c *echo.Context) error {
		return c.NoContent(http.StatusOK)
	})
	const path = "/api/questionnaires/1/responses?sort="
	assert.Equal(t, http.StatusOK, serve(e, path+"-submitted_at", nil))
	// 設問番号による並べ替えは内部処理に限る。
	assert.Equal(t, http.StatusBadRequest, serve(e, path+"1", nil))
	assert.Equal(t, http.StatusBadRequest, serve(e, path+"-1", nil))
}

func TestMiddlewareSwitcherMyRemindStatusRoutesRequireReadAuth(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	mockAdmin := mock_model.NewMockIAdministrator(ctrl)
	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)

	mw := controller.NewMiddleware(mockAdmin, mockRespondent, mockQuestion, mockQuestionnaire)
	e := echo.New()
	e.Use(mw.SetUserIDMiddleware)
	e.Use(newMiddlewareSwitcher(mw).ApplyMiddlewares)

	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		called := false
		if method == http.MethodGet {
			e.GET("/api/questionnaires/:questionnaireID/myRemindStatus", func(c *echo.Context) error {
				called = true
				return c.NoContent(http.StatusOK)
			})
		} else {
			e.PATCH("/api/questionnaires/:questionnaireID/myRemindStatus", func(c *echo.Context) error {
				called = true
				return c.NoContent(http.StatusNoContent)
			})
		}

		mockAdmin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "alice", 10).Return(false, nil)
		mockQuestionnaire.EXPECT().GetQuestionnaireIsPublished(gomock.Any(), 10).Return(false, nil)
		req := httptest.NewRequest(method, "/api/questionnaires/10/myRemindStatus", nil)
		req.Header.Set("X-Forwarded-User", "alice")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.False(t, called)

		mockAdmin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "alice", 11).Return(false, nil)
		mockQuestionnaire.EXPECT().GetQuestionnaireIsPublished(gomock.Any(), 11).Return(true, nil)
		req = httptest.NewRequest(method, "/api/questionnaires/11/myRemindStatus", nil)
		req.Header.Set("X-Forwarded-User", "alice")
		rec = httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if method == http.MethodGet {
			assert.Equal(t, http.StatusOK, rec.Code)
		} else {
			assert.Equal(t, http.StatusNoContent, rec.Code)
		}
		assert.True(t, called)
	}
}

func TestQuestionnaireListRequiresForwardedIdentity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		header []string
	}{
		{"missing", nil}, {"empty", []string{""}}, {"whitespace", []string{" \t "}}, {"logged out", []string{"-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			mw := &controller.Middleware{}
			e.Use(mw.SetUserIDMiddleware)
			e.Use(newMiddlewareSwitcher(mw).ApplyMiddlewares)
			repo := mock_model.NewMockIQuestionnaire(gomock.NewController(t))
			openapi.RegisterHandlersWithBaseURL(e, &handler.Handler{Middleware: mw, QuestionnaireQuery: controller.NewQuestionnaireQuery(repo, nil, nil)}, "/api")
			req := httptest.NewRequest(http.MethodGet, "/api/questionnaires", nil)
			for _, value := range tc.header {
				req.Header.Add("X-Forwarded-User", value)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

func TestEveryAPIRouteDeclaresAuthorization(t *testing.T) {
	t.Parallel()
	e := echo.New()
	openapi.RegisterHandlersWithBaseURL(e, &handler.Handler{}, "/api")
	var registered []string
	for _, r := range e.Router().Routes() {
		if strings.HasPrefix(r.Path, "/api/") {
			registered = append(registered, r.Method+" "+r.Path)
		}
	}
	require.NotEmpty(t, registered)

	var declared []string
	for _, c := range newMiddlewareSwitcher(&controller.Middleware{}).routeConfigs {
		if !c.isGroup {
			declared = append(declared, c.method+" "+c.path)
		}
	}
	slices.Sort(registered)
	slices.Sort(declared)
	assert.Equal(t, registered, declared)
}
