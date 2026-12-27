package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/model"
	"go.uber.org/mock/gomock"
)

func TestForwardedIdentity(t *testing.T) {
	t.Parallel()
	mw := &Middleware{}
	e := echo.New()
	e.Use(mw.SetUserIDMiddleware, mw.TraPMemberAuthenticate)
	e.GET("/", func(c *echo.Context) error {
		user, err := mw.GetUserID(c)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, user)
	})
	for _, user := range []string{"alice", "bob"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Forwarded-User", user)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, user, rec.Body.String())
	}
}

func TestResponseReadAuthenticate(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.ResponseReadAuthenticate }
	for _, tc := range []struct {
		name   string
		parent *model.ResponseReadPrivilegeInfo
		err    error
		status int
	}{
		{"owner of published response", &model.ResponseReadPrivilegeInfo{ResSharedTo: "administrators", IsPublished: true}, nil, http.StatusOK},
		{"unpublished", &model.ResponseReadPrivilegeInfo{ResSharedTo: "administrators"}, nil, http.StatusForbidden},
		{"admin of unpublished questionnaire", &model.ResponseReadPrivilegeInfo{ResSharedTo: "administrators", IsAdministrator: true}, nil, http.StatusOK},
		{"deleted parent", nil, model.ErrRecordNotFound, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serveThrough(t, mw, "responseID", authCase{userID: ptr("user1"), id: "7", status: tc.status, setup: func(m middlewareMocks) {
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 7).Return(&model.Respondents{QuestionnaireID: 3, UserTraqid: "user1"}, nil)
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 3).Return(tc.parent, tc.err)
			}})
		})
	}
	t.Run("missing response", func(t *testing.T) {
		serveThrough(t, mw, "responseID", authCase{userID: ptr("user1"), id: "7", status: http.StatusNotFound, setup: func(m middlewareMocks) {
			m.respondent.EXPECT().GetRespondent(gomock.Any(), 7).Return(nil, model.ErrRecordNotFound)
		}})
	})
	t.Run("another user's draft is hidden", func(t *testing.T) {
		serveThrough(t, mw, "responseID", authCase{userID: ptr("user1"), id: "7", status: http.StatusNotFound, setup: func(m middlewareMocks) {
			m.respondent.EXPECT().GetRespondent(gomock.Any(), 7).Return(&model.Respondents{UserTraqid: "user2"}, nil)
		}})
	})
	for _, tc := range resultAccessCases() {
		t.Run("other submission/"+tc.description, func(t *testing.T) {
			serveThrough(t, mw, "responseID", authCase{userID: ptr("user1"), id: "7", status: tc.status, setup: func(m middlewareMocks) {
				other := &model.Respondents{UserTraqid: "user2", SubmittedAt: null.TimeFrom(time.Now())}
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 7).Return(other, nil)
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByResponseID(gomock.Any(), "user1", 7).Return(tc.info, tc.err)
			}})
		})
	}
}

func TestRespondentAuthenticate(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.RespondentAuthenticate }
	for _, tc := range []struct {
		name, owner string
		parent      *model.ResponseReadPrivilegeInfo
		err         error
		status      int
	}{
		{"owner", "user1", &model.ResponseReadPrivilegeInfo{IsPublished: true}, nil, http.StatusOK},
		{"deleted parent", "user1", nil, model.ErrRecordNotFound, http.StatusNotFound},
		{"unpublished", "user1", &model.ResponseReadPrivilegeInfo{}, nil, http.StatusForbidden},
		{"admin cannot edit unpublished response", "user1", &model.ResponseReadPrivilegeInfo{IsAdministrator: true}, nil, http.StatusMethodNotAllowed},
		{"another user's response", "user2", &model.ResponseReadPrivilegeInfo{IsPublished: true}, nil, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serveThrough(t, mw, "responseID", authCase{method: http.MethodPatch, userID: ptr("user1"), id: "7", status: tc.status, setup: func(m middlewareMocks) {
				m.respondent.EXPECT().GetRespondent(gomock.Any(), 7).Return(&model.Respondents{QuestionnaireID: 3, UserTraqid: tc.owner}, nil)
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 3).Return(tc.parent, tc.err)
			}})
		})
	}
	t.Run("missing response", func(t *testing.T) {
		serveThrough(t, mw, "responseID", authCase{method: http.MethodPatch, userID: ptr("user1"), id: "7", status: http.StatusNotFound, setup: func(m middlewareMocks) {
			m.respondent.EXPECT().GetRespondent(gomock.Any(), 7).Return(nil, model.ErrRecordNotFound)
		}})
	})
}

type resultAccessCase struct {
	description string
	info        *model.ResponseReadPrivilegeInfo
	err         error
	status      int
}

func resultAccessCases() []resultAccessCase {
	return []resultAccessCase{
		{"public", &model.ResponseReadPrivilegeInfo{ResSharedTo: "public", IsPublished: true}, nil, http.StatusOK},
		{"admins only", &model.ResponseReadPrivilegeInfo{ResSharedTo: "administrators", IsPublished: true}, nil, http.StatusForbidden},
		{"missing", nil, model.ErrRecordNotFound, http.StatusNotFound},
		{"lookup failure", nil, errInjected, http.StatusInternalServerError},
		{"invalid sharing", &model.ResponseReadPrivilegeInfo{ResSharedTo: "invalid"}, nil, http.StatusInternalServerError},
	}
}

func TestResultAuthenticate(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.ResultAuthenticate }
	for _, tc := range resultAccessCases() {
		t.Run(tc.description, func(t *testing.T) {
			serveThrough(t, mw, "questionnaireID", authCase{userID: ptr("user1"), id: "3", status: tc.status, setup: func(m middlewareMocks) {
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 3).Return(tc.info, tc.err)
			}})
		})
	}
}

func TestCheckResponseReadPrivilege(t *testing.T) {
	t.Parallel()
	type info = model.ResponseReadPrivilegeInfo
	for _, tc := range []struct {
		name    string
		access  info
		allowed bool
	}{
		{"public", info{ResSharedTo: "public", IsPublished: true}, true},
		{"unpublished", info{ResSharedTo: "public"}, false},
		{"unpublished admin", info{ResSharedTo: "public", IsAdministrator: true}, true},
		{"admins only", info{ResSharedTo: "administrators", IsPublished: true, IsAdministrator: true}, true},
		{"not an admin", info{ResSharedTo: "administrators", IsPublished: true}, false},
		{"admin without response", info{ResSharedTo: "respondents", IsPublished: true, IsAdministrator: true}, true},
		{"respondent", info{ResSharedTo: "respondents", IsPublished: true, IsRespondent: true}, true},
		{"no response", info{ResSharedTo: "respondents", IsPublished: true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			allowed, err := checkResponseReadPrivilege(&tc.access)
			assert.NoError(t, err)
			assert.Equal(t, tc.allowed, allowed)
		})
	}
	_, err := checkResponseReadPrivilege(&info{ResSharedTo: "invalid"})
	assert.Error(t, err)
}

func TestResultOrMyResponseAuthenticate(t *testing.T) {
	t.Parallel()
	mw := func(m *Middleware) echo.MiddlewareFunc { return m.ResultOrMyResponseAuthenticate }
	for _, tc := range []struct {
		name, query string
		published   bool
		err         error
		status      int
	}{
		{"own", "?onlyMyResponse=true", true, nil, http.StatusOK},
		{"own unpublished", "?onlyMyResponse=true", false, nil, http.StatusForbidden},
		{"draft", "?isDraft=true", true, nil, http.StatusOK},
		{"draft unpublished", "?isDraft=true", false, nil, http.StatusForbidden},
		{"deleted", "?onlyMyResponse=true", false, model.ErrRecordNotFound, http.StatusNotFound},
		{"draft overrides explicit false", "?onlyMyResponse=false&isDraft=true", true, nil, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serveThrough(t, mw, "questionnaireID", authCase{userID: ptr("user1"), id: "3", query: tc.query, status: tc.status, setup: func(m middlewareMocks) {
				m.admin.EXPECT().CheckQuestionnaireAdmin(gomock.Any(), "user1", 3).Return(false, nil)
				m.questionnaire.EXPECT().GetQuestionnaireIsPublished(gomock.Any(), 3).Return(tc.published, tc.err)
			}})
		})
	}
	for _, tc := range []struct {
		name, query, sharing string
		status               int
	}{
		{"default", "", "public", http.StatusOK},
		{"explicit false", "?onlyMyResponse=false", "administrators", http.StatusForbidden},
		{"invalid flag", "?onlyMyResponse=invalid", "administrators", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serveThrough(t, mw, "questionnaireID", authCase{userID: ptr("user1"), id: "3", query: tc.query, status: tc.status, setup: func(m middlewareMocks) {
				m.questionnaire.EXPECT().GetResponseReadPrivilegeInfoByQuestionnaireID(gomock.Any(), "user1", 3).Return(&model.ResponseReadPrivilegeInfo{ResSharedTo: tc.sharing, IsPublished: true}, nil)
			}})
		})
	}
}
