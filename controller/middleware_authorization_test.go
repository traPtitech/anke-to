package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"go.uber.org/mock/gomock"
)

type middlewareMocks struct {
	admin         *mock_model.MockIAdministrator
	respondent    *mock_model.MockIRespondent
	questionnaire *mock_model.MockIQuestionnaire
}

type authCase struct {
	description string
	// userID is sent as X-Forwarded-User; nil means the user middleware did
	// not run at all (misconfigured route), which must fail closed.
	userID *string
	id     string
	setup  func(m middlewareMocks)
	status int
	// questionnaireID is the value the next handler must see in the context.
	questionnaireID int
}

func ptr[T any](v T) *T { return &v }

// serveThrough routes a single request through mw the same way the API router
// does and reports the status and whether the protected handler ran.
func serveThrough(t *testing.T, mw func(*Middleware) echo.MiddlewareFunc, param string, tc authCase) {
	t.Helper()
	ctrl := gomock.NewController(t)
	mocks := middlewareMocks{
		admin:         mock_model.NewMockIAdministrator(ctrl),
		respondent:    mock_model.NewMockIRespondent(ctrl),
		questionnaire: mock_model.NewMockIQuestionnaire(ctrl),
	}
	if tc.setup != nil {
		tc.setup(mocks)
	}
	m := NewMiddleware(mocks.admin, mocks.respondent, mock_model.NewMockIQuestion(ctrl), mocks.questionnaire)

	called := false
	var seenQuestionnaireID any
	handler := func(c echo.Context) error {
		called = true
		seenQuestionnaireID = c.Get(questionnaireIDKey)
		return c.NoContent(http.StatusOK)
	}
	middlewares := []echo.MiddlewareFunc{mw(m)}
	if tc.userID != nil {
		middlewares = append([]echo.MiddlewareFunc{m.SetUserIDMiddleware}, middlewares...)
	}
	e := echo.New()
	e.GET("/x/:"+param, handler, middlewares...)

	req := httptest.NewRequest(http.MethodGet, "/x/"+tc.id, nil)
	if tc.userID != nil {
		req.Header.Set("X-Forwarded-User", *tc.userID)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, tc.status, rec.Code, rec.Body.String())
	assert.Equal(t, tc.status == http.StatusOK, called, "protected handler must run only when authorized")
	if tc.questionnaireID != 0 {
		assert.Equal(t, tc.questionnaireID, seenQuestionnaireID)
	}
}

func TestQuestionnaireReadAuthenticateDecisions(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.QuestionnaireReadAuthenticate }
	testCases := []authCase{
		{description: "missing user context fails closed with 500", userID: nil, id: "1", status: http.StatusInternalServerError},
		{description: "non-numeric questionnaire id is 400", userID: ptr("user1"), id: "abc", status: http.StatusBadRequest},
		{description: "hard-coded super admin passes without DB lookups", userID: ptr("cp20"), id: "7", status: http.StatusOK, questionnaireID: 7},
		{
			description: "admin check failure is 500", userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 1).Return(false, errInjected)
			},
		},
		{
			description: "questionnaire admin may read an unpublished questionnaire", userID: ptr("user1"), id: "2", status: http.StatusOK, questionnaireID: 2,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 2).Return(true, nil)
			},
		},
		{
			description: "missing questionnaire is 404", userID: ptr("user1"), id: "3", status: http.StatusNotFound,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 3).Return(false, nil)
				m.questionnaire.EXPECT().GetQuestionnaireInfo(gomock.Any(), 3).Return(nil, nil, nil, nil, nil, nil, nil, nil, model.ErrRecordNotFound)
			},
		},
		{
			description: "questionnaire lookup failure is 500", userID: ptr("user1"), id: "4", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 4).Return(false, nil)
				m.questionnaire.EXPECT().GetQuestionnaireInfo(gomock.Any(), 4).Return(nil, nil, nil, nil, nil, nil, nil, nil, errInjected)
			},
		},
		{
			description: "non-admin cannot read an unpublished questionnaire", userID: ptr("user1"), id: "5", status: http.StatusForbidden,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 5).Return(false, nil)
				m.questionnaire.EXPECT().GetQuestionnaireInfo(gomock.Any(), 5).Return(&model.Questionnaires{ID: 5, IsPublished: false}, nil, nil, nil, nil, nil, nil, nil, nil)
			},
		},
		{
			description: "anyone may read a published questionnaire", userID: ptr("user1"), id: "6", status: http.StatusOK, questionnaireID: 6,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 6).Return(false, nil)
				m.questionnaire.EXPECT().GetQuestionnaireInfo(gomock.Any(), 6).Return(&model.Questionnaires{ID: 6, IsPublished: true}, nil, nil, nil, nil, nil, nil, nil, nil)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			serveThrough(t, mw, "questionnaireID", tc)
		})
	}
}

func TestQuestionnaireAdministratorAuthenticateDecisions(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.QuestionnaireAdministratorAuthenticate }
	testCases := []authCase{
		{description: "missing user context fails closed with 500", userID: nil, id: "1", status: http.StatusInternalServerError},
		{description: "non-numeric questionnaire id is 400", userID: ptr("user1"), id: "1x", status: http.StatusBadRequest},
		{description: "hard-coded super admin passes without DB lookups", userID: ptr("ryoha"), id: "7", status: http.StatusOK, questionnaireID: 7},
		{
			description: "admin check failure is 500", userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 1).Return(false, errInjected)
			},
		},
		{
			description: "non-admin is 403", userID: ptr("user1"), id: "2", status: http.StatusForbidden,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 2).Return(false, nil)
			},
		},
		{
			description: "questionnaire admin passes", userID: ptr("user1"), id: "3", status: http.StatusOK, questionnaireID: 3,
			setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 3).Return(true, nil)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			serveThrough(t, mw, "questionnaireID", tc)
		})
	}
}

func TestResponseMiddlewaresFailClosed(t *testing.T) {
	t.Parallel()
	ownResponse := &model.Respondents{QuestionnaireID: 1, UserTraqid: "user1"}
	middlewares := map[string]func(*Middleware) echo.MiddlewareFunc{
		"ResponseReadAuthenticate": func(m *Middleware) echo.MiddlewareFunc { return m.ResponseReadAuthenticate },
		"RespondentAuthenticate":   func(m *Middleware) echo.MiddlewareFunc { return m.RespondentAuthenticate },
	}
	testCases := []authCase{
		{description: "missing user context is 500", userID: nil, id: "1", status: http.StatusInternalServerError},
		{description: "non-numeric response id is 400", userID: ptr("user1"), id: "abc", status: http.StatusBadRequest},
		{
			description: "respondent lookup failure is 500", userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 1).Return(nil, errInjected)
			},
		},
		{
			description: "nil respondent without error is 500", userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 1).Return(nil, nil)
			},
		},
		{
			description: "parent questionnaire lookup failure is 500", userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 1).Return(ownResponse, nil)
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 1).Return(nil, errInjected)
			},
		},
	}
	for name, mw := range middlewares {
		for _, tc := range testCases {
			t.Run(name+": "+tc.description, func(t *testing.T) {
				t.Parallel()
				serveThrough(t, mw, "responseID", tc)
			})
		}
	}

	t.Run("ResponseReadAuthenticate: owner of a response in a questionnaire with an unknown sharing setting is 500", func(t *testing.T) {
		t.Parallel()
		serveThrough(t, middlewares["ResponseReadAuthenticate"], "responseID", authCase{
			userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 1).Return(ownResponse, nil)
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 1).
					Return(&model.ResponseReadPrivilegeInfo{ResSharedTo: "bogus", IsPublished: true}, nil)
			},
		})
	})
}

func TestResultAuthenticateFailsClosed(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.ResultAuthenticate }
	testCases := []authCase{
		{description: "missing user context is 500", userID: nil, id: "1", status: http.StatusInternalServerError},
		{description: "non-numeric questionnaire id is 400", userID: ptr("user1"), id: "abc", status: http.StatusBadRequest},
		{
			description: "unknown sharing setting is 500 rather than an implicit grant", userID: ptr("user1"), id: "1", status: http.StatusInternalServerError,
			setup: func(m middlewareMocks) {
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 1).
					Return(&model.ResponseReadPrivilegeInfo{ResSharedTo: "bogus", IsPublished: true, IsAdministrator: true}, nil)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			serveThrough(t, mw, "questionnaireID", tc)
		})
	}
}

func TestTraPMemberAuthenticateWithoutUserContextFailsClosed(t *testing.T) {
	t.Parallel()
	serveThrough(t, func(m *Middleware) echo.MiddlewareFunc { return m.TraPMemberAuthenticate }, "id", authCase{
		userID: nil, id: "1", status: http.StatusInternalServerError,
	})
}

func TestTrapRateLimitIsPerUser(t *testing.T) {
	t.Parallel()
	m := &Middleware{}
	e := echo.New()
	e.GET("/", func(c echo.Context) error { return c.NoContent(http.StatusOK) }, m.SetUserIDMiddleware, m.TrapRateLimitMiddlewareFunc())
	request := func(user string) int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Forwarded-User", user)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec.Code
	}

	// The limiter allows a burst of 60; a tight loop of 200 requests cannot be
	// refilled fast enough to stay under it.
	limited := false
	for range 200 {
		if request("heavy") == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	assert.True(t, limited, "a single user flooding the API must be throttled")
	assert.Equal(t, http.StatusOK, request("other"), "another user must not be affected")
}

func TestTrapRateLimitWithoutUserContextRejects(t *testing.T) {
	t.Parallel()
	m := &Middleware{}
	e := echo.New()
	called := false
	e.GET("/", func(c echo.Context) error { called = true; return c.NoContent(http.StatusOK) }, m.TrapRateLimitMiddlewareFunc())
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.False(t, called)
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "the extractor error is returned as-is")
}
