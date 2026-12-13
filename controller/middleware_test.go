package controller

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"go.uber.org/mock/gomock"
	"gopkg.in/guregu/null.v4"
)

type CallChecker struct {
	IsCalled bool
}

func (cc *CallChecker) Handler(c echo.Context) error {
	cc.IsCalled = true

	return c.NoContent(http.StatusOK)
}

func TestSetUserIDMiddleware(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockAdministrator := mock_model.NewMockIAdministrator(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)

	middleware := NewMiddleware(mockAdministrator, mockRespondent, mockQuestion, mockQuestionnaire)

	type args struct {
		userID string
	}
	type expect struct {
		userID interface{}
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "正常なユーザーIDなのでユーザーID取得",
			args: args{
				userID: "mazrean",
			},
			expect: expect{
				userID: "mazrean",
			},
		},
		{
			description: "ユーザーIDが空なのでmds_boy",
			args: args{
				userID: "",
			},
			expect: expect{
				userID: "mds_boy",
			},
		},
		{
			description: "ユーザーIDが-なので-",
			args: args{
				userID: "-",
			},
			expect: expect{
				userID: "-",
			},
		},
	}

	for _, testCase := range testCases {
		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		req.Header.Set("X-Forwarded-User", testCase.args.userID)

		e.HTTPErrorHandler(middleware.SetUserIDMiddleware(func(c echo.Context) error {
			assertion.Equal(testCase.expect.userID, c.Get(userIDKey), testCase.description, "userID")
			return c.NoContent(http.StatusOK)
		})(c), c)

		assertion.Equal(http.StatusOK, rec.Code, testCase.description, "status code")
	}
}

func TestTraPMemberAuthenticate(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockAdministrator := mock_model.NewMockIAdministrator(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)

	middleware := NewMiddleware(mockAdministrator, mockRespondent, mockQuestion, mockQuestionnaire)

	type args struct {
		userID string
	}
	type expect struct {
		statusCode int
		isCalled   bool
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "正常なユーザーIDなので通す",
			args: args{
				userID: "mazrean",
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "ユーザーIDが-なので401",
			args: args{
				userID: "-",
			},
			expect: expect{
				statusCode: http.StatusUnauthorized,
				isCalled:   false,
			},
		},
	}

	for _, testCase := range testCases {
		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		c.Set(userIDKey, testCase.args.userID)

		callChecker := CallChecker{}

		e.HTTPErrorHandler(middleware.TraPMemberAuthenticate(callChecker.Handler)(c), c)

		assertion.Equal(testCase.expect.statusCode, rec.Code, testCase.description, "status code")
		assertion.Equal(testCase.expect.isCalled, testCase.expect.statusCode == http.StatusOK, testCase.description, "isCalled")
	}
}

func TestResponseReadAuthenticate(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockAdministrator := mock_model.NewMockIAdministrator(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)

	middleware := NewMiddleware(mockAdministrator, mockRespondent, mockQuestion, mockQuestionnaire)

	type args struct {
		userID                                        string
		respondent                                    *model.Respondents
		GetRespondentError                            error
		ExecutesParentPrivilegeCheck                  bool
		ParentPrivilegeInfo                           *model.ResponseReadPrivilegeInfo
		GetParentPrivilegeError                       error
		ExecutesResponseReadPrivilegeCheck            bool
		haveReadPrivilege                             bool
		GetResponseReadPrivilegeInfoByResponseIDError error
		checkResponseReadPrivilegeError               error
	}
	type expect struct {
		statusCode int
		isCalled   bool
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "公開済みアンケートの回答者本人は閲覧できる",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					QuestionnaireID: 1,
					UserTraqid:      "user1",
				},
				ExecutesParentPrivilegeCheck: true,
				ParentPrivilegeInfo: &model.ResponseReadPrivilegeInfo{
					ResSharedTo: "administrators",
					IsPublished: true,
				},
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "非公開アンケートの非管理者である回答者本人は403",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					QuestionnaireID: 1,
					UserTraqid:      "user1",
				},
				ExecutesParentPrivilegeCheck: true,
				ParentPrivilegeInfo: &model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "administrators",
					IsPublished:     false,
					IsAdministrator: false,
				},
			},
			expect: expect{
				statusCode: http.StatusForbidden,
				isCalled:   false,
			},
		},
		{
			description: "非公開アンケートの管理者である回答者本人は閲覧できる",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					QuestionnaireID: 1,
					UserTraqid:      "user1",
				},
				ExecutesParentPrivilegeCheck: true,
				ParentPrivilegeInfo: &model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "administrators",
					IsPublished:     false,
					IsAdministrator: true,
				},
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "親アンケートが削除済みの回答者本人は404",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					QuestionnaireID: 1,
					UserTraqid:      "user1",
				},
				ExecutesParentPrivilegeCheck: true,
				GetParentPrivilegeError:      model.ErrRecordNotFound,
			},
			expect: expect{
				statusCode: http.StatusNotFound,
				isCalled:   false,
			},
		},
		{
			description: "GetRespondentがErrRecordNotFoundの場合404",
			args: args{
				userID:             "user1",
				GetRespondentError: model.ErrRecordNotFound,
			},
			expect: expect{
				statusCode: http.StatusNotFound,
				isCalled:   false,
			},
		},
		{
			description: "respondentがnilの場合500",
			args: args{
				userID:     "user1",
				respondent: nil,
			},
			expect: expect{
				statusCode: http.StatusInternalServerError,
				isCalled:   false,
			},
		},
		{
			description: "GetRespondentがエラー(ErrRecordNotFound以外)の場合500",
			args: args{
				GetRespondentError: errors.New("error"),
			},
			expect: expect{
				statusCode: http.StatusInternalServerError,
				isCalled:   false,
			},
		},
		{
			description: "responseがsubmitされていない場合404",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					UserTraqid:  "user2",
					SubmittedAt: null.Time{},
				},
			},
			expect: expect{
				statusCode: http.StatusNotFound,
				isCalled:   false,
			},
		},
		{
			description: "この回答の回答者でなくてもsubmitされていてhaveReadPrivilegeがtrueの場合通す",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					UserTraqid:  "user2",
					SubmittedAt: null.NewTime(time.Now(), true),
				},
				ExecutesResponseReadPrivilegeCheck: true,
				haveReadPrivilege:                  true,
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "この回答の回答者でなく、submitされていてhaveReadPrivilegeがfalseの場合403",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					UserTraqid:  "user2",
					SubmittedAt: null.NewTime(time.Now(), true),
				},
				ExecutesResponseReadPrivilegeCheck: true,
				haveReadPrivilege:                  false,
			},
			expect: expect{
				statusCode: http.StatusForbidden,
				isCalled:   false,
			},
		},
		{
			description: "GetResponseReadPrivilegeInfoByResponseIDがErrRecordNotFoundの場合404",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					UserTraqid:  "user2",
					SubmittedAt: null.NewTime(time.Now(), true),
				},
				ExecutesResponseReadPrivilegeCheck:            true,
				haveReadPrivilege:                             false,
				GetResponseReadPrivilegeInfoByResponseIDError: model.ErrRecordNotFound,
			},
			expect: expect{
				statusCode: http.StatusNotFound,
				isCalled:   false,
			},
		},
		{
			description: "GetResponseReadPrivilegeInfoByResponseIDがエラー(ErrRecordNotFound以外)の場合500",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					UserTraqid:  "user2",
					SubmittedAt: null.NewTime(time.Now(), true),
				},
				ExecutesResponseReadPrivilegeCheck:            true,
				haveReadPrivilege:                             false,
				GetResponseReadPrivilegeInfoByResponseIDError: errors.New("error"),
			},
			expect: expect{
				statusCode: http.StatusInternalServerError,
				isCalled:   false,
			},
		},
		{
			description: "checkResponseReadPrivilegeがエラーの場合500",
			args: args{
				userID: "user1",
				respondent: &model.Respondents{
					UserTraqid:  "user2",
					SubmittedAt: null.NewTime(time.Now(), true),
				},
				ExecutesResponseReadPrivilegeCheck: true,
				haveReadPrivilege:                  false,
				checkResponseReadPrivilegeError:    errors.New("error"),
			},
			expect: expect{
				statusCode: http.StatusInternalServerError,
				isCalled:   false,
			},
		},
	}

	for _, testCase := range testCases {
		responseID := 1

		var responseReadPrivilegeInfo model.ResponseReadPrivilegeInfo
		if testCase.args.checkResponseReadPrivilegeError != nil {
			responseReadPrivilegeInfo = model.ResponseReadPrivilegeInfo{
				ResSharedTo: "invalid value",
			}
		} else if testCase.args.haveReadPrivilege {
			responseReadPrivilegeInfo = model.ResponseReadPrivilegeInfo{
				ResSharedTo: "public",
				IsPublished: true,
			}
		} else {
			responseReadPrivilegeInfo = model.ResponseReadPrivilegeInfo{
				ResSharedTo: "administrators",
				IsPublished: true,
			}
		}

		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/responses/:responseID")
		c.SetParamNames("responseID")
		c.SetParamValues(strconv.Itoa(responseID))
		c.Set(userIDKey, testCase.args.userID)

		mockRespondent.
			EXPECT().
			GetRespondent(c.Request().Context(), responseID).
			Return(testCase.args.respondent, testCase.args.GetRespondentError)
		if testCase.args.ExecutesParentPrivilegeCheck {
			mockQuestionnaire.
				EXPECT().
				GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), testCase.args.userID, testCase.args.respondent.QuestionnaireID).
				Return(testCase.args.ParentPrivilegeInfo, testCase.args.GetParentPrivilegeError)
		}
		if testCase.args.ExecutesResponseReadPrivilegeCheck {
			mockQuestionnaire.
				EXPECT().
				GetResponseReadPrivilegeInfoByResponseID(c.Request().Context(), testCase.args.userID, responseID).
				Return(&responseReadPrivilegeInfo, testCase.args.GetResponseReadPrivilegeInfoByResponseIDError)
		}

		callChecker := CallChecker{}

		e.HTTPErrorHandler(middleware.ResponseReadAuthenticate(callChecker.Handler)(c), c)

		assertion.Equalf(testCase.expect.statusCode, rec.Code, testCase.description, "status code")
		assertion.Equalf(testCase.expect.isCalled, callChecker.IsCalled, testCase.description, "isCalled")
	}
}

func TestRespondentAuthenticate(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockAdministrator := mock_model.NewMockIAdministrator(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)
	middleware := NewMiddleware(mockAdministrator, mockRespondent, mockQuestion, mockQuestionnaire)

	testCases := []struct {
		description          string
		userID               string
		respondent           *model.Respondents
		getRespondentErr     error
		checkParent          bool
		parentPrivilege      *model.ResponseReadPrivilegeInfo
		getParentErr         error
		expectedStatusCode   int
		expectedCalledStatus bool
	}{
		{
			description: "公開済みアンケートの回答者本人は通す",
			userID:      "user1",
			respondent:  &model.Respondents{QuestionnaireID: 1, UserTraqid: "user1"},
			checkParent: true,
			parentPrivilege: &model.ResponseReadPrivilegeInfo{
				IsPublished:     true,
				IsAdministrator: false,
			},
			expectedStatusCode:   http.StatusOK,
			expectedCalledStatus: true,
		},
		{
			description:          "存在しない回答は404",
			userID:               "user1",
			getRespondentErr:     model.ErrRecordNotFound,
			expectedStatusCode:   http.StatusNotFound,
			expectedCalledStatus: false,
		},
		{
			description:          "親アンケート削除済みなら回答者本人でも404",
			userID:               "user1",
			respondent:           &model.Respondents{QuestionnaireID: 1, UserTraqid: "user1"},
			checkParent:          true,
			getParentErr:         model.ErrRecordNotFound,
			expectedStatusCode:   http.StatusNotFound,
			expectedCalledStatus: false,
		},
		{
			description: "非公開アンケートの非管理者である回答者本人は403",
			userID:      "user1",
			respondent:  &model.Respondents{QuestionnaireID: 1, UserTraqid: "user1"},
			checkParent: true,
			parentPrivilege: &model.ResponseReadPrivilegeInfo{
				IsPublished:     false,
				IsAdministrator: false,
			},
			expectedStatusCode:   http.StatusForbidden,
			expectedCalledStatus: false,
		},
		{
			description: "非公開アンケートの管理者である回答者本人は405",
			userID:      "user1",
			respondent:  &model.Respondents{QuestionnaireID: 1, UserTraqid: "user1"},
			checkParent: true,
			parentPrivilege: &model.ResponseReadPrivilegeInfo{
				IsPublished:     false,
				IsAdministrator: true,
			},
			expectedStatusCode:   http.StatusMethodNotAllowed,
			expectedCalledStatus: false,
		},
		{
			description: "他人の回答の編集・削除は403",
			userID:      "user1",
			respondent:  &model.Respondents{QuestionnaireID: 1, UserTraqid: "user2"},
			checkParent: true,
			parentPrivilege: &model.ResponseReadPrivilegeInfo{
				IsPublished:     true,
				IsAdministrator: false,
			},
			expectedStatusCode:   http.StatusForbidden,
			expectedCalledStatus: false,
		},
	}

	for _, tc := range testCases {
		e := echo.New()
		req := httptest.NewRequest(http.MethodPatch, "/responses/1", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetParamNames("responseID")
		c.SetParamValues("1")
		c.Set(userIDKey, tc.userID)

		mockRespondent.EXPECT().
			GetRespondent(c.Request().Context(), 1).
			Return(tc.respondent, tc.getRespondentErr)
		if tc.checkParent {
			mockQuestionnaire.EXPECT().
				GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), tc.userID, tc.respondent.QuestionnaireID).
				Return(tc.parentPrivilege, tc.getParentErr)
		}

		callChecker := CallChecker{}
		e.HTTPErrorHandler(middleware.RespondentAuthenticate(callChecker.Handler)(c), c)
		assert.Equal(t, tc.expectedStatusCode, rec.Code, tc.description)
		assert.Equal(t, tc.expectedCalledStatus, callChecker.IsCalled, tc.description)
	}
}

func TestResultAuthenticate(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockAdministrator := mock_model.NewMockIAdministrator(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)

	middleware := NewMiddleware(mockAdministrator, mockRespondent, mockQuestion, mockQuestionnaire)

	type args struct {
		haveReadPrivilege                             bool
		GetResponseReadPrivilegeInfoByResponseIDError error
		checkResponseReadPrivilegeError               error
	}
	type expect struct {
		statusCode int
		isCalled   bool
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "haveReadPrivilegeがtrueの場合通す",
			args: args{
				haveReadPrivilege: true,
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "haveReadPrivilegeがfalseの場合403",
			args: args{
				haveReadPrivilege: false,
			},
			expect: expect{
				statusCode: http.StatusForbidden,
				isCalled:   false,
			},
		},
		{
			description: "GetResponseReadPrivilegeInfoByResponseIDがErrRecordNotFoundの場合404",
			args: args{
				haveReadPrivilege: false,
				GetResponseReadPrivilegeInfoByResponseIDError: model.ErrRecordNotFound,
			},
			expect: expect{
				statusCode: http.StatusNotFound,
				isCalled:   false,
			},
		},
		{
			description: "GetResponseReadPrivilegeInfoByResponseIDがエラー(ErrRecordNotFound以外)の場合500",
			args: args{
				haveReadPrivilege: false,
				GetResponseReadPrivilegeInfoByResponseIDError: errors.New("error"),
			},
			expect: expect{
				statusCode: http.StatusInternalServerError,
				isCalled:   false,
			},
		},
		{
			description: "checkResponseReadPrivilegeがエラーの場合500",
			args: args{
				haveReadPrivilege:               false,
				checkResponseReadPrivilegeError: errors.New("error"),
			},
			expect: expect{
				statusCode: http.StatusInternalServerError,
				isCalled:   false,
			},
		},
	}

	for _, testCase := range testCases {
		userID := "testUser"
		questionnaireID := 1
		var responseReadPrivilegeInfo model.ResponseReadPrivilegeInfo
		if testCase.args.checkResponseReadPrivilegeError != nil {
			responseReadPrivilegeInfo = model.ResponseReadPrivilegeInfo{
				ResSharedTo: "invalid value",
			}
		} else if testCase.args.haveReadPrivilege {
			responseReadPrivilegeInfo = model.ResponseReadPrivilegeInfo{
				ResSharedTo: "public",
				IsPublished: true,
			}
		} else {
			responseReadPrivilegeInfo = model.ResponseReadPrivilegeInfo{
				ResSharedTo: "administrators",
				IsPublished: true,
			}
		}

		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/results/%d", questionnaireID), nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/results/:questionnaireID")
		c.SetParamNames("questionnaireID")
		c.SetParamValues(strconv.Itoa(questionnaireID))
		c.Set(userIDKey, userID)

		mockQuestionnaire.
			EXPECT().
			GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), userID, questionnaireID).
			Return(&responseReadPrivilegeInfo, testCase.args.GetResponseReadPrivilegeInfoByResponseIDError)

		callChecker := CallChecker{}

		e.HTTPErrorHandler(middleware.ResultAuthenticate(callChecker.Handler)(c), c)

		assertion.Equalf(testCase.expect.statusCode, rec.Code, testCase.description, "status code")
		assertion.Equalf(testCase.expect.isCalled, callChecker.IsCalled, testCase.description, "isCalled")
	}
}

func TestCheckResponseReadPrivilege(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		responseReadPrivilegeInfo model.ResponseReadPrivilegeInfo
	}
	type expect struct {
		haveReadPrivilege bool
		isErr             bool
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "res_shared_toがpublic、administrators、respondentsのいずれでもない場合エラー",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo: "invalid value",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "res_shared_toがpublicかつ公開済みの場合true",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo: "public",
					IsPublished: true,
				},
			},
			expect: expect{
				haveReadPrivilege: true,
			},
		},
		{
			description: "res_shared_toがpublicでも未公開かつadministratorでない場合false",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "public",
					IsPublished:     false,
					IsAdministrator: false,
				},
			},
			expect: expect{
				haveReadPrivilege: false,
			},
		},
		{
			description: "未公開でもadministratorの場合true",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "public",
					IsPublished:     false,
					IsAdministrator: true,
				},
			},
			expect: expect{
				haveReadPrivilege: true,
			},
		},
		{
			description: "res_shared_toがadministratorsかつadministratorの場合true",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "administrators",
					IsPublished:     true,
					IsAdministrator: true,
				},
			},
			expect: expect{
				haveReadPrivilege: true,
			},
		},
		{
			description: "res_shared_toがadministratorsかつadministratorでない場合false",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "administrators",
					IsPublished:     true,
					IsAdministrator: false,
				},
			},
		},
		{
			description: "res_shared_toがrespondentsかつadministratorの場合true",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "respondents",
					IsPublished:     true,
					IsAdministrator: true,
				},
			},
			expect: expect{
				haveReadPrivilege: true,
			},
		},
		{
			description: "res_shared_toがrespondentsかつrespondentの場合true",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:  "respondents",
					IsPublished:  true,
					IsRespondent: true,
				},
			},
			expect: expect{
				haveReadPrivilege: true,
			},
		},
		{
			description: "res_shared_toがrespondentsかつ、administratorでもrespondentでない場合false",
			args: args{
				responseReadPrivilegeInfo: model.ResponseReadPrivilegeInfo{
					ResSharedTo:     "respondents",
					IsPublished:     true,
					IsAdministrator: false,
					IsRespondent:    false,
				},
			},
			expect: expect{
				haveReadPrivilege: false,
			},
		},
	}

	for _, testCase := range testCases {
		haveReadPrivilege, err := checkResponseReadPrivilege(&testCase.args.responseReadPrivilegeInfo)

		if testCase.expect.isErr {
			assertion.Errorf(err, testCase.description, "error")
		} else {
			assertion.NoErrorf(err, testCase.description, "no error")
			assertion.Equalf(testCase.expect.haveReadPrivilege, haveReadPrivilege, testCase.description, "haveReadPrivilege")
		}
	}
}

func TestResultOrMyResponseAuthenticate(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRespondent := mock_model.NewMockIRespondent(ctrl)
	mockAdministrator := mock_model.NewMockIAdministrator(ctrl)
	mockQuestionnaire := mock_model.NewMockIQuestionnaire(ctrl)
	mockQuestion := mock_model.NewMockIQuestion(ctrl)

	middleware := NewMiddleware(mockAdministrator, mockRespondent, mockQuestion, mockQuestionnaire)

	type args struct {
		query               string
		isPublished         bool
		questionnaireNotFnd bool
		resultPrivilege     model.ResponseReadPrivilegeInfo
	}
	type expect struct {
		statusCode int
		isCalled   bool
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "onlyMyResponse=trueなら全体結果権限がなくても公開済みアンケートを読めれば通す",
			args: args{
				query:       "?onlyMyResponse=true",
				isPublished: true,
				resultPrivilege: model.ResponseReadPrivilegeInfo{
					ResSharedTo: "administrators",
					IsPublished: true,
				},
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "onlyMyResponse=trueでも未公開アンケートなら403",
			args: args{
				query:       "?onlyMyResponse=true",
				isPublished: false,
				resultPrivilege: model.ResponseReadPrivilegeInfo{
					ResSharedTo: "public",
					IsPublished: false,
				},
			},
			expect: expect{
				statusCode: http.StatusForbidden,
				isCalled:   false,
			},
		},
		{
			description: "onlyMyResponse=falseなら従来通り全体結果権限を見る",
			args: args{
				query:       "?onlyMyResponse=false",
				isPublished: true,
				resultPrivilege: model.ResponseReadPrivilegeInfo{
					ResSharedTo: "administrators",
					IsPublished: true,
				},
			},
			expect: expect{
				statusCode: http.StatusForbidden,
				isCalled:   false,
			},
		},
		{
			description: "onlyMyResponse未指定なら従来通り全体結果権限を見る",
			args: args{
				isPublished: true,
				resultPrivilege: model.ResponseReadPrivilegeInfo{
					ResSharedTo: "public",
					IsPublished: true,
				},
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "isDraft=true単独指定時は全体結果権限がなくても公開済みアンケートなら通す",
			args: args{
				query:       "?isDraft=true",
				isPublished: true,
			},
			expect: expect{
				statusCode: http.StatusOK,
				isCalled:   true,
			},
		},
		{
			description: "isDraft=true単独指定時でも未公開アンケートなら403",
			args: args{
				query:       "?isDraft=true",
				isPublished: false,
			},
			expect: expect{
				statusCode: http.StatusForbidden,
				isCalled:   false,
			},
		},
		{
			description: "onlyMyResponse=trueでも削除済みアンケートなら404",
			args: args{
				query:               "?onlyMyResponse=true",
				questionnaireNotFnd: true,
			},
			expect: expect{
				statusCode: http.StatusNotFound,
				isCalled:   false,
			},
		},
	}

	for _, testCase := range testCases {
		userID := "testUser"
		questionnaireID := 1

		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaires/%d/responses%s", questionnaireID, testCase.args.query), nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath("/questionnaires/:questionnaireID/responses")
		c.SetParamNames("questionnaireID")
		c.SetParamValues(strconv.Itoa(questionnaireID))
		c.Set(userIDKey, userID)

		if testCase.args.query == "?onlyMyResponse=true" || testCase.args.query == "?isDraft=true" {
			mockAdministrator.
				EXPECT().
				CheckQuestionnaireAdmin(c.Request().Context(), userID, questionnaireID).
				Return(false, nil)
			var info *model.Questionnaires
			var infoErr error
			if testCase.args.questionnaireNotFnd {
				infoErr = model.ErrRecordNotFound
			} else {
				info = &model.Questionnaires{IsPublished: testCase.args.isPublished}
			}
			mockQuestionnaire.
				EXPECT().
				GetQuestionnaireInfo(c.Request().Context(), questionnaireID).
				Return(info, nil, nil, nil, nil, nil, nil, nil, infoErr)
		} else {
			mockQuestionnaire.
				EXPECT().
				GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), userID, questionnaireID).
				Return(&testCase.args.resultPrivilege, nil)
		}

		callChecker := CallChecker{}

		e.HTTPErrorHandler(middleware.ResultOrMyResponseAuthenticate(callChecker.Handler)(c), c)

		assertion.Equalf(testCase.expect.statusCode, rec.Code, testCase.description, "status code")
		assertion.Equalf(testCase.expect.isCalled, callChecker.IsCalled, testCase.description, "isCalled")
	}
}
