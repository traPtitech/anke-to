// todo: set up the mock server for user group and add testCases for user group

package controller

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq/mock_traq"
	"go.uber.org/mock/gomock"
	"gopkg.in/guregu/null.v4"
)

const (
	userOne   = "userOne"
	userTwo   = "userTwo"
	userThree = "userThree"
	userFour  = "userFour"
	userFive  = "userFive"
)

var (
	// groupOne   = uuid.MustParse("3d123d8d-509b-4221-bc1d-82e94deac563") // userOne, userTwo
	// groupTwo   = uuid.MustParse("c9e3766a-a307-4100-9df1-24943de026c2") // userThree, userFour
	// groupThree = uuid.MustParse("313e4211-715c-4ae6-a247-79a204c50382")
	// groupFour  = uuid.MustParse("8564a706-f9d4-46f5-852c-3d44a474902a")
	// groupFive  = uuid.MustParse("db7f3c13-eb4f-4890-9773-286dde024d4c")

	sampleAdmin                          = openapi.UsersAndGroups{}
	sampleTarget                         = openapi.UsersAndGroups{}
	sampleQuestionSettingsText           = openapi.NewQuestion{}
	sampleQuestionSettingsTextLong       = openapi.NewQuestion{}
	sampleQuestionSettingsNumber         = openapi.NewQuestion{}
	sampleQuestionSettingsSingleChoice   = openapi.NewQuestion{}
	sampleQuestionSettingsMultipleChoice = openapi.NewQuestion{}
	sampleQeustionsettingsScale          = openapi.NewQuestion{}
	sampleQuestionnaire                  = openapi.PostQuestionnaireJSONRequestBody{}
	sampleQuestionnaireOnce              sync.Once
)

type recordingWebhook struct {
	messages []string
}

func (w *recordingWebhook) PostMessage(message string) error {
	w.messages = append(w.messages, message)
	return nil
}

func newTestQuestionnaireWithWebhook(webhook *recordingWebhook) *Questionnaire {
	response := NewResponse(IQuestionnaire, IRespondent, IResponse, ITarget, IQuestion, IOption, IValidation, IScaleLabel, ITransaction)
	return NewQuestionnaire(IQuestionnaire, ITarget, ITargetGroup, ITargetUser, IAdministrator, IAdministratorGroup, IAdministratorUser, IQuestion, IOption, IScaleLabel, IValidation, ITransaction, IRespondent, webhook, nil, response, NewReminder(nil))
}

func setupSampleQuestionnaire() {
	sampleQuestionnaireOnce.Do(func() {
		sampleQuestionSettingsText = openapi.NewQuestion{
			Title:      "質問（テキスト）",
			IsRequired: true,
		}
		sampleQuestionSettingsTextMaxLength := 100
		err := sampleQuestionSettingsText.FromQuestionSettingsText(openapi.QuestionSettingsText{
			MaxLength:    &sampleQuestionSettingsTextMaxLength,
			QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
		})
		if err != nil {
			panic(fmt.Sprintf("failed to setup sampleQuestionSettingsText: %v", err))
		}
		sampleQuestionSettingsTextLong = openapi.NewQuestion{
			Title:      "質問（ロングテキスト）",
			IsRequired: true,
		}
		sampleQuestionSettingsTextLongMaxLength := 500
		err = sampleQuestionSettingsTextLong.FromQuestionSettingsTextLong(openapi.QuestionSettingsTextLong{
			MaxLength:    &sampleQuestionSettingsTextLongMaxLength,
			QuestionType: openapi.QuestionSettingsTextLongQuestionTypeTextLong,
		})
		if err != nil {
			panic(fmt.Sprintf("failed to setup sampleQuestionSettingsTextLong: %v", err))
		}
		sampleQuestionSettingsNumber = openapi.NewQuestion{
			Title:      "質問（数値）",
			IsRequired: true,
		}
		sampleQuestionSettingsNumberMaxValue := 100.5
		sampleQuestionSettingsNumberMinValue := 0.5
		err = sampleQuestionSettingsNumber.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{
			MaxValue:     &sampleQuestionSettingsNumberMaxValue,
			MinValue:     &sampleQuestionSettingsNumberMinValue,
			QuestionType: openapi.QuestionSettingsNumberQuestionTypeNumber,
		})
		if err != nil {
			panic(fmt.Sprintf("failed to setup sampleQuestionSettingsNumber: %v", err))
		}
		sampleQuestionSettingsSingleChoice = openapi.NewQuestion{
			Title:      "質問（単一選択）",
			IsRequired: true,
		}
		err = sampleQuestionSettingsSingleChoice.FromQuestionSettingsSingleChoice(openapi.QuestionSettingsSingleChoice{
			Options:      []string{"選択肢A", "選択肢B", "選択肢C", "選択肢D"},
			QuestionType: openapi.QuestionSettingsSingleChoiceQuestionTypeSingleChoice,
		})
		if err != nil {
			panic(fmt.Sprintf("failed to setup sampleQuestionSettingsSingleChoice: %v", err))
		}
		sampleQuestionSettingsMultipleChoice = openapi.NewQuestion{
			Title:      "質問（複数選択）",
			IsRequired: true,
		}
		err = sampleQuestionSettingsMultipleChoice.FromQuestionSettingsMultipleChoice(openapi.QuestionSettingsMultipleChoice{
			Options:      []string{"選択肢A", "選択肢B", "選択肢C", "選択肢D"},
			QuestionType: openapi.QuestionSettingsMultipleChoiceQuestionTypeMultipleChoice,
		})
		if err != nil {
			panic(fmt.Sprintf("failed to setup sampleQuestionSettingsMultipleChoice: %v", err))
		}
		sampleQeustionsettingsScale = openapi.NewQuestion{
			Title:      "質問（スケール）",
			IsRequired: true,
		}
		sampleQeustionsettingsScaleMaxLabel := "最大値"
		sampleQeustionsettingsScaleMinLabel := "最小値"
		err = sampleQeustionsettingsScale.FromQuestionSettingsScale(openapi.QuestionSettingsScale{
			MaxLabel:     &sampleQeustionsettingsScaleMaxLabel,
			MaxValue:     10,
			MinLabel:     &sampleQeustionsettingsScaleMinLabel,
			MinValue:     1,
			QuestionType: openapi.QuestionSettingsScaleQuestionTypeScale,
		})
		if err != nil {
			panic(fmt.Sprintf("failed to setup sampleQeustionsettingsScale: %v", err))
		}

		sampleAdmin = openapi.UsersAndGroups{
			Users:  []string{userOne},
			Groups: []uuid.UUID{},
		}

		sampleTarget = openapi.UsersAndGroups{
			Users:  []string{userThree},
			Groups: []uuid.UUID{},
		}

		sampleQuestionnaire = openapi.PostQuestionnaireJSONRequestBody{
			Admin:                    sampleAdmin,
			Description:              "第1回集会らん☆ぷろ参加者募集",
			IsDuplicateAnswerAllowed: true,
			IsAnonymous:              false,
			IsPublished:              true,
			Questions: []openapi.NewQuestion{
				sampleQuestionSettingsText,
				sampleQuestionSettingsTextLong,
				sampleQuestionSettingsNumber,
				sampleQuestionSettingsSingleChoice,
				sampleQuestionSettingsMultipleChoice,
				sampleQeustionsettingsScale,
			},
			ResponseDueDateTime: nil,
			ResponseViewableBy:  "anyone",
			Target:              sampleTarget,
			Title:               "第1回集会らん☆ぷろ募集アンケート",
		}
	})
}

func newSampleQuestionnaire() openapi.PostQuestionnaireJSONRequestBody {
	setupSampleQuestionnaire()

	// Deep-copy test fixtures so parallel tests do not share slice-backed state.
	b, err := json.Marshal(sampleQuestionnaire)
	if err != nil {
		panic(fmt.Sprintf("failed to marshal sampleQuestionnaire: %v", err))
	}

	var questionnaire openapi.PostQuestionnaireJSONRequestBody
	if err := json.Unmarshal(b, &questionnaire); err != nil {
		panic(fmt.Sprintf("failed to unmarshal sampleQuestionnaire: %v", err))
	}

	return questionnaire
}

func newQuestion2Question(questionID *int, createdAt *time.Time, newQuestion openapi.NewQuestion) (openapi.Question, error) {
	b, err := newQuestion.MarshalJSON()
	if err != nil {
		return openapi.Question{}, err
	}
	var questionParsed map[string]interface{}
	err = json.Unmarshal([]byte(b), &questionParsed)
	if err != nil {
		return openapi.Question{}, err
	}
	if questionID != nil {
		questionParsed["question_id"] = questionID
	}
	if createdAt != nil {
		questionParsed["created_at"] = createdAt
	}
	b, err = json.Marshal(questionParsed)
	if err != nil {
		return openapi.Question{}, err
	}
	var question openapi.Question
	err = question.UnmarshalJSON(b)
	if err != nil {
		return openapi.Question{}, err
	}
	return question, nil
}

func postQuestionnaireParams2EditQuestionnaireParams(questionnaireID int, questions []openapi.Question, postQuestionnaireParams openapi.PostQuestionnaireJSONRequestBody) openapi.EditQuestionnaireJSONRequestBody {
	editQuestionnaireParams := openapi.EditQuestionnaireJSONRequestBody{
		Admin:                    &postQuestionnaireParams.Admin,
		Description:              postQuestionnaireParams.Description,
		IsDuplicateAnswerAllowed: postQuestionnaireParams.IsDuplicateAnswerAllowed,
		IsAnonymous:              postQuestionnaireParams.IsAnonymous,
		IsPublished:              postQuestionnaireParams.IsPublished,
		QuestionnaireId:          questionnaireID,
		Questions:                questions,
		ResponseDueDateTime:      postQuestionnaireParams.ResponseDueDateTime,
		ResponseViewableBy:       postQuestionnaireParams.ResponseViewableBy,
		Target:                   &postQuestionnaireParams.Target,
		Title:                    postQuestionnaireParams.Title,
	}
	return editQuestionnaireParams
}

func TestGetQuestionnaires(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	uniqueSearchTitle := fmt.Sprintf("search test %d", time.Now().UnixNano())
	specialTargetUser := fmt.Sprintf("stgq%d", time.Now().UnixNano())
	draftAdminUser := fmt.Sprintf("draft-admin-%d", time.Now().UnixNano())

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	_, err = q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.Title = uniqueSearchTitle
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnairePosted1, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.Title = uniqueSearchTitle
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnairePosted2, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.Title = "abcde"
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	_, err = q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.Target.Users = []string{specialTargetUser}
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnairePosted4, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.Title = "draft questionnaire"
	questionnaire.IsPublished = false
	questionnaire.Admin.Users = []string{draftAdminUser}
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnaireDraftByUserOne, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	type args struct {
		userID string
		params openapi.GetQuestionnairesParams
	}
	type expect struct {
		isErr                   bool
		err                     error
		questionnaireIDList     *[]int
		questionnaireIDContains *[]int
		questionnaireIDExcludes *[]int
		totalRecords            *int
		pageMax                 *int
	}
	type test struct {
		description string
		args
		expect
	}

	sortInvalid := (openapi.SortInQuery)("abcde")
	sortCreatedAt := (openapi.SortInQuery)("created_at")
	sortCreatedAtDesc := (openapi.SortInQuery)("-created_at")
	sortTitle := (openapi.SortInQuery)("title")
	sortTitleDesc := (openapi.SortInQuery)("-title")
	sortModifiedAt := (openapi.SortInQuery)("modified_at")
	sortModifiedAtDesc := (openapi.SortInQuery)("-modified_at")
	searchTest := openapi.SearchInQuery(uniqueSearchTitle)
	largePageNum := 100000000
	constTrue := true
	totalRecordsTwo := 2
	pageMaxOne := 1

	testCases := []test{
		{
			description: "valid",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{},
			},
		},
		{
			description: "invalid param sort",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortInvalid,
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "too large page num",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Page: &largePageNum,
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "sort created_at",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortCreatedAt,
				},
			},
		},
		{
			description: "sort -created_at",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortCreatedAtDesc,
				},
			},
		},
		{
			description: "sort title",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortTitle,
				},
			},
		},
		{
			description: "sort -title",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortTitleDesc,
				},
			},
		},
		{
			description: "sort modified_at",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortModifiedAt,
				},
			},
		},
		{
			description: "sort -modified_at",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort: &sortModifiedAtDesc,
				},
			},
		},
		{
			description: "search test",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Search: &searchTest,
				},
			},
			expect: expect{
				totalRecords: &totalRecordsTwo,
				pageMax:      &pageMaxOne,
				questionnaireIDList: &[]int{
					questionnairePosted1.QuestionnaireId,
					questionnairePosted2.QuestionnaireId,
				},
			},
		},
		{
			description: "search test sort created_at",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Sort:   &sortCreatedAt,
					Search: &searchTest,
				},
			},
			expect: expect{
				totalRecords: &totalRecordsTwo,
				pageMax:      &pageMaxOne,
				questionnaireIDList: &[]int{
					questionnairePosted1.QuestionnaireId,
					questionnairePosted2.QuestionnaireId,
				},
			},
		},
		{
			description: "search test count only",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Search:    &searchTest,
					CountOnly: &constTrue,
				},
			},
			expect: expect{
				totalRecords:        &totalRecordsTwo,
				pageMax:             &pageMaxOne,
				questionnaireIDList: &[]int{},
			},
		},
		{
			description: "search test count only ignores page",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					Search:    &searchTest,
					CountOnly: &constTrue,
					Page:      &largePageNum,
				},
			},
			expect: expect{
				totalRecords:        &totalRecordsTwo,
				pageMax:             &pageMaxOne,
				questionnaireIDList: &[]int{},
			},
		},
		{
			description: "only targeting me user one",
			args: args{
				userID: userOne,
				params: openapi.GetQuestionnairesParams{
					OnlyTargetingMe: &constTrue,
				},
			},
		},
		{
			description: "only targeting me user five",
			args: args{
				userID: userFive,
				params: openapi.GetQuestionnairesParams{
					OnlyTargetingMe: &constTrue,
				},
			},
		},
		{
			description: "only targeting by me special target user",
			args: args{
				userID: specialTargetUser,
				params: openapi.GetQuestionnairesParams{
					OnlyTargetingMe: &constTrue,
				},
			},
			expect: expect{
				questionnaireIDList: &[]int{
					questionnairePosted4.QuestionnaireId,
				},
			},
		},
		{
			description: "only administrated by me user three",
			args: args{
				userID: userThree,
				params: openapi.GetQuestionnairesParams{
					OnlyAdministratedByMe: &constTrue,
				},
			},
		},
		{
			description: "only administrated by me userfive",
			args: args{
				userID: userFive,
				params: openapi.GetQuestionnairesParams{
					OnlyAdministratedByMe: &constTrue,
				},
			},
		},
		{
			description: "default list excludes my draft questionnaire",
			args: args{
				userID: draftAdminUser,
				params: openapi.GetQuestionnairesParams{},
			},
			expect: expect{
				questionnaireIDExcludes: &[]int{
					questionnaireDraftByUserOne.QuestionnaireId,
				},
			},
		},
		{
			description: "only administrated by me includes my draft questionnaire",
			args: args{
				userID: draftAdminUser,
				params: openapi.GetQuestionnairesParams{
					OnlyAdministratedByMe: &constTrue,
				},
			},
			expect: expect{
				questionnaireIDList: &[]int{
					questionnaireDraftByUserOne.QuestionnaireId,
				},
			},
		},
	}

	for _, testCase := range testCases {
		params := url.Values{}
		if testCase.args.params.Sort != nil {
			params.Add("sort", string(*testCase.args.params.Sort))
		}
		if testCase.args.params.Search != nil {
			params.Add("search", string(*testCase.args.params.Search))
		}
		if testCase.args.params.Page != nil {
			params.Add("page", fmt.Sprint(*testCase.args.params.Page))
		}
		if testCase.args.params.OnlyTargetingMe != nil {
			params.Add("onlyTargetingMe", fmt.Sprint(*testCase.args.params.OnlyTargetingMe))
		}
		if testCase.args.params.OnlyAdministratedByMe != nil {
			params.Add("onlyAdministratedByMe", fmt.Sprint(*testCase.args.params.OnlyAdministratedByMe))
		}
		if testCase.args.params.CountOnly != nil {
			params.Add("countOnly", fmt.Sprint(*testCase.args.params.CountOnly))
		}
		e = echo.New()
		req = httptest.NewRequest(http.MethodGet, "/questionnaires"+params.Encode(), nil)
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)

		questionnaireList, err := q.GetQuestionnaires(ctx, testCase.args.userID, testCase.args.params)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		if testCase.args.params.Sort != nil {
			switch *testCase.args.params.Sort {
			case "created_at":
				var preCreatedAt time.Time
				for _, questionnaire := range questionnaireList.Questionnaires {
					if !preCreatedAt.IsZero() {
						assertion.False(preCreatedAt.After(questionnaire.CreatedAt), testCase.description, "created_at")
					}
					preCreatedAt = questionnaire.CreatedAt
				}
			case "-created_at":
				var preCreatedAt time.Time
				for _, questionnaire := range questionnaireList.Questionnaires {
					if !preCreatedAt.IsZero() {
						assertion.False(preCreatedAt.Before(questionnaire.CreatedAt), testCase.description, "-created_at")
					}
					preCreatedAt = questionnaire.CreatedAt
				}
			case "title":
				var preTitle string
				for _, questionnaire := range questionnaireList.Questionnaires {
					if preTitle != "" {
						assertion.False(preTitle > questionnaire.Title, testCase.description, "title")
					}
					preTitle = questionnaire.Title
				}
			case "-title":
				var preTitle string
				for _, questionnaire := range questionnaireList.Questionnaires {
					if preTitle != "" {
						assertion.False(preTitle < questionnaire.Title, testCase.description, "-title")
					}
					preTitle = questionnaire.Title
				}
			case "modified_at":
				var preModifiedAt time.Time
				for _, questionnaire := range questionnaireList.Questionnaires {
					if !preModifiedAt.IsZero() {
						assertion.False(preModifiedAt.After(questionnaire.ModifiedAt), testCase.description, "modified_at")
					}
					preModifiedAt = questionnaire.ModifiedAt
				}
			case "-modified_at":
				var preModifiedAt time.Time
				for _, questionnaire := range questionnaireList.Questionnaires {
					if !preModifiedAt.IsZero() {
						assertion.False(preModifiedAt.Before(questionnaire.ModifiedAt), testCase.description, "-modified_at")
					}
					preModifiedAt = questionnaire.ModifiedAt
				}
			default:
				assertion.Fail("invalid sort parameter", *testCase.args.params.Sort, testCase.description)
			}
		}

		if testCase.expect.questionnaireIDList != nil {
			questionnaireIDList := []int{}
			for _, questionnairSummary := range questionnaireList.Questionnaires {
				questionnaireIDList = append(questionnaireIDList, questionnairSummary.QuestionnaireId)
			}
			sort.Slice(*testCase.expect.questionnaireIDList, func(i, j int) bool {
				return (*testCase.expect.questionnaireIDList)[i] < (*testCase.expect.questionnaireIDList)[j]
			})
			sort.Slice(questionnaireIDList, func(i, j int) bool { return questionnaireIDList[i] < questionnaireIDList[j] })
			assertion.Equal(*testCase.expect.questionnaireIDList, questionnaireIDList, testCase.description, "questionnaireIDList")
		}
		if testCase.expect.questionnaireIDContains != nil {
			questionnaireIDList := []int{}
			for _, questionnairSummary := range questionnaireList.Questionnaires {
				questionnaireIDList = append(questionnaireIDList, questionnairSummary.QuestionnaireId)
			}
			for _, questionnaireID := range *testCase.expect.questionnaireIDContains {
				assertion.Contains(questionnaireIDList, questionnaireID, testCase.description, "questionnaireIDContains")
			}
		}
		if testCase.expect.questionnaireIDExcludes != nil {
			questionnaireIDList := []int{}
			for _, questionnairSummary := range questionnaireList.Questionnaires {
				questionnaireIDList = append(questionnaireIDList, questionnairSummary.QuestionnaireId)
			}
			for _, questionnaireID := range *testCase.expect.questionnaireIDExcludes {
				assertion.NotContains(questionnaireIDList, questionnaireID, testCase.description, "questionnaireIDExcludes")
			}
		}
		if testCase.expect.totalRecords != nil {
			assertion.Equal(*testCase.expect.totalRecords, questionnaireList.TotalRecords, testCase.description, "totalRecords")
		}
		if testCase.expect.pageMax != nil {
			assertion.Equal(*testCase.expect.pageMax, questionnaireList.PageMax, testCase.description, "pageMax")
		}

		if testCase.args.params.OnlyTargetingMe != nil || testCase.args.params.OnlyAdministratedByMe != nil {
			for _, questionnaire := range questionnaireList.Questionnaires {
				e = echo.New()
				require.NoError(t, err)
				req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaire/%d", questionnaire.QuestionnaireId), nil)
				rec = httptest.NewRecorder()
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				ctx = e.NewContext(req, rec)

				questionnaireDetail, err := q.GetQuestionnaire(ctx, questionnaire.QuestionnaireId)
				require.NoError(t, err)

				if testCase.args.params.OnlyTargetingMe != nil {
					assertion.Contains(questionnaireDetail.Targets, testCase.args.userID, testCase.description, "OnlyTargetingMe")
				}
				if testCase.args.params.OnlyAdministratedByMe != nil {
					assertion.Contains(questionnaireDetail.Admins, testCase.args.userID, testCase.description, "OnlyAdministratedByMe")
				}
			}
		}
	}
}

func TestPostQuestionnaire(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		params openapi.PostQuestionnaireJSONRequestBody
	}
	type expect struct {
		isErr       bool
		err         error
		hasReminder *bool
	}
	type test struct {
		description string
		args
		expect
	}

	hasReminderTrue := true
	hasReminderFalse := false

	responseDueDateTimeMinus := time.Now().Add(-24 * time.Hour)
	responseDueDateTimeNearlyNowPast := time.Now().Add(-3 * time.Second)
	responseDueDateTimePlus := time.Now().Add(24 * time.Hour)

	invalidQuestionSettingsNumber := openapi.NewQuestion{
		Title:      "質問（数値）",
		IsRequired: true,
	}
	invalidQuestionSettingsNumberMaxValue := 0.5
	invalidQuestionSettingsNumberMinValue := 100.5
	err := invalidQuestionSettingsNumber.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{
		MaxValue:     &invalidQuestionSettingsNumberMaxValue,
		MinValue:     &invalidQuestionSettingsNumberMinValue,
		QuestionType: openapi.QuestionSettingsNumberQuestionTypeNumber,
	})
	require.NoError(t, err)
	invalidQeustionsettingsScale := openapi.NewQuestion{
		Title:      "質問（スケール）",
		IsRequired: true,
	}
	invalidQeustionsettingsScaleMaxLabel := "最大値"
	invalidQeustionsettingsScaleMinLabel := "最小値"
	err = invalidQeustionsettingsScale.FromQuestionSettingsScale(openapi.QuestionSettingsScale{
		MaxLabel:     &invalidQeustionsettingsScaleMaxLabel,
		MaxValue:     1,
		MinLabel:     &invalidQeustionsettingsScaleMinLabel,
		MinValue:     10,
		QuestionType: openapi.QuestionSettingsScaleQuestionTypeScale,
	})
	require.NoError(t, err)

	testCases := []test{
		{
			description: "valid",
			args: args{
				params: newSampleQuestionnaire(),
			},
		},
		{
			description: "valid response due date time",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimePlus,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				hasReminder: &hasReminderTrue,
			},
		},
		{
			description: "invalid response due date time",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimeMinus,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response due date time (slightly in the past)",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimeNearlyNowPast,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "no title",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "too long title",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               strings.Repeat("a", 1025),
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "response viewable by admins",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "admins",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "response viewable by respondents",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "respondents",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "response viewable by invalid",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "invalid",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "no admin",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    openapi.UsersAndGroups{},
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "invalid",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "duplicate answer not allowed",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: false,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "is anonymous",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              true,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "not published",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              false,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "not published with response due date time",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              false,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimePlus,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				hasReminder: &hasReminderFalse,
			},
		},
		{
			description: "invalid question settings number",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						invalidQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid question settings scale",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						invalidQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
			},
			expect: expect{
				isErr: true,
			},
		},
	}

	for _, testCase := range testCases {
		e := echo.New()
		body, err := json.Marshal(testCase.args.params)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		questionnaireDetail, err := q.PostQuestionnaire(ctx, testCase.args.params)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		sort.Slice(questionnaireDetail.Admin.Users, func(i, j int) bool { return questionnaireDetail.Admin.Users[i] < questionnaireDetail.Admin.Users[j] })
		sort.Slice(testCase.args.params.Admin.Users, func(i, j int) bool { return testCase.args.params.Admin.Users[i] < testCase.args.params.Admin.Users[j] })
		assertion.Equal(questionnaireDetail.Admin.Users, testCase.args.params.Admin.Users, testCase.description, "admin users not equal")
		sort.Slice(questionnaireDetail.Admin.Groups, func(i, j int) bool {
			return questionnaireDetail.Admin.Groups[i].String() < questionnaireDetail.Admin.Groups[j].String()
		})
		sort.Slice(testCase.args.params.Admin.Groups, func(i, j int) bool {
			return testCase.args.params.Admin.Groups[i].String() < testCase.args.params.Admin.Groups[j].String()
		})
		assertion.Equal(questionnaireDetail.Admin.Groups, testCase.args.params.Admin.Groups, testCase.description, "admin groups not equal")

		assertion.Equal(questionnaireDetail.Description, testCase.args.params.Description, "description not equal")
		assertion.Equal(questionnaireDetail.IsDuplicateAnswerAllowed, testCase.args.params.IsDuplicateAnswerAllowed, "is duplicate answer allowed not equal")
		assertion.Equal(questionnaireDetail.IsAnonymous, testCase.args.params.IsAnonymous, "is anonymous not equal")
		assertion.Equal(questionnaireDetail.IsPublished, testCase.args.params.IsPublished, "is published not equal")

		for _, question := range testCase.args.params.Questions {
			isMatch := false
			for _, questionDetail := range questionnaireDetail.Questions {
				b, err := question.MarshalJSON()
				require.NoError(t, err)
				var questionParsed map[string]interface{}
				err = json.Unmarshal([]byte(b), &questionParsed)
				require.NoError(t, err)

				b, err = questionDetail.MarshalJSON()
				require.NoError(t, err)
				var questionDetailParsed map[string]interface{}
				err = json.Unmarshal([]byte(b), &questionDetailParsed)
				require.NoError(t, err)

				if questionParsed["body"] == questionDetailParsed["body"] &&
					questionParsed["is_required"] == questionDetailParsed["is_required"] &&
					questionParsed["question_type"] == questionDetailParsed["question_type"] {
					isMatch = true
					break
				}
			}
			if !isMatch {
				assertion.Fail("question not found", testCase.description)
			}
		}

		if testCase.args.params.ResponseDueDateTime != nil {
			assertion.WithinDuration(testCase.args.params.ResponseDueDateTime.UTC().Truncate(time.Second), questionnaireDetail.ResponseDueDateTime.UTC(), time.Second, testCase.description, "response due date time not equal")
		} else {
			assertion.Nil(questionnaireDetail.ResponseDueDateTime, testCase.description, "response due date time not equal")
		}
		if testCase.args.params.ResponseViewableBy != "invalid" {
			assertion.Equal(testCase.args.params.ResponseViewableBy, questionnaireDetail.ResponseViewableBy, "response viewable by not equal")
		} else {
			assertion.Equal((openapi.ResShareType)("admins"), questionnaireDetail.ResponseViewableBy, "response viewable by not equal")
		}
		sort.Slice(questionnaireDetail.Target.Users, func(i, j int) bool { return questionnaireDetail.Target.Users[i] < questionnaireDetail.Target.Users[j] })
		sort.Slice(testCase.args.params.Target.Users, func(i, j int) bool {
			return testCase.args.params.Target.Users[i] < testCase.args.params.Target.Users[j]
		})
		assertion.Equal(testCase.args.params.Target.Users, questionnaireDetail.Target.Users, "target users not equal")
		sort.Slice(questionnaireDetail.Target.Groups, func(i, j int) bool {
			return questionnaireDetail.Target.Groups[i].String() < questionnaireDetail.Target.Groups[j].String()
		})
		sort.Slice(testCase.args.params.Target.Groups, func(i, j int) bool {
			return testCase.args.params.Target.Groups[i].String() < testCase.args.params.Target.Groups[j].String()
		})
		assertion.Equal(testCase.args.params.Target.Groups, questionnaireDetail.Target.Groups, "target groups not equal")

		assertion.Equal(testCase.args.params.Title, questionnaireDetail.Title, "title not equal")

		if testCase.expect.hasReminder != nil {
			remindStatus, err := re.CheckRemindStatus(questionnaireDetail.QuestionnaireId)
			assertion.NoError(err, testCase.description, "no error checking remind status")
			assertion.Equal(*testCase.expect.hasReminder, remindStatus, testCase.description, "reminder status")
		}
	}
}

func TestQuestionnairePublicationNotification(t *testing.T) {
	assertion := assert.New(t)

	post := func(t *testing.T, questionnaireController *Questionnaire, params openapi.PostQuestionnaireJSONRequestBody) openapi.QuestionnaireDetail {
		t.Helper()

		e := echo.New()
		body, err := json.Marshal(params)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		detail, err := questionnaireController.PostQuestionnaire(ctx, params)
		require.NoError(t, err)
		return detail
	}

	edit := func(t *testing.T, questionnaireController *Questionnaire, detail openapi.QuestionnaireDetail, params openapi.PostQuestionnaireJSONRequestBody) {
		t.Helper()

		editParams := postQuestionnaireParams2EditQuestionnaireParams(detail.QuestionnaireId, detail.Questions, params)
		e := echo.New()
		body, err := json.Marshal(editParams)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d", detail.QuestionnaireId), bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		err = questionnaireController.EditQuestionnaire(ctx, detail.QuestionnaireId, editParams)
		require.NoError(t, err)
	}

	t.Run("not published on create does not notify", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := sampleQuestionnaire
		params.IsPublished = false

		post(t, questionnaireController, params)

		assertion.Len(webhook.messages, 0)
	})

	t.Run("published on create notifies", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := sampleQuestionnaire
		params.IsPublished = true

		post(t, questionnaireController, params)

		assertion.Len(webhook.messages, 1)
	})

	t.Run("draft to published notifies", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := sampleQuestionnaire
		params.IsPublished = false
		detail := post(t, questionnaireController, params)

		params.IsPublished = true
		edit(t, questionnaireController, detail, params)

		assertion.Len(webhook.messages, 1)
	})

	t.Run("published to published edit does not notify", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := sampleQuestionnaire
		params.IsPublished = true
		detail := post(t, questionnaireController, params)
		webhook.messages = nil

		params.Description = "公開状態のまま編集"
		edit(t, questionnaireController, detail, params)

		assertion.Len(webhook.messages, 0)
	})

	t.Run("republish notifies each time", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := sampleQuestionnaire
		params.IsPublished = false
		detail := post(t, questionnaireController, params)

		params.IsPublished = true
		edit(t, questionnaireController, detail, params)
		params.IsPublished = false
		edit(t, questionnaireController, detail, params)
		params.IsPublished = true
		edit(t, questionnaireController, detail, params)

		assertion.Len(webhook.messages, 2)
	})
}

func TestGetQuestionnaire(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetailOrigin, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	type args struct {
		questionnaireID        int
		invalidQuestionnaireID bool
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "valid",
			args: args{
				questionnaireID: questionnaireDetailOrigin.QuestionnaireId,
			},
		},
		{
			description: "invalid questionnaire id",
			args: args{
				invalidQuestionnaireID: true,
			},
			expect: expect{
				isErr: true,
			},
		},
	}

	for _, testCase := range testCases {
		var questionnaireID int
		if testCase.args.invalidQuestionnaireID {
			questionnaireID = 10000
			valid := true
			for valid {
				ctx := context.Background()
				_, _, _, _, _, _, _, _, err := IQuestionnaire.GetQuestionnaireInfo(ctx, questionnaireID)
				if errors.Is(err, model.ErrRecordNotFound) {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting questionnaire info", err)
				} else {
					questionnaireID *= 10
				}
			}
		} else {
			questionnaireID = testCase.args.questionnaireID
		}
		e := echo.New()
		body, err := json.Marshal(questionnaire)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaire/%d", questionnaireID), bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		questionnaireDetail, err := q.GetQuestionnaire(ctx, questionnaireID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		assertion.Equal(questionnaireDetailOrigin, questionnaireDetail, testCase.description, "questionnaireDetail")
	}
}

func TestGetQuestionnaireRespondentsWithAnonymous(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := sampleQuestionnaire
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaireAnonymous := sampleQuestionnaire
	questionnaireAnonymous.IsAnonymous = true
	body, err = json.Marshal(questionnaireAnonymous)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnaireAnonymousDetail, err := q.PostQuestionnaire(ctx, questionnaireAnonymous)
	require.NoError(t, err)

	AddQuestionID2SampleResponseMutex.Lock()
	defer AddQuestionID2SampleResponseMutex.Unlock()
	AddQuestionID2SampleResponse(questionnaireDetail.QuestionnaireId)
	newResponse := sampleResponse
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaire/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	_, err = q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	AddQuestionID2SampleResponse(questionnaireAnonymousDetail.QuestionnaireId)
	newResponse = sampleResponse
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaire/%d/responses", questionnaireAnonymousDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	_, err = q.PostQuestionnaireResponse(ctx, questionnaireAnonymousDetail.QuestionnaireId, newResponse, userTwo)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaire/%d", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	questionnaireDetail, err = q.GetQuestionnaire(ctx, questionnaireDetail.QuestionnaireId)
	require.NoError(t, err)
	assertion.Equal([]string{userOne}, questionnaireDetail.Respondents, "non-anonymous questionnaire respondents")

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaire/%d", questionnaireAnonymousDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	questionnaireAnonymousDetail, err = q.GetQuestionnaire(ctx, questionnaireAnonymousDetail.QuestionnaireId)
	require.NoError(t, err)
	assertion.NotNil(questionnaireAnonymousDetail.Respondents, "anonymous questionnaire respondents should be an empty array")
	assertion.Empty(questionnaireAnonymousDetail.Respondents, "anonymous questionnaire respondents")
	body, err = json.Marshal(questionnaireAnonymousDetail)
	require.NoError(t, err)
	assertion.Contains(string(body), `"respondents":[]`, "anonymous questionnaire respondents JSON")
}

func TestGetQuestionnaireRespondentCountAndResponseCount(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)
	e := echo.New()

	postQuestionnaire := func(isAnonymous bool) openapi.QuestionnaireDetail {
		params := newSampleQuestionnaire()
		params.IsAnonymous = isAnonymous
		body, err := json.Marshal(params)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		detail, err := q.PostQuestionnaire(e.NewContext(req, rec), params)
		require.NoError(t, err)
		return detail
	}

	publicDetail := postQuestionnaire(false)
	anonDetail := postQuestionnaire(true)
	emptyDetail := postQuestionnaire(false)

	// Submit responses while holding the mutex: AddQuestionID2SampleResponse
	// mutates the package-level sampleResponse fixture.
	AddQuestionID2SampleResponseMutex.Lock()
	defer AddQuestionID2SampleResponseMutex.Unlock()

	postResponse := func(questionnaireID int, user string, isDraft bool) {
		AddQuestionID2SampleResponse(questionnaireID)
		resp := sampleResponse
		resp.IsDraft = isDraft
		body, err := json.Marshal(resp)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaire/%d/responses", questionnaireID), bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		_, err = q.PostQuestionnaireResponse(e.NewContext(req, rec), questionnaireID, resp, user)
		require.NoError(t, err)
	}

	// userOne submits twice (duplicate allowed), userTwo submits once,
	// userThree leaves only a draft -- drafts must NOT be counted.
	for _, qid := range []int{publicDetail.QuestionnaireId, anonDetail.QuestionnaireId} {
		postResponse(qid, userOne, false)
		postResponse(qid, userOne, false)
		postResponse(qid, userTwo, false)
		postResponse(qid, userThree, true)
	}

	getDetail := func(questionnaireID int) openapi.QuestionnaireDetail {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaire/%d", questionnaireID), nil)
		rec := httptest.NewRecorder()
		d, err := q.GetQuestionnaire(e.NewContext(req, rec), questionnaireID)
		require.NoError(t, err)
		return d
	}

	pub := getDetail(publicDetail.QuestionnaireId)
	if assertion.NotNil(pub.RespondentCount, "public RespondentCount must be set") {
		assertion.Equal(2, *pub.RespondentCount, "public respondent_count (unique submitters; drafts excluded)")
	}
	if assertion.NotNil(pub.ResponseCount, "public ResponseCount must be set") {
		assertion.Equal(3, *pub.ResponseCount, "public response_count (total submitted; drafts excluded)")
	}

	anon := getDetail(anonDetail.QuestionnaireId)
	assertion.Empty(anon.Respondents, "anonymous Respondents must stay empty")
	if assertion.NotNil(anon.RespondentCount, "anonymous RespondentCount must be set") {
		assertion.Equal(2, *anon.RespondentCount, "anonymous respondent_count reflects real unique submitters")
	}
	if assertion.NotNil(anon.ResponseCount, "anonymous ResponseCount must be set") {
		assertion.Equal(3, *anon.ResponseCount, "anonymous response_count reflects real total submissions")
	}

	empty := getDetail(emptyDetail.QuestionnaireId)
	if assertion.NotNil(empty.RespondentCount, "no-response RespondentCount must be set") {
		assertion.Equal(0, *empty.RespondentCount, "no-response respondent_count is 0")
	}
	if assertion.NotNil(empty.ResponseCount, "no-response ResponseCount must be set") {
		assertion.Equal(0, *empty.ResponseCount, "no-response response_count is 0")
	}
}

func TestEditQuestionnaire(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		isAnonymousToNotAnonymous bool
		invalidQuestionnaireID    bool
		invalidQuestionID         bool
		params                    openapi.PostQuestionnaireJSONRequestBody
		isNewQuestion             []bool
	}
	type expect struct {
		isErr       bool
		err         error
		hasReminder *bool
	}
	type test struct {
		description string
		args
		expect
	}

	hasReminderTrue := true
	hasReminderFalse := false

	responseDueDateTimeMinus := time.Now().Add(-24 * time.Hour)
	responseDueDateTimePlus := time.Now().Add(24 * time.Hour)

	invalidQuestionSettingsNumber := openapi.NewQuestion{
		Title:      "質問（数値）",
		IsRequired: true,
	}
	invalidQuestionSettingsNumberMaxValue := 0.5
	invalidQuestionSettingsNumberMinValue := 100.5
	err := invalidQuestionSettingsNumber.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{
		MaxValue:     &invalidQuestionSettingsNumberMaxValue,
		MinValue:     &invalidQuestionSettingsNumberMinValue,
		QuestionType: openapi.QuestionSettingsNumberQuestionTypeNumber,
	})
	require.NoError(t, err)
	invalidQeustionsettingsScale := openapi.NewQuestion{
		Title:      "質問（スケール）",
		IsRequired: true,
	}
	invalidQeustionsettingsScaleMaxLabel := "最大値"
	invalidQeustionsettingsScaleMinLabel := "最小値"
	err = invalidQeustionsettingsScale.FromQuestionSettingsScale(openapi.QuestionSettingsScale{
		MaxLabel:     &invalidQeustionsettingsScaleMaxLabel,
		MaxValue:     1,
		MinLabel:     &invalidQeustionsettingsScaleMinLabel,
		MinValue:     10,
		QuestionType: openapi.QuestionSettingsScaleQuestionTypeScale,
	})
	require.NoError(t, err)

	testCases := []test{
		{
			description: "valid",
			args: args{
				params:        newSampleQuestionnaire(),
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "valid new question",
			args: args{
				params:        newSampleQuestionnaire(),
				isNewQuestion: []bool{true, true, true, true, true, true},
			},
		},
		{
			description: "valid some new question",
			args: args{
				params:        newSampleQuestionnaire(),
				isNewQuestion: []bool{true, false, true, false, true, false},
			},
		},
		{
			description: "valid no question",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions:                []openapi.NewQuestion{},
					ResponseDueDateTime:      nil,
					ResponseViewableBy:       "anyone",
					Target:                   sampleTarget,
					Title:                    "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
		{
			description: "valid response due date time",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimePlus,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				hasReminder: &hasReminderTrue,
			},
		},
		{
			description: "invalid question id",
			args: args{
				invalidQuestionID: true,
				params:            newSampleQuestionnaire(),
				isNewQuestion:     []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid anonymous to not anonymous",
			args: args{
				isAnonymousToNotAnonymous: true,
				params:                    newSampleQuestionnaire(),
				isNewQuestion:             []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response due date time",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimeMinus,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "no title",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "too long title",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               strings.Repeat("a", 1025),
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "response viewable by admins",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "admins",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "response viewable by respondents",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "respondents",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "response viewable by invalid",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "invalid",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "no admin",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    openapi.UsersAndGroups{},
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "invalid",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "duplicate answer not allowed",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: false,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "is anonymous",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              true,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "not published",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              false,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
		},
		{
			description: "not published with response due date time",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              false,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: &responseDueDateTimePlus,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				hasReminder: &hasReminderFalse,
			},
		},
		{
			description: "invalid question settings number",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						invalidQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						sampleQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid question settings scale",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions: []openapi.NewQuestion{
						sampleQuestionSettingsText,
						sampleQuestionSettingsTextLong,
						sampleQuestionSettingsNumber,
						sampleQuestionSettingsSingleChoice,
						sampleQuestionSettingsMultipleChoice,
						invalidQeustionsettingsScale,
					},
					ResponseDueDateTime: nil,
					ResponseViewableBy:  "anyone",
					Target:              sampleTarget,
					Title:               "第1回集会らん☆ぷろ募集アンケート",
				},
				isNewQuestion: []bool{false, false, false, false, false, false},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "delete questions",
			args: args{
				params: openapi.PostQuestionnaireJSONRequestBody{
					Admin:                    sampleAdmin,
					Description:              "第1回集会らん☆ぷろ参加者募集",
					IsDuplicateAnswerAllowed: true,
					IsAnonymous:              false,
					IsPublished:              true,
					Questions:                []openapi.NewQuestion{},
					ResponseDueDateTime:      nil,
					ResponseViewableBy:       "anyone",
					Target:                   sampleTarget,
					Title:                    "第1回集会らん☆ぷろ募集アンケート",
				},
			},
		},
	}

	for _, testCase := range testCases {
		questionnaire := newSampleQuestionnaire()
		if testCase.args.isAnonymousToNotAnonymous {
			questionnaire.IsAnonymous = true
		}
		e := echo.New()
		body, err := json.Marshal(questionnaire)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
		require.NoError(t, err)

		var oldQuestionIDs, deletedQuestionIDs []int
		for i, isNewQuestion := range testCase.args.isNewQuestion {
			if !isNewQuestion {
				oldQuestionIDs = append(oldQuestionIDs, *questionnaireDetail.Questions[i].QuestionId)
			} else {
				deletedQuestionIDs = append(deletedQuestionIDs, *questionnaireDetail.Questions[i].QuestionId)
			}
		}

		var questionnaireID int
		if testCase.args.invalidQuestionnaireID {
			questionnaireID = 10000
			valid := true
			for valid {
				ctx := context.Background()
				_, _, _, _, _, _, _, _, err := IQuestionnaire.GetQuestionnaireInfo(ctx, questionnaireID)
				if errors.Is(err, model.ErrRecordNotFound) {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting questionnaire info")
				} else {
					questionnaireID *= 10
				}
			}
		} else {
			questionnaireID = questionnaireDetail.QuestionnaireId
		}

		var questions []openapi.Question
		for i, newQuestion := range testCase.args.params.Questions {
			if testCase.args.isNewQuestion[i] {
				question, err := newQuestion2Question(nil, nil, newQuestion)
				require.NoError(t, err)
				questions = append(questions, question)
			} else {
				questionID := *questionnaireDetail.Questions[i].QuestionId
				if testCase.args.invalidQuestionID {
					questionID = 10000
					valid := true
					for valid {
						ctx := context.Background()
						valid, err = IQuestion.CheckQuestionNum(ctx, questionnaireID, questionID)
						require.NoError(t, err)
						if valid {
							questionID *= 10
						}
					}
				}
				question, err := newQuestion2Question(&questionID, questionnaireDetail.Questions[i].CreatedAt, newQuestion)
				require.NoError(t, err)
				questions = append(questions, question)
			}
		}
		params := postQuestionnaireParams2EditQuestionnaireParams(questionnaireDetail.QuestionnaireId, questions, testCase.args.params)

		e = echo.New()
		body, err = json.Marshal(params)
		require.NoError(t, err)
		req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaire/%d", questionnaireID), bytes.NewReader(body))
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		err = q.EditQuestionnaire(ctx, questionnaireID, params)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		questionnaireDetailEdited, err := q.GetQuestionnaire(ctx, questionnaireID)
		require.NoError(t, err)

		assertion.Equal(questionnaireDetail.QuestionnaireId, questionnaireDetailEdited.QuestionnaireId, testCase.description, "questionnaireId")

		for _, oldQuestionID := range oldQuestionIDs {
			exist := false
			for _, question := range questionnaireDetailEdited.Questions {
				if *question.QuestionId == oldQuestionID {
					exist = true
					break
				}
			}
			assertion.True(exist, testCase.description, "question was incorrectly deleted")
		}
		for _, dedeletedQuestionID := range deletedQuestionIDs {
			for _, question := range questionnaireDetailEdited.Questions {
				if *question.QuestionId == dedeletedQuestionID {
					assertion.Fail("question was not correctly deleted")
				}
			}
		}

		e = echo.New()
		body, err = json.Marshal(questionnaire)
		require.NoError(t, err)
		req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		questionnaireDetailExpected, err := q.PostQuestionnaire(ctx, testCase.args.params)
		require.NoError(t, err)

		questionnaireDetailExpected.QuestionnaireId = questionnaireDetailEdited.QuestionnaireId
		questionnaireDetailExpected.CreatedAt = questionnaireDetailEdited.CreatedAt
		questionnaireDetailExpected.ModifiedAt = questionnaireDetailEdited.ModifiedAt

		assertion.Equal(len(questionnaireDetailExpected.Questions), len(questionnaireDetailEdited.Questions), testCase.description, "question length")
		for i := range questionnaireDetailExpected.Questions {
			questionnaireDetailExpected.Questions[i].QuestionId = questionnaireDetailEdited.Questions[i].QuestionId
			questionnaireDetailExpected.Questions[i].CreatedAt = questionnaireDetailEdited.Questions[i].CreatedAt
		}
		assertion.Equal(questionnaireDetailExpected, questionnaireDetailEdited, testCase.description, "questionnaireDetail")

		if testCase.expect.hasReminder != nil {
			remindStatus, err := re.CheckRemindStatus(questionnaireDetail.QuestionnaireId)
			assertion.NoError(err, testCase.description, "no error checking remind status")
			assertion.Equal(*testCase.expect.hasReminder, remindStatus, testCase.description, "reminder status")
		}
	}
}

func TestDeleteQuestionnaire(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		invalidQuestionnaireID bool
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "valid",
			args: args{
				invalidQuestionnaireID: false,
			},
		},
		{
			description: "invalid",
			args: args{
				invalidQuestionnaireID: true,
			},
			expect: expect{
				isErr: true,
			},
		},
	}

	for _, testCase := range testCases {
		var questionnaireID int
		if !testCase.args.invalidQuestionnaireID {
			questionnaire := newSampleQuestionnaire()
			e := echo.New()
			body, err := json.Marshal(questionnaire)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			ctx := e.NewContext(req, rec)
			questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
			require.NoError(t, err)
			questionnaireID = questionnaireDetail.QuestionnaireId
		} else {
			questionnaireID = 10000
			valid := true
			for valid {
				c := context.Background()
				_, _, _, _, _, _, _, _, err := IQuestionnaire.GetQuestionnaireInfo(c, questionnaireID)
				if errors.Is(err, model.ErrRecordNotFound) {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting questionnaire info")
				} else {
					questionnaireID *= 10
				}
			}
		}

		e := echo.New()
		req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/questionnaires/%d", questionnaireID), nil)
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		err := q.DeleteQuestionnaire(ctx, questionnaireID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}

		c := context.Background()
		_, _, _, _, _, _, _, _, err = IQuestionnaire.GetQuestionnaireInfo(c, questionnaireID)

		if err == nil {
			assertion.Fail("questionnaire not deleted")
		} else if !errors.Is(err, model.ErrRecordNotFound) {
			assertion.Fail("unexpected error during getting questionnaire info")
		}
	}
}

func TestDeleteQuestionnaireWithResponses(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	AddQuestionID2SampleResponseMutex.Lock()
	AddQuestionID2SampleResponse(questionnaireDetail.QuestionnaireId)
	newResponse := sampleResponse
	AddQuestionID2SampleResponseMutex.Unlock()

	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	_, err = q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/questionnaires/%d", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)

	err = q.DeleteQuestionnaire(ctx, questionnaireDetail.QuestionnaireId)
	assertion.NoError(err)
}

func TestCloseQuestionnaire(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		invalidQuestionnaireID bool
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}

	testCases := []test{
		{
			description: "valid",
			args: args{
				invalidQuestionnaireID: false,
			},
		},
		{
			description: "invalid questionnaire ID",
			args: args{
				invalidQuestionnaireID: true,
			},
			expect: expect{
				isErr: true,
			},
		},
	}

	for _, testCase := range testCases {
		var questionnaireID int
		if !testCase.args.invalidQuestionnaireID {
			questionnaire := sampleQuestionnaire
			e := echo.New()
			body, err := json.Marshal(questionnaire)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			ctx := e.NewContext(req, rec)
			questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
			require.NoError(t, err)
			questionnaireID = questionnaireDetail.QuestionnaireId
		} else {
			questionnaireID = 10000
			valid := true
			for valid {
				c := context.Background()
				_, _, _, _, _, _, _, _, err := IQuestionnaire.GetQuestionnaireInfo(c, questionnaireID)
				if errors.Is(err, model.ErrRecordNotFound) {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting questionnaire info")
				} else {
					questionnaireID *= 10
				}
			}
		}

		before := time.Now()

		e := echo.New()
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/close", questionnaireID), nil)
		rec := httptest.NewRecorder()
		ctx := e.NewContext(req, rec)
		err := q.CloseQuestionnaire(ctx, questionnaireID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		c := context.Background()
		limit, err := IQuestionnaire.GetQuestionnaireLimit(c, questionnaireID)
		require.NoError(t, err, testCase.description, "get limit after close")
		assertion.True(limit.Valid, testCase.description, "limit should be set")
		assertion.WithinDuration(before, limit.Time, 3*time.Second, testCase.description, "limit should be close to now")
	}
}

func TestEditQuestionnairePublishWebhookLockAndRepublish(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	mockWebhook := mock_traq.NewMockIWebhook(ctrl)
	qWithHook := NewQuestionnaire(
		IQuestionnaire, ITarget, ITargetGroup, ITargetUser,
		IAdministrator, IAdministratorGroup, IAdministratorUser,
		IQuestion, IOption, IScaleLabel, IValidation, ITransaction,
		IRespondent, mockWebhook, nil, r, re,
	)

	e := echo.New()
	draft := newSampleQuestionnaire()
	draft.IsPublished = false
	body, err := json.Marshal(draft)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	detail, err := qWithHook.PostQuestionnaire(e.NewContext(req, httptest.NewRecorder()), draft)
	require.NoError(t, err)

	makeEditBody := func(published bool) openapi.EditQuestionnaireJSONRequestBody {
		return openapi.EditQuestionnaireJSONRequestBody{
			Title:                    draft.Title,
			Description:              draft.Description,
			ResponseDueDateTime:      draft.ResponseDueDateTime,
			ResponseViewableBy:       draft.ResponseViewableBy,
			IsPublished:              published,
			IsAnonymous:              draft.IsAnonymous,
			IsDuplicateAnswerAllowed: draft.IsDuplicateAnswerAllowed,
			Target:                   &openapi.UsersAndGroups{Users: draft.Target.Users, Groups: draft.Target.Groups},
			Admin:                    &openapi.UsersAndGroups{Users: draft.Admin.Users, Groups: draft.Admin.Groups},
			Questions:                detail.Questions,
		}
	}

	mockWebhook.EXPECT().PostMessage(gomock.Any()).Return(nil).Times(1)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			editParams := makeEditBody(true)
			b, marshalErr := json.Marshal(editParams)
			if marshalErr != nil {
				errs <- marshalErr
				return
			}
			r := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d", detail.QuestionnaireId), bytes.NewReader(b))
			r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			errs <- qWithHook.EditQuestionnaire(e.NewContext(r, httptest.NewRecorder()), detail.QuestionnaireId, editParams)
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for editErr := range errs {
		require.NoError(t, editErr)
	}

	revertParams := makeEditBody(false)
	b, err := json.Marshal(revertParams)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d", detail.QuestionnaireId), bytes.NewReader(b))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	require.NoError(t, qWithHook.EditQuestionnaire(e.NewContext(req, httptest.NewRecorder()), detail.QuestionnaireId, revertParams))

	mockWebhook.EXPECT().PostMessage(gomock.Any()).Return(nil).Times(1)
	republishParams := makeEditBody(true)
	b, err = json.Marshal(republishParams)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d", detail.QuestionnaireId), bytes.NewReader(b))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	require.NoError(t, qWithHook.EditQuestionnaire(e.NewContext(req, httptest.NewRecorder()), detail.QuestionnaireId, republishParams))
}

func TestDeleteQuestionnaireWithEmptyDraft(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	emptyDraft := openapi.PostQuestionnaireResponseJSONRequestBody{
		Body:    []openapi.NewResponseBody{},
		IsDraft: true,
	}
	body, err = json.Marshal(emptyDraft)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	_, err = q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, emptyDraft, userOne)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/questionnaires/%d", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)

	err = q.DeleteQuestionnaire(ctx, questionnaireDetail.QuestionnaireId)
	assertion.NoError(err)
}

func TestGetQuestionnaireMyRemindStatus(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	testCases := []struct {
		description string
		userID      string
		expected    bool
	}{
		{
			description: "target user returns true by default",
			userID:      userThree,
			expected:    true,
		},
		{
			description: "non target user returns false",
			userID:      userOne,
			expected:    false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.description, func(*testing.T) {
			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaires/%d/myRemindStatus", questionnaireDetail.QuestionnaireId), nil)
			rec := httptest.NewRecorder()
			ctx := e.NewContext(req, rec)

			status, err := q.GetQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, testCase.userID)
			assertion.NoError(err, testCase.description, "no error")
			assertion.Equal(testCase.expected, status, testCase.description, "status")
		})
	}
}

func TestEditQuestionnaireMyRemindStatus(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d/myRemindStatus", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	err = q.EditQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userOne, true)
	require.NoError(t, err)

	status, err := q.GetQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userOne)
	require.NoError(t, err)
	assertion.True(status, "non target user can opt in")

	err = q.EditQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userThree, false)
	require.NoError(t, err)

	status, err = q.GetQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userThree)
	require.NoError(t, err)
	assertion.False(status, "target user can opt out via override")
}

func TestEditQuestionnaireMyRemindStatusPersistsExplicitSubscriptionAfterTargetRemoval(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	questionnaire.Target = openapi.UsersAndGroups{
		Users:  []string{userThree, userFour},
		Groups: []uuid.UUID{},
	}

	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d/myRemindStatus", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	err = q.EditQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userThree, true)
	require.NoError(t, err)

	editParams := postQuestionnaireParams2EditQuestionnaireParams(questionnaireDetail.QuestionnaireId, questionnaireDetail.Questions, questionnaire)
	editParams.Target = &openapi.UsersAndGroups{
		Users:  []string{},
		Groups: []uuid.UUID{},
	}

	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/questionnaires/%d", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	err = q.EditQuestionnaire(ctx, questionnaireDetail.QuestionnaireId, editParams)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaires/%d/myRemindStatus", questionnaireDetail.QuestionnaireId), nil)
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	status, err := q.GetQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userThree)
	require.NoError(t, err)
	assertion.True(status, "explicitly opted-in user remains a reminder target after target removal")

	status, err = q.GetQuestionnaireMyRemindStatus(ctx, questionnaireDetail.QuestionnaireId, userFour)
	require.NoError(t, err)
	assertion.False(status, "removed target without an explicit reminder subscription is not reminded")
}

func TestGetQuestionnaireResponses(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	questionnaire := newSampleQuestionnaire()
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	AddQuestionID2SampleResponseMutex.Lock()

	AddQuestionID2SampleResponse(questionnaireDetail.QuestionnaireId)

	newResponse := sampleResponse
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response00, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	newResponse = sampleResponse
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response01, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	newResponse = sampleResponse
	newResponse.IsDraft = true
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response02, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	newResponse = sampleResponse
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	responseUserTwo, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userTwo)
	require.NoError(t, err)

	newResponse = sampleResponse
	newResponse.IsDraft = true
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response03, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userTwo)
	require.NoError(t, err)

	questionnaireAnonymous := newSampleQuestionnaire()
	questionnaireAnonymous.IsAnonymous = true
	e = echo.New()
	body, err = json.Marshal(questionnaireAnonymous)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnaireAnonymousDetail, err := q.PostQuestionnaire(ctx, questionnaireAnonymous)
	require.NoError(t, err)

	AddQuestionID2SampleResponse(questionnaireAnonymousDetail.QuestionnaireId)

	newResponse = sampleResponse
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireAnonymousDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response10, err := q.PostQuestionnaireResponse(ctx, questionnaireAnonymousDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	newResponse = sampleResponse
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireAnonymousDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response11, err := q.PostQuestionnaireResponse(ctx, questionnaireAnonymousDetail.QuestionnaireId, newResponse, userTwo)
	require.NoError(t, err)

	AddQuestionID2SampleResponseMutex.Unlock()

	type args struct {
		isAnonymousQuestionnaire bool
		userID                   string
		questionnaireID          int
		params                   openapi.GetQuestionnaireResponsesParams
	}
	type expect struct {
		isErr          bool
		err            error
		responseIDList *[]int
	}
	type test struct {
		description string
		args
		expect
	}

	sortInvalid := (openapi.ResponseSortInQuery)("abcde")
	sortTraqID := (openapi.ResponseSortInQuery)("traqid")
	sortTraqIDDesc := (openapi.ResponseSortInQuery)("-traqid")
	sortSubmittedAt := (openapi.ResponseSortInQuery)("submitted_at")
	sortSubmittedAtDesc := (openapi.ResponseSortInQuery)("-submitted_at")
	sortModifiedAt := (openapi.ResponseSortInQuery)("modified_at")
	sortModifiedAtDesc := (openapi.ResponseSortInQuery)("-modified_at")
	constFalse := false
	constTrue := true

	testCases := []test{
		{
			description: "valid returns all responses by default",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params:          openapi.GetQuestionnaireResponsesParams{},
			},
			expect: expect{
				responseIDList: &[]int{
					response00.ResponseId,
					response01.ResponseId,
					responseUserTwo.ResponseId,
				},
			},
		},
		{
			description: "invalid param sort",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortInvalid,
				},
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "sort submitted_at",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortSubmittedAt,
				},
			},
		},
		{
			description: "sort -submitted_at",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortSubmittedAtDesc,
				},
			},
		},
		{
			description: "sort traqid",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortTraqID,
				},
			},
		},
		{
			description: "sort -traqid",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortTraqIDDesc,
				},
			},
		},
		{
			description: "sort modified_at",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortModifiedAt,
				},
			},
		},
		{
			description: "sort -modified_at",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					Sort: &sortModifiedAtDesc,
				},
			},
		},
		{
			description: "only my response",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					OnlyMyResponse: &constTrue,
				},
			},
			expect: expect{
				responseIDList: &[]int{
					response00.ResponseId,
					response01.ResponseId,
					response02.ResponseId,
				},
			},
		},
		{
			description: "only my response no response",
			args: args{
				userID:          userThree,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					OnlyMyResponse: &constTrue,
				},
			},
			expect: expect{
				responseIDList: &[]int{},
			},
		},
		{
			description: "administrator draft response list returns only my draft responses",
			args: args{
				userID:          userOne,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					OnlyMyResponse: &constFalse,
					IsDraft:        &constTrue,
				},
			},
			expect: expect{
				responseIDList: &[]int{
					response02.ResponseId,
				},
			},
		},
		{
			description: "non administrator draft response list returns only my draft responses",
			args: args{
				userID:          userTwo,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					OnlyMyResponse: &constFalse,
					IsDraft:        &constTrue,
				},
			},
			expect: expect{
				responseIDList: &[]int{
					response03.ResponseId,
				},
			},
		},
		{
			description: "non administrator default response list excludes draft responses",
			args: args{
				userID:          userTwo,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params:          openapi.GetQuestionnaireResponsesParams{},
			},
			expect: expect{
				responseIDList: &[]int{
					response00.ResponseId,
					response01.ResponseId,
					responseUserTwo.ResponseId,
				},
			},
		},
		{
			description: "non administrator can still view only my draft responses",
			args: args{
				userID:          userTwo,
				questionnaireID: questionnaireDetail.QuestionnaireId,
				params: openapi.GetQuestionnaireResponsesParams{
					OnlyMyResponse: &constTrue,
					IsDraft:        &constTrue,
				},
			},
			expect: expect{
				responseIDList: &[]int{
					response03.ResponseId,
				},
			},
		},
		{
			description: "anonymous questionnaire returns all responses by default",
			args: args{
				isAnonymousQuestionnaire: true,
				userID:                   userOne,
				questionnaireID:          questionnaireAnonymousDetail.QuestionnaireId,
				params:                   openapi.GetQuestionnaireResponsesParams{},
			},
			expect: expect{
				responseIDList: &[]int{
					response10.ResponseId,
					response11.ResponseId,
				},
			},
		},
	}

	for _, testCase := range testCases {
		params := url.Values{}
		if testCase.args.params.Sort != nil {
			params.Add("sort", string(*testCase.args.params.Sort))
		}
		if testCase.args.params.OnlyMyResponse != nil {
			params.Add("onlyMyResponse", fmt.Sprint(*testCase.args.params.OnlyMyResponse))
		}
		e = echo.New()
		req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/questionnaires/%d/responses", testCase.args.questionnaireID)+params.Encode(), nil)
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)

		responseList, err := q.GetQuestionnaireResponses(ctx, testCase.args.questionnaireID, testCase.args.params, testCase.args.userID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		if testCase.args.params.Sort != nil {
			switch *testCase.args.params.Sort {
			case "submitted_at":
				var preCreatedAt time.Time
				for _, response := range responseList {
					if !preCreatedAt.IsZero() {
						assertion.False(preCreatedAt.After(response.SubmittedAt), testCase.description, "submitted_at")
					}
					preCreatedAt = response.SubmittedAt
				}
			case "-submitted_at":
				var preCreatedAt time.Time
				for _, response := range responseList {
					if !preCreatedAt.IsZero() {
						assertion.False(preCreatedAt.Before(response.SubmittedAt), testCase.description, "-submitted_at")
					}
					preCreatedAt = response.SubmittedAt
				}
			case "traqid":
				var preTraqID string
				for _, response := range responseList {
					if preTraqID != "" {
						assertion.False(preTraqID > *response.Respondent, testCase.description, "traqid")
					}
					preTraqID = *response.Respondent
				}
			case "-traqid":
				var preTraqID string
				for _, response := range responseList {
					if preTraqID != "" {
						assertion.False(preTraqID < *response.Respondent, testCase.description, "-traqid")
					}
					preTraqID = *response.Respondent
				}
			case "modified_at":
				var preModifiedAt time.Time
				for _, response := range responseList {
					if !preModifiedAt.IsZero() {
						assertion.False(preModifiedAt.After(response.ModifiedAt), testCase.description, "modified_at")
					}
					preModifiedAt = response.ModifiedAt
				}
			case "-modified_at":
				var preModifiedAt time.Time
				for _, response := range responseList {
					if !preModifiedAt.IsZero() {
						assertion.False(preModifiedAt.Before(response.ModifiedAt), testCase.description, "-modified_at")
					}
					preModifiedAt = response.ModifiedAt
				}
			default:
				assertion.Fail("invalid sort parameter", testCase.description)
			}
		}

		if testCase.expect.responseIDList != nil {
			responseIDList := []int{}
			for _, response := range responseList {
				responseIDList = append(responseIDList, response.ResponseId)
			}
			sort.Slice(*testCase.expect.responseIDList, func(i, j int) bool {
				return (*testCase.expect.responseIDList)[i] < (*testCase.expect.responseIDList)[j]
			})
			sort.Slice(responseIDList, func(i, j int) bool { return responseIDList[i] < responseIDList[j] })
			assertion.Equal(*testCase.expect.responseIDList, responseIDList, testCase.description, "responseIDList")
		}

		if testCase.args.params.OnlyMyResponse != nil && *testCase.args.params.OnlyMyResponse {
			for _, response := range responseList {
				assertion.Equal(*response.Respondent, testCase.args.userID, testCase.description, "OnlyMyResponse")
			}
		}

		if testCase.args.isAnonymousQuestionnaire {
			for _, response := range responseList {
				assertion.Nil(response.Respondent, testCase.description, "anonymous questionnaire with respondent")
			}
		} else {
			for _, response := range responseList {
				assertion.NotEqual(response.Respondent, nil, testCase.description, "not anonymous questionnaire with no respondent")
			}
		}
	}
}

func TestPostQuestionnaireResponse(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	responseDueDateTimePlus := time.Now().Add(24 * time.Hour)

	questionnaire := newSampleQuestionnaire()
	questionnaire.ResponseDueDateTime = &responseDueDateTimePlus
	e := echo.New()
	body, err := json.Marshal(questionnaire)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	questionnaireDetail, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.ResponseDueDateTime = &responseDueDateTimePlus
	questionnaire.IsAnonymous = true
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnaireDetailAnonymous, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	questionnaire.ResponseDueDateTime = &responseDueDateTimePlus
	questionnaire.IsDuplicateAnswerAllowed = false
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnaireDetailNoMultipleResponse, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	questionnaire = newSampleQuestionnaire()
	e = echo.New()
	body, err = json.Marshal(questionnaire)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	questionnaireDetailNoDue, err := q.PostQuestionnaire(ctx, questionnaire)
	require.NoError(t, err)

	type args struct {
		invalidQuestionnaireID bool
		questionnaireDetail    openapi.QuestionnaireDetail
		isNoMultipleResponse   bool
		isAnonymous            bool
		params                 openapi.PostQuestionnaireResponseJSONRequestBody
		userID                 string
		isTimeAfterDue         bool
	}
	type expect struct {
		isErr bool
		err   error
	}
	type test struct {
		description string
		args
		expect
	}

	invalidResponseBodyText := openapi.NewResponseBody{}
	invalidResponseBodyText.QuestionId = *questionnaireDetail.Questions[0].QuestionId
	err = invalidResponseBodyText.FromResponseBodyText(openapi.ResponseBodyText{
		Answer:       "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		QuestionType: "Text",
	})
	require.NoError(t, err)
	invalidResponseBodyTextLong := openapi.NewResponseBody{}
	invalidResponseBodyTextLong.QuestionId = *questionnaireDetail.Questions[1].QuestionId
	err = invalidResponseBodyTextLong.FromResponseBodyTextLong(openapi.ResponseBodyTextLong{
		Answer:       "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		QuestionType: "TextLong",
	})
	require.NoError(t, err)
	invalidResponseBodyNumber := openapi.NewResponseBody{}
	invalidResponseBodyNumber.QuestionId = *questionnaireDetail.Questions[2].QuestionId
	err = invalidResponseBodyNumber.FromResponseBodyNumber(openapi.ResponseBodyNumber{
		Answer:       101.5,
		QuestionType: "Number",
	})
	require.NoError(t, err)
	invalidResponseBodySingleChoice := openapi.NewResponseBody{}
	invalidResponseBodySingleChoice.QuestionId = *questionnaireDetail.Questions[3].QuestionId
	err = invalidResponseBodySingleChoice.FromResponseBodySingleChoice(openapi.ResponseBodySingleChoice{
		Answer:       "選択肢が存在しない",
		QuestionType: "SingleChoice",
	})
	require.NoError(t, err)
	invalidResponseBodyMultipleChoice := openapi.NewResponseBody{}
	invalidResponseBodyMultipleChoice.QuestionId = *questionnaireDetail.Questions[4].QuestionId
	err = invalidResponseBodyMultipleChoice.FromResponseBodyMultipleChoice(openapi.ResponseBodyMultipleChoice{
		Answer:       []string{"選択肢が存在しない"},
		QuestionType: "MultipleChoice",
	})
	require.NoError(t, err)
	invalidResponseBodyScale := openapi.NewResponseBody{}
	invalidResponseBodyScale.QuestionId = *questionnaireDetail.Questions[5].QuestionId
	err = invalidResponseBodyScale.FromResponseBodyScale(openapi.ResponseBodyScale{
		Answer:       0,
		QuestionType: "Scale",
	})
	require.NoError(t, err)

	AddQuestionID2SampleResponseMutex.Lock()

	AddQuestionID2SampleResponse(questionnaireDetail.QuestionnaireId)

	testCases := []test{
		{
			description: "valid",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params:              sampleResponse,
				userID:              userOne,
			},
		},
		{
			description: "valid draft",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyText,
						sampleResponseBodyTextLong,
						sampleResponseBodyNumber,
						sampleResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
						sampleResponseBodyScale,
					},
					IsDraft: true,
				},
				userID: userOne,
			},
		},
		{
			description: "invalid questionnaire id",
			args: args{
				invalidQuestionnaireID: true,
				params:                 sampleResponse,
				userID:                 userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "no enough response",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyScale,
						sampleResponseBodyTextLong,
						sampleResponseBodyNumber,
						sampleResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response body text",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						invalidResponseBodyText,
						sampleResponseBodyTextLong,
						sampleResponseBodyNumber,
						sampleResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
						sampleResponseBodyScale,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response body text long",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyText,
						invalidResponseBodyTextLong,
						sampleResponseBodyNumber,
						sampleResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
						sampleResponseBodyScale,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response body number",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyText,
						sampleResponseBodyTextLong,
						invalidResponseBodyNumber,
						sampleResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
						sampleResponseBodyScale,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response body single choice",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyText,
						sampleResponseBodyTextLong,
						sampleResponseBodyNumber,
						invalidResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
						sampleResponseBodyScale,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response body multiple choice",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyText,
						sampleResponseBodyTextLong,
						sampleResponseBodyNumber,
						sampleResponseBodySingleChoice,
						invalidResponseBodyMultipleChoice,
						sampleResponseBodyScale,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response body scale",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body: []openapi.NewResponseBody{
						sampleResponseBodyText,
						sampleResponseBodyTextLong,
						sampleResponseBodyNumber,
						sampleResponseBodySingleChoice,
						sampleResponseBodyMultipleChoice,
						invalidResponseBodyScale,
					},
					IsDraft: false,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "is time after due (attention: need to be the last testCase)",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params:              sampleResponse,
				userID:              userOne,
				isTimeAfterDue:      true,
			},
			expect: expect{
				isErr: true,
			},
		},
	}
	tmpTestCase := test{
		description: "question type not match",
		args: args{
			questionnaireDetail: questionnaireDetail,
			params: openapi.PostQuestionnaireResponseJSONRequestBody{
				Body: []openapi.NewResponseBody{
					sampleResponseBodyScale,
					sampleResponseBodyTextLong,
					sampleResponseBodyNumber,
					sampleResponseBodySingleChoice,
					sampleResponseBodyMultipleChoice,
					sampleResponseBodyText,
				},
				IsDraft: false,
			},
			userID: userOne,
		},
		expect: expect{
			isErr: true,
		},
	}
	tmpTestCase.args.params.Body[0].QuestionId = sampleResponseBodyText.QuestionId
	tmpTestCase.args.params.Body[5].QuestionId = sampleResponseBodyScale.QuestionId
	testCases = append(testCases, tmpTestCase)

	AddQuestionID2SampleResponse(questionnaireDetailAnonymous.QuestionnaireId)

	testCases = append(testCases, test{
		description: "valid anonymous",
		args: args{
			questionnaireDetail: questionnaireDetailAnonymous,
			isAnonymous:         true,
			params:              sampleResponse,
			userID:              userOne,
		},
	})

	AddQuestionID2SampleResponse(questionnaireDetailNoMultipleResponse.QuestionnaireId)

	testCases = append(testCases, test{
		description: "is no multiple response",
		args: args{
			questionnaireDetail:  questionnaireDetailNoMultipleResponse,
			isNoMultipleResponse: true,
			params:               sampleResponse,
			userID:               userOne,
		},
	})

	AddQuestionID2SampleResponse(questionnaireDetailNoDue.QuestionnaireId)

	testCases = append(testCases, test{
		description: "questionnaire no due",
		args: args{
			questionnaireDetail: questionnaireDetailNoDue,
			params:              sampleResponse,
			userID:              userOne,
		},
	})

	AddQuestionID2SampleResponseMutex.Unlock()

	for _, testCase := range testCases {
		var questionnaireID int

		if !testCase.args.invalidQuestionnaireID {
			questionnaireID = testCase.args.questionnaireDetail.QuestionnaireId
		} else {
			questionnaireID = 10000
			valid := true
			for valid {
				ctx := context.Background()
				_, _, _, _, _, _, _, _, err := IQuestionnaire.GetQuestionnaireInfo(ctx, questionnaireID)
				if errors.Is(err, model.ErrRecordNotFound) {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting questionnaire info")
				} else {
					questionnaireID *= 10
				}
			}
		}

		if testCase.args.isTimeAfterDue {
			c := context.Background()
			responseDueDateTime := null.Time{}
			responseDueDateTime.Valid = true
			responseDueDateTime.Time = time.Now().Add(-24 * time.Hour)
			err = IQuestionnaire.UpdateQuestionnaire(c, testCase.args.questionnaireDetail.Title, testCase.args.questionnaireDetail.Description, responseDueDateTime, string(testCase.args.questionnaireDetail.ResponseViewableBy), testCase.args.questionnaireDetail.QuestionnaireId, testCase.args.questionnaireDetail.IsPublished, testCase.args.questionnaireDetail.IsAnonymous, testCase.args.questionnaireDetail.IsDuplicateAnswerAllowed)
			require.NoError(t, err)
		}

		e = echo.New()
		body, err = json.Marshal(testCase.args.params)
		require.NoError(t, err)
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireID), bytes.NewReader(body))
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		response, err := q.PostQuestionnaireResponse(ctx, questionnaireID, testCase.args.params, testCase.args.userID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}
		if err != nil {
			continue
		}

		actualResponseBody := make([]openapi.ResponseBody, len(testCase.args.params.Body))
		for i, body := range testCase.args.params.Body {
			actualResponseBody[i].QuestionId = body.QuestionId
			b, err := body.MarshalJSON()
			require.NoError(t, err)
			var responseParsed map[string]interface{}
			err = json.Unmarshal([]byte(b), &responseParsed)
			require.NoError(t, err)
			questionType := responseParsed["question_type"].(string)
			switch questionType {
			case "Text":
				err = actualResponseBody[i].FromResponseBodyText(openapi.ResponseBodyText{
					Answer:       responseParsed["answer"].(string),
					QuestionType: openapi.ResponseBodyTextQuestionType(questionType),
				})
				require.NoError(t, err)
			case "TextLong":
				err = actualResponseBody[i].FromResponseBodyTextLong(openapi.ResponseBodyTextLong{
					Answer:       responseParsed["answer"].(string),
					QuestionType: openapi.ResponseBodyTextLongQuestionType(questionType),
				})
				require.NoError(t, err)
			case "Number":
				err = actualResponseBody[i].FromResponseBodyNumber(openapi.ResponseBodyNumber{
					Answer:       responseParsed["answer"].(float64),
					QuestionType: openapi.ResponseBodyNumberQuestionType(questionType),
				})
				require.NoError(t, err)
			case "SingleChoice":
				err = actualResponseBody[i].FromResponseBodySingleChoice(openapi.ResponseBodySingleChoice{
					Answer:       responseParsed["answer"].(string),
					QuestionType: openapi.ResponseBodySingleChoiceQuestionType(questionType),
				})
				require.NoError(t, err)
			case "MultipleChoice":
				answers := make([]string, len(responseParsed["answer"].([]interface{})))
				for j, answer := range responseParsed["answer"].([]interface{}) {
					answers[j] = answer.(string)
				}
				err = actualResponseBody[i].FromResponseBodyMultipleChoice(openapi.ResponseBodyMultipleChoice{
					Answer:       answers,
					QuestionType: openapi.ResponseBodyMultipleChoiceQuestionType(questionType),
				})
				require.NoError(t, err)
			case "Scale":
				err = actualResponseBody[i].FromResponseBodyScale(openapi.ResponseBodyScale{
					Answer:       int(responseParsed["answer"].(float64)),
					QuestionType: openapi.ResponseBodyScaleQuestionType(questionType),
				})
				require.NoError(t, err)
			default:
				assertion.Fail("unknown question type", "question type: %s", questionType)
			}
		}
		assertion.Equal(actualResponseBody, response.Body, testCase.description, "response body")
		assertion.Equal(testCase.args.params.IsDraft, response.IsDraft, testCase.description, "is draft")

		assertion.Equal(testCase.args.questionnaireDetail.QuestionnaireId, response.QuestionnaireId, testCase.description, "questionnaire id")
		if !testCase.args.isAnonymous {
			assertion.Equal(testCase.args.userID, *response.Respondent, testCase.description, "respondent")
		} else {
			assertion.Nil(response.Respondent, testCase.description, "respondent")
		}
		assertion.Equal(testCase.args.isAnonymous, response.IsAnonymous, testCase.description, "is anonymous")

		if testCase.args.params.IsDraft {
			assertion.Equal(response.SubmittedAt, time.Time{}, testCase.description, "submitted at")
		} else {
			assertion.NotEqual(response.SubmittedAt, time.Time{}, testCase.description, "submitted at")
			assertion.NotEqual(response.ModifiedAt, time.Time{}, testCase.description, "modified at")
		}

		AddQuestionID2SampleResponseMutex.Lock()

		AddQuestionID2SampleResponse(questionnaireID)

		e = echo.New()
		body, err = json.Marshal(sampleResponse)
		require.NoError(t, err)
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireID), bytes.NewReader(body))
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		_, err = q.PostQuestionnaireResponse(ctx, questionnaireID, sampleResponse, testCase.args.userID)

		AddQuestionID2SampleResponseMutex.Unlock()

		if !testCase.args.isNoMultipleResponse {
			assertion.NoError(err, testCase.description, "multiple response")
		} else {
			assertion.Error(err, testCase.description, "multiple response")
		}
	}
}

func TestCreateQuestionnaireMessage(t *testing.T) {
	t.Parallel()

	type args struct {
		questionnaireID int
		title           string
		description     string
		administrators  []string
		resTimeLimit    null.Time
		targets         []string
	}
	type expect struct {
		messages []string
	}
	type test struct {
		description string
		args
		expect
	}

	tm, err := time.ParseInLocation("2006/01/02 15:04", "2021/10/01 09:06", time.Local)
	if err != nil {
		t.Errorf("failed to parse time: %v", err)
	}

	testCases := []test{
		{
			description: "通常の引数なので問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "questionnaireIDが0でも問題なし",
			args: args{
				questionnaireID: 0,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/0)』が作成されました
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/0`},
			},
		},
		{
			// 実際には発生しないけど念の為
			description: "titleが空文字でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "説明が空文字でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1
#### 説明

#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "administrator複数人でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1", "administrator2"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1,administrator2
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			// 実際には発生しないけど念の為
			description: "administratorがいなくても問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者

#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "回答期限なしでも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.NewTime(time.Time{}, false),
				targets:         []string{"target1"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1
#### 説明
description
#### 回答期限
なし
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "対象者が複数人でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{"target1", "target2"},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1 @target2
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "対象者がいなくても問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    null.TimeFrom(tm),
				targets:         []string{},
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』が作成されました
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
なし
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.description, func(t *testing.T) {
			messages := createQuestionnaireMessage(
				testCase.args.questionnaireID,
				testCase.args.title,
				testCase.args.description,
				testCase.args.administrators,
				testCase.args.resTimeLimit,
				testCase.args.targets,
			)

			assert.Equal(t, testCase.expect.messages, messages)
		})
	}
}

func TestCreateReminderMessage(t *testing.T) {
	t.Parallel()
	type args struct {
		questionnaireID int
		title           string
		description     string
		administrators  []string
		resTimeLimit    time.Time
		targets         []string
		leftTimeText    string
	}
	type expect struct {
		messages []string
	}
	type test struct {
		description string
		args
		expect
	}

	tm, err := time.ParseInLocation("2006/01/02 15:04", "2021/10/01 09:06", time.Local)
	if err != nil {
		t.Errorf("failed to parse time: %v", err)
	}

	testCases := []test{
		{
			description: "通常の引数なので問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    tm,
				targets:         []string{"target1"},
				leftTimeText:    "5分",
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』の回答期限が迫っています!
==残り5分です!==
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "questionnaireIDが0でも問題なし",
			args: args{
				questionnaireID: 0,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    tm,
				targets:         []string{"target1"},
				leftTimeText:    "30分",
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/0)』の回答期限が迫っています!
==残り30分です!==
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/0`},
			},
		},
		{
			// 実際には発生しないけど念の為
			description: "titleが空文字でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    tm,
				targets:         []string{"target1"},
				leftTimeText:    "1時間",
			},
			expect: expect{
				messages: []string{`### アンケート『[](https://anke-to.trap.jp/questionnaires/1)』の回答期限が迫っています!
==残り1時間です!==
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "説明が空文字でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "",
				administrators:  []string{"administrator1"},
				resTimeLimit:    tm,
				targets:         []string{"target1"},
				leftTimeText:    "1日",
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』の回答期限が迫っています!
==残り1日です!==
#### 管理者
administrator1
#### 説明

#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "administrator複数人でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1", "administrator2"},
				resTimeLimit:    tm,
				targets:         []string{"target1"},
				leftTimeText:    "5分",
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』の回答期限が迫っています!
==残り5分です!==
#### 管理者
administrator1,administrator2
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			// 実際には発生しないけど念の為
			description: "administratorがいなくても問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{},
				resTimeLimit:    tm,
				targets:         []string{"target1"},
				leftTimeText:    "1週間",
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』の回答期限が迫っています!
==残り1週間です!==
#### 管理者

#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
		{
			description: "対象者が複数人でも問題なし",
			args: args{
				questionnaireID: 1,
				title:           "title",
				description:     "description",
				administrators:  []string{"administrator1"},
				resTimeLimit:    tm,
				targets:         []string{"target1", "target2"},
				leftTimeText:    "5分",
			},
			expect: expect{
				messages: []string{`### アンケート『[title](https://anke-to.trap.jp/questionnaires/1)』の回答期限が迫っています!
==残り5分です!==
#### 管理者
administrator1
#### 説明
description
#### 回答期限
2021/10/01 09:06
#### 対象者
@target1 @target2
#### 回答リンク
https://anke-to.trap.jp/responses/new/1`},
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.description, func(t *testing.T) {
			messages := createReminderMessage(
				testCase.args.questionnaireID,
				testCase.args.title,
				testCase.args.description,
				testCase.args.administrators,
				testCase.args.resTimeLimit,
				testCase.args.targets,
				testCase.args.leftTimeText,
			)

			assert.Equal(t, testCase.expect.messages, messages)
		})
	}
}

func TestCreateMessagesFromTargets(t *testing.T) {
	t.Parallel()

	const prefix = "### ヘッダー\n#### 管理者\nadmin"
	const suffix = "\n#### 回答リンク\nhttps://anke-to.trap.jp/responses/new/1"
	// prefix=23, "\n#### 対象者\n"=10, suffix=52 → 固定部分85文字
	// limit=110 の場合、対象者に使える文字数は 110-85=25 文字
	// "@userAAAA"=9, " @userBBBB"=10 → "9+10=19 ≤ 25" OK、"9+10+10=29 > 25" → 分割
	const limit = 110

	tests := []struct {
		description string
		targets     []string
		wantLen     int
		wantFirst   string
		wantLast    string
	}{
		{
			description: "対象者なしの場合はなしと表示",
			targets:     []string{},
			wantLen:     1,
			wantFirst:   prefix + "\n#### 対象者\nなし" + suffix,
		},
		{
			description: "対象者がlimit以内に収まる場合は1件",
			targets:     []string{"user1", "user2"},
			wantLen:     1,
			wantFirst:   prefix + "\n#### 対象者\n@user1 @user2" + suffix,
		},
		{
			description: "対象者が多い場合は複数メッセージに分割され各メッセージはヘッダーとフッターを含む",
			targets:     []string{"userAAAA", "userBBBB", "userCCCC"},
			wantLen:     2,
			wantFirst:   prefix + "\n#### 対象者\n@userAAAA @userBBBB" + suffix,
			wantLast:    prefix + "\n#### 対象者\n@userCCCC" + suffix,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			msgs := createMessagesFromTargets(prefix, suffix, tt.targets, limit)
			assert.Len(t, msgs, tt.wantLen)
			for _, msg := range msgs {
				assert.LessOrEqual(t, len([]rune(msg)), limit, "message exceeded limit")
				assert.Contains(t, msg, "### ヘッダー", "各メッセージにヘッダーが含まれる")
				assert.Contains(t, msg, "#### 回答リンク", "各メッセージにフッターが含まれる")
			}
			if tt.wantFirst != "" {
				assert.Equal(t, tt.wantFirst, msgs[0])
			}
			if tt.wantLast != "" {
				assert.Equal(t, tt.wantLast, msgs[len(msgs)-1])
			}
		})
	}
}

func TestPostAndEditQuestionnaireMaxLengthConstraints(t *testing.T) {
	t.Parallel()

	e := echo.New()
	setupSampleQuestionnaire()

	makeRequest := func(textMax *int, textLongMax *int) openapi.PostQuestionnaireJSONRequestBody {
		qText := openapi.NewQuestion{Title: "短文", IsRequired: false}
		require.NoError(t, qText.FromQuestionSettingsText(openapi.QuestionSettingsText{
			QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
			MaxLength:    textMax,
		}))
		qLong := openapi.NewQuestion{Title: "長文", IsRequired: false}
		require.NoError(t, qLong.FromQuestionSettingsTextLong(openapi.QuestionSettingsTextLong{
			QuestionType: openapi.QuestionSettingsTextLongQuestionTypeTextLong,
			MaxLength:    textLongMax,
		}))
		return openapi.PostQuestionnaireJSONRequestBody{
			Title:                    "max_length検証",
			Description:              "desc",
			Admin:                    openapi.UsersAndGroups{Users: []string{userOne}, Groups: []uuid.UUID{}},
			Target:                   openapi.UsersAndGroups{Users: []string{}, Groups: []uuid.UUID{}},
			Questions:                []openapi.NewQuestion{qText, qLong},
			ResponseViewableBy:       openapi.Admins,
			IsPublished:              false,
			IsAnonymous:              false,
			IsDuplicateAnswerAllowed: false,
		}
	}

	t.Run("rejects max_length <= 0 or > MaxInt32 with 400 on create", func(t *testing.T) {
		zero := 0
		neg := -5
		overInt32 := 2147483648
		for _, bad := range []*int{&zero, &neg, &overInt32} {
			reqBody := makeRequest(bad, nil)
			body, err := json.Marshal(reqBody)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			ctx := e.NewContext(req, httptest.NewRecorder())

			_, err = q.PostQuestionnaire(ctx, reqBody)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
		}
	})

	t.Run("restores max_length > 1000, rejects <= 0 or > MaxInt32 on edit, and preserves custom regex", func(t *testing.T) {
		textMax := 1200
		longMax := 2500
		createBody := makeRequest(&textMax, &longMax)
		body, err := json.Marshal(createBody)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, httptest.NewRecorder())

		detail, err := q.PostQuestionnaire(ctx, createBody)
		require.NoError(t, err)
		require.Len(t, detail.Questions, 2)

		textSettings, err := detail.Questions[0].AsQuestionSettingsText()
		require.NoError(t, err)
		require.NotNil(t, textSettings.MaxLength)
		assert.Equal(t, 1200, *textSettings.MaxLength)

		longSettings, err := detail.Questions[1].AsQuestionSettingsTextLong()
		require.NoError(t, err)
		require.NotNil(t, longSettings.MaxLength)
		assert.Equal(t, 2500, *longSettings.MaxLength)

		q0ID := *detail.Questions[0].QuestionId
		require.NoError(t, model.NewValidation().UpdateValidation(t.Context(), q0ID, model.Validations{
			RegexPattern: "^[a-z]+$",
			MaxLength:    null.NewInt(1200, true),
		}))

		newMax := 50
		var updatedText openapi.Question
		require.NoError(t, updatedText.FromQuestionSettingsText(openapi.QuestionSettingsText{
			QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
			MaxLength:    &newMax,
		}))
		updatedText.QuestionId = &q0ID
		updatedText.Title = "短文"

		editOK := openapi.EditQuestionnaireJSONRequestBody{
			Title:                    "max_length検証",
			Description:              "desc",
			Questions:                []openapi.Question{updatedText, detail.Questions[1]},
			ResponseViewableBy:       openapi.Admins,
			IsPublished:              false,
			IsAnonymous:              false,
			IsDuplicateAnswerAllowed: false,
		}
		editOKJSON, err := json.Marshal(editOK)
		require.NoError(t, err)
		editOKReq := httptest.NewRequest(http.MethodPatch, "/questionnaires", bytes.NewReader(editOKJSON))
		editOKReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		require.NoError(t, q.EditQuestionnaire(e.NewContext(editOKReq, httptest.NewRecorder()), detail.QuestionnaireId, editOK))

		gotVals, err := model.NewValidation().GetValidations(t.Context(), []int{q0ID})
		require.NoError(t, err)
		require.Len(t, gotVals, 1)
		assert.Equal(t, "^[a-z]+$", gotVals[0].RegexPattern, "custom regex should be preserved across edit")
		assert.Equal(t, null.NewInt(50, true), gotVals[0].MaxLength)

		for _, badVal := range []int{0, 2147483648} {
			v := badVal
			var badText openapi.Question
			require.NoError(t, badText.FromQuestionSettingsText(openapi.QuestionSettingsText{
				QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
				MaxLength:    &v,
			}))
			badText.QuestionId = detail.Questions[0].QuestionId
			badText.Title = "短文"

			editBody := openapi.EditQuestionnaireJSONRequestBody{
				Title:                    "max_length検証",
				Description:              "desc",
				Questions:                []openapi.Question{badText},
				ResponseViewableBy:       openapi.Admins,
				IsPublished:              false,
				IsAnonymous:              false,
				IsDuplicateAnswerAllowed: false,
			}
			editJSON, err := json.Marshal(editBody)
			require.NoError(t, err)
			editReq := httptest.NewRequest(http.MethodPatch, "/questionnaires", bytes.NewReader(editJSON))
			editReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			editCtx := e.NewContext(editReq, httptest.NewRecorder())

			err = q.EditQuestionnaire(editCtx, detail.QuestionnaireId, editBody)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
		}
	})

	t.Run("number bounds round-trip and zero-option choice returns empty array", func(t *testing.T) {
		minV := -2.5
		maxV := 10.5
		qNum := openapi.NewQuestion{Title: "数値", IsRequired: false}
		require.NoError(t, qNum.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{
			QuestionType: openapi.QuestionSettingsNumberQuestionTypeNumber,
			MinValue:     &minV,
			MaxValue:     &maxV,
		}))
		qChoice := openapi.NewQuestion{Title: "選択肢なし", IsRequired: false}
		require.NoError(t, qChoice.FromQuestionSettingsSingleChoice(openapi.QuestionSettingsSingleChoice{
			QuestionType: openapi.QuestionSettingsSingleChoiceQuestionTypeSingleChoice,
			Options:      []string{},
		}))

		reqBody := openapi.PostQuestionnaireJSONRequestBody{
			Title:                    "数値と空選択肢",
			Description:              "desc",
			Admin:                    openapi.UsersAndGroups{Users: []string{userOne}, Groups: []uuid.UUID{}},
			Target:                   openapi.UsersAndGroups{Users: []string{}, Groups: []uuid.UUID{}},
			Questions:                []openapi.NewQuestion{qNum, qChoice},
			ResponseViewableBy:       openapi.Admins,
			IsPublished:              false,
			IsAnonymous:              false,
			IsDuplicateAnswerAllowed: false,
		}
		body, err := json.Marshal(reqBody)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		detail, err := q.PostQuestionnaire(e.NewContext(req, httptest.NewRecorder()), reqBody)
		require.NoError(t, err)
		require.Len(t, detail.Questions, 2)

		numSettings, err := detail.Questions[0].AsQuestionSettingsNumber()
		require.NoError(t, err)
		require.NotNil(t, numSettings.MinValue)
		require.NotNil(t, numSettings.MaxValue)
		assert.Equal(t, -2.5, *numSettings.MinValue)
		assert.Equal(t, 10.5, *numSettings.MaxValue)

		choiceSettings, err := detail.Questions[1].AsQuestionSettingsSingleChoice()
		require.NoError(t, err)
		assert.NotNil(t, choiceSettings.Options)
		assert.Empty(t, choiceSettings.Options)
		rawDetail, err := json.Marshal(detail)
		require.NoError(t, err)
		assert.Contains(t, string(rawDetail), `"options":[]`)
	})
}

type countingTransaction struct {
	model.ITransaction
	calls int
}

func (c *countingTransaction) Do(ctx context.Context, opts *sql.TxOptions, fn func(context.Context) error) error {
	c.calls++
	return c.ITransaction.Do(ctx, opts, fn)
}

func TestPostAndEditQuestionnaireInvalidQuestionsReturnBadRequestBeforeDBWrite(t *testing.T) {
	setupSampleQuestionnaire()
	txSpy := &countingTransaction{ITransaction: ITransaction}
	respCtrl := NewResponse(IQuestionnaire, IRespondent, IResponse, ITarget, IQuestion, IOption, IValidation, IScaleLabel, txSpy)
	qSpy := NewQuestionnaire(IQuestionnaire, ITarget, ITargetGroup, ITargetUser, IAdministrator, IAdministratorGroup, IAdministratorUser, IQuestion, IOption, IScaleLabel, IValidation, txSpy, IRespondent, &recordingWebhook{}, nil, respCtrl, NewReminder(nil))

	invalidScaleNew := openapi.NewQuestion{Title: "bad scale"}
	require.NoError(t, invalidScaleNew.FromQuestionSettingsScale(openapi.QuestionSettingsScale{
		QuestionType: openapi.QuestionSettingsScaleQuestionTypeScale,
		MinValue:     10,
		MaxValue:     1,
	}))

	invalidNumberNew := openapi.NewQuestion{Title: "bad number"}
	minBound, maxBound := float64(10), float64(1)
	require.NoError(t, invalidNumberNew.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{
		QuestionType: openapi.QuestionSettingsNumberQuestionTypeNumber,
		MinValue:     &minBound,
		MaxValue:     &maxBound,
	}))

	var unknownTypeNew openapi.NewQuestion
	require.NoError(t, json.Unmarshal([]byte(`{"title":"unknown","description":"","is_required":false,"question_type":"UnknownType"}`), &unknownTypeNew))

	e := echo.New()
	for _, tc := range []struct {
		name     string
		question openapi.NewQuestion
	}{
		{name: "invalid scale bounds", question: invalidScaleNew},
		{name: "invalid number bounds", question: invalidNumberNew},
		{name: "unknown question type", question: unknownTypeNew},
	} {
		t.Run("PostQuestionnaire/"+tc.name, func(t *testing.T) {
			txSpy.calls = 0
			params := openapi.PostQuestionnaireJSONRequestBody{
				Admin:              sampleAdmin,
				Description:        "desc",
				ResponseViewableBy: openapi.Anyone,
				Target:             sampleTarget,
				Title:              "invalid question test",
				Questions:          []openapi.NewQuestion{tc.question},
			}
			_, err := qSpy.PostQuestionnaire(e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()), params)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
			assert.Equal(t, 0, txSpy.calls)
		})
	}

	created, err := q.PostQuestionnaire(e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()), openapi.PostQuestionnaireJSONRequestBody{
		Admin:              sampleAdmin,
		Description:        "desc",
		ResponseViewableBy: openapi.Anyone,
		Target:             sampleTarget,
		Title:              "valid before invalid edit",
		Questions:          []openapi.NewQuestion{sampleQuestionSettingsText},
	})
	require.NoError(t, err)

	invalidScaleEdit := openapi.Question{Title: "bad scale edit"}
	require.NoError(t, invalidScaleEdit.FromQuestionSettingsScale(openapi.QuestionSettingsScale{
		QuestionType: openapi.QuestionSettingsScaleQuestionTypeScale,
		MinValue:     5,
		MaxValue:     2,
	}))

	invalidNumberEdit := openapi.Question{Title: "bad number edit"}
	require.NoError(t, invalidNumberEdit.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{
		QuestionType: openapi.QuestionSettingsNumberQuestionTypeNumber,
		MinValue:     &minBound,
		MaxValue:     &maxBound,
	}))

	var unknownTypeEdit openapi.Question
	require.NoError(t, json.Unmarshal([]byte(`{"title":"unknown","description":"","is_required":false,"question_type":"UnknownType"}`), &unknownTypeEdit))

	for _, tc := range []struct {
		name     string
		question openapi.Question
	}{
		{name: "invalid scale bounds", question: invalidScaleEdit},
		{name: "invalid number bounds", question: invalidNumberEdit},
		{name: "unknown question type", question: unknownTypeEdit},
	} {
		t.Run("EditQuestionnaire/"+tc.name, func(t *testing.T) {
			txSpy.calls = 0
			params := openapi.EditQuestionnaireJSONRequestBody{
				Description:        "desc",
				ResponseViewableBy: openapi.Anyone,
				Title:              "still valid title",
				Questions:          []openapi.Question{tc.question},
			}
			err := qSpy.EditQuestionnaire(e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()), created.QuestionnaireId, params)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
			assert.Equal(t, 0, txSpy.calls)
		})
	}
}

func TestPostQuestionnaireResponseValidationAndDuplicatePolicy(t *testing.T) {
	setupSampleQuestionnaire()
	e := echo.New()
	textQ := openapi.NewQuestion{Title: "Required Text", IsRequired: true}
	require.NoError(t, textQ.FromQuestionSettingsText(openapi.QuestionSettingsText{
		QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
	}))

	created, err := q.PostQuestionnaire(e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()), openapi.PostQuestionnaireJSONRequestBody{
		Admin:                    sampleAdmin,
		Description:              "desc",
		IsPublished:              true,
		IsDuplicateAnswerAllowed: false,
		ResponseViewableBy:       openapi.Anyone,
		Target:                   sampleTarget,
		Title:                    "whitespace & duplicate policy test",
		Questions:                []openapi.NewQuestion{textQ},
	})
	require.NoError(t, err)
	require.Len(t, created.Questions, 1)
	questionID := *created.Questions[0].QuestionId

	wsBody := openapi.NewResponseBody{QuestionId: questionID}
	require.NoError(t, wsBody.FromResponseBodyText(openapi.ResponseBodyText{
		QuestionType: "Text",
		Answer:       "   \t ",
	}))
	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{wsBody},
		},
		userOne,
	)
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)

	validBody := openapi.NewResponseBody{QuestionId: questionID}
	require.NoError(t, validBody.FromResponseBodyText(openapi.ResponseBodyText{
		QuestionType: "Text",
		Answer:       "valid answer",
	}))
	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{validBody},
		},
		userOne,
	)
	require.NoError(t, err)

	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{validBody},
		},
		userOne,
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusConflict, httpErr.Code)

	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: true,
			Body:    []openapi.NewResponseBody{validBody},
		},
		userTwo,
	)
	require.NoError(t, err)
	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{validBody},
		},
		userTwo,
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusConflict, httpErr.Code)

	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{wsBody, validBody},
		},
		userThree,
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)

	unpub, err := q.PostQuestionnaire(e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()), openapi.PostQuestionnaireJSONRequestBody{
		Admin:              sampleAdmin,
		Description:        "desc",
		IsPublished:        false,
		ResponseViewableBy: openapi.Anyone,
		Target:             sampleTarget,
		Title:              "unpublished post response rejected",
		Questions:          []openapi.NewQuestion{textQ},
	})
	require.NoError(t, err)
	_, err = q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		unpub.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: true,
			Body:    []openapi.NewResponseBody{},
		},
		userOne,
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnprocessableEntity, httpErr.Code)
}

func TestAllMentionAdministratorRejectedAndMyRemindStatusDefaultsTrue(t *testing.T) {
	setupSampleQuestionnaire()
	e := echo.New()

	var httpErr *echo.HTTPError
	_, err := q.PostQuestionnaire(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		openapi.PostQuestionnaireJSONRequestBody{
			Admin:              openapi.UsersAndGroups{Users: []string{userOne, "traP"}, Groups: []uuid.UUID{}},
			Description:        "desc",
			IsPublished:        false,
			ResponseViewableBy: openapi.Anyone,
			Target:             openapi.UsersAndGroups{Users: []string{"traP"}, Groups: []uuid.UUID{}},
			Title:              "traP admin rejected on post",
			Questions:          []openapi.NewQuestion{},
		},
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)

	due := time.Now().Add(24 * time.Hour)
	created, err := q.PostQuestionnaire(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		openapi.PostQuestionnaireJSONRequestBody{
			Admin:               sampleAdmin,
			Description:         "desc",
			IsPublished:         true,
			ResponseDueDateTime: &due,
			ResponseViewableBy:  openapi.Anyone,
			Target:              openapi.UsersAndGroups{Users: []string{"traP"}, Groups: []uuid.UUID{}},
			Title:               "traP target remind status",
			Questions:           []openapi.NewQuestion{},
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = IQuestionnaire.DeleteQuestionnaire(context.Background(), created.QuestionnaireId)
	})

	err = q.EditQuestionnaire(
		e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.EditQuestionnaireJSONRequestBody{
			Title:                    created.Title,
			Description:              created.Description,
			ResponseDueDateTime:      created.ResponseDueDateTime,
			ResponseViewableBy:       created.ResponseViewableBy,
			IsPublished:              created.IsPublished,
			IsAnonymous:              created.IsAnonymous,
			IsDuplicateAnswerAllowed: created.IsDuplicateAnswerAllowed,
			Admin:                    &openapi.UsersAndGroups{Users: []string{"traP"}, Groups: []uuid.UUID{}},
			Questions:                created.Questions,
		},
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)

	status, err := q.GetQuestionnaireMyRemindStatus(
		e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		userTwo,
	)
	require.NoError(t, err)
	assert.True(t, status)

	require.NoError(t, q.EditQuestionnaireMyRemindStatus(
		e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		userTwo,
		false,
	))
	status, err = q.GetQuestionnaireMyRemindStatus(
		e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		userTwo,
	)
	require.NoError(t, err)
	assert.False(t, status)

	anonCreated, err := q.PostQuestionnaire(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		openapi.PostQuestionnaireJSONRequestBody{
			Admin:               sampleAdmin,
			Description:         "desc",
			IsAnonymous:         true,
			IsPublished:         false,
			ResponseDueDateTime: &due,
			ResponseViewableBy:  openapi.Admins,
			Target:              openapi.UsersAndGroups{Users: []string{userOne}, Groups: []uuid.UUID{}},
			Title:               "anonymous traP admin precedence test",
			Questions:           []openapi.NewQuestion{},
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = IQuestionnaire.DeleteQuestionnaire(context.Background(), anonCreated.QuestionnaireId)
	})

	err = q.EditQuestionnaire(
		e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
		anonCreated.QuestionnaireId,
		openapi.EditQuestionnaireJSONRequestBody{
			Title:                    anonCreated.Title,
			Description:              anonCreated.Description,
			ResponseDueDateTime:      anonCreated.ResponseDueDateTime,
			ResponseViewableBy:       anonCreated.ResponseViewableBy,
			IsPublished:              anonCreated.IsPublished,
			IsAnonymous:              false,
			IsDuplicateAnswerAllowed: anonCreated.IsDuplicateAnswerAllowed,
			Admin:                    &openapi.UsersAndGroups{Users: []string{userOne, "traP"}, Groups: []uuid.UUID{}},
			Questions:                anonCreated.Questions,
		},
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
}
