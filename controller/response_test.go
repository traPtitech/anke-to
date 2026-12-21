package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"gopkg.in/guregu/null.v4"
)

func sampleAnswersFor(t *testing.T, questionnaireID int, isDraft bool) openapi.NewResponse {
	t.Helper()
	questions, err := IQuestion.GetQuestions(context.Background(), questionnaireID)
	require.NoError(t, err)
	require.Len(t, questions, 6)
	bodies := make([]openapi.NewResponseBody, 6)
	require.NoError(t, bodies[0].FromResponseBodyText(openapi.ResponseBodyText{Answer: "テキスト", QuestionType: "Text"}))
	require.NoError(t, bodies[1].FromResponseBodyTextLong(openapi.ResponseBodyTextLong{Answer: "ロングテキスト", QuestionType: "TextLong"}))
	require.NoError(t, bodies[2].FromResponseBodyNumber(openapi.ResponseBodyNumber{Answer: 1.5, QuestionType: "Number"}))
	require.NoError(t, bodies[3].FromResponseBodySingleChoice(openapi.ResponseBodySingleChoice{Answer: "選択肢B", QuestionType: "SingleChoice"}))
	require.NoError(t, bodies[4].FromResponseBodyMultipleChoice(openapi.ResponseBodyMultipleChoice{Answer: []string{"選択肢B", "選択肢C"}, QuestionType: "MultipleChoice"}))
	require.NoError(t, bodies[5].FromResponseBodyScale(openapi.ResponseBodyScale{Answer: 1, QuestionType: "Scale"}))
	for i := range bodies {
		bodies[i].QuestionId = questions[i].ID
	}
	return openapi.NewResponse{Body: bodies, IsDraft: isDraft}
}

func TestGetMyResponses(t *testing.T) {
	t.Parallel()
	id := postListQuestionnaire(t, newSampleQuestionnaire())
	body := newSampleQuestionnaire()
	body.IsAnonymous = true
	anon := postListQuestionnaire(t, body)
	ids := []int{id, anon}
	first := postSampleResponse(t, id, userOne, false)
	second := postSampleResponse(t, id, userOne, false)
	draft := postSampleResponse(t, id, userOne, true)
	postSampleResponse(t, id, userTwo, false)
	special := postSampleResponse(t, id, userFive, false)
	anonymous := postSampleResponse(t, anon, userOne, false)
	all := []int{first, second, draft, anonymous}

	type params = openapi.GetMyResponsesParams
	for _, tc := range []struct {
		name, user string
		query      params
		want       []int
	}{
		{"all", userOne, params{}, all},
		{"page zero", userOne, params{Page: new(0)}, all},
		{"drafts", userOne, params{IsDraft: new(true)}, []int{draft}},
		{"submitted", userOne, params{IsDraft: new(false)}, []int{first, second, anonymous}},
		{"other user", userFive, params{}, []int{special}},
		{"no responses", userThree, params{}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.query.QuestionnaireIDs = &ids
			list, err := r.GetMyResponses(newTestEchoContext(), tc.query, tc.user)
			require.NoError(t, err)
			if len(tc.want) == 0 {
				assert.Zero(t, list.PageMax)
			} else {
				assert.Equal(t, 1, list.PageMax)
			}
			var got []int
			for _, group := range list.ResponseGroups {
				for _, response := range group.Responses {
					got = append(got, response.ResponseId)
					if response.ResponseId == anonymous {
						assert.True(t, response.IsAnonymous)
						assert.Nil(t, response.Respondent)
					} else {
						require.NotNil(t, response.Respondent)
						assert.Equal(t, tc.user, *response.Respondent)
					}
				}
			}
			assert.ElementsMatch(t, tc.want, got)
		})
	}
	t.Run("page out of range", func(t *testing.T) {
		_, err := r.GetMyResponses(newTestEchoContext(), params{QuestionnaireIDs: &ids, Page: new(2)}, userOne)
		requireHTTPStatus(t, err, http.StatusBadRequest)
	})
}

func TestGetResponse(t *testing.T) {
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

	newResponse := sampleAnswersFor(t, questionnaireDetail.QuestionnaireId, false)
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response0, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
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

	newResponse = sampleAnswersFor(t, questionnaireAnonymousDetail.QuestionnaireId, false)
	e = echo.New()
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireAnonymousDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	response1, err := q.PostQuestionnaireResponse(ctx, questionnaireAnonymousDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	type args struct {
		isAnonymousQuestionnaire bool
		invalidResponseID        bool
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
		},
		{
			description: "invalid response id",
			args: args{
				invalidResponseID: true,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "anonymous questionnaire",
			args: args{
				isAnonymousQuestionnaire: true,
			},
		},
	}

	for _, testCase := range testCases {
		var responseID int
		if !testCase.args.invalidResponseID {
			if !testCase.args.isAnonymousQuestionnaire {
				responseID = response0.ResponseId
			} else {
				responseID = response1.ResponseId
			}
		} else {
			responseID = 10000
			valid := true
			for valid {
				c := context.Background()
				_, err := IRespondent.GetRespondent(c, responseID)
				if err == model.ErrRecordNotFound {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting respondent")
				} else {
					responseID *= 10
				}
			}
		}
		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/responses/%d", responseID), nil)
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		response, err := r.GetResponse(ctx, responseID)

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

		if !testCase.args.isAnonymousQuestionnaire {
			assertion.Equal(response0.Body, response.Body, testCase.description, "response body")
			if response.Respondent != nil {
				assertion.Equal(response0.IsAnonymous, response.IsAnonymous, testCase.description, "response isAnonymous")
			} else {
				assertion.Equal(response0.IsAnonymous, response.IsAnonymous, testCase.description, "response isAnonymous")
			}
			assertion.Equal(response0.IsDraft, response.IsDraft, testCase.description, "response isDraft")
			assertion.WithinDuration(response0.ModifiedAt.UTC().Truncate(time.Second), response.ModifiedAt.UTC(), time.Second, testCase.description, "response modifiedAt")
			assertion.Equal(response0.QuestionnaireId, response.QuestionnaireId, testCase.description, "response questionnaireID")
			if response.Respondent != nil {
				assertion.Equal(*response0.Respondent, *response.Respondent, testCase.description, "response respondent")
			} else {
				assertion.Equal(response0.Respondent, response.Respondent, testCase.description, "response respondent")
			}
			assertion.Equal(response0.ResponseId, response.ResponseId, testCase.description, "response responseID")
			assertion.Equal(response0.QuestionnaireId, response.QuestionnaireId, testCase.description, "response questionnaireID")
			assertion.WithinDuration(response0.SubmittedAt.UTC().Truncate(time.Second), response.SubmittedAt.UTC(), time.Second, testCase.description, "response submittedAt")
		} else {
			assertion.Equal(response1.Body, response.Body, testCase.description, "response body")
			if response.Respondent != nil {
				assertion.Equal(response1.IsAnonymous, response.IsAnonymous, testCase.description, "response isAnonymous")
			} else {
				assertion.Equal(response1.IsAnonymous, response.IsAnonymous, testCase.description, "response isAnonymous")
			}
			assertion.Equal(response1.IsDraft, response.IsDraft, testCase.description, "response isDraft")
			assertion.WithinDuration(response1.ModifiedAt.UTC().Truncate(time.Second), response.ModifiedAt.UTC(), time.Second, testCase.description, "response modifiedAt")
			assertion.Equal(response1.QuestionnaireId, response.QuestionnaireId, testCase.description, "response questionnaireID")
			assertion.Nil(response.Respondent, testCase.description, "anonymous questionnaire respondent")
			assertion.Equal(response1.ResponseId, response.ResponseId, testCase.description, "response responseID")
			assertion.Equal(response1.QuestionnaireId, response.QuestionnaireId, testCase.description, "response questionnaireID")
			assertion.WithinDuration(response1.SubmittedAt.UTC().Truncate(time.Second), response.SubmittedAt.UTC(), time.Second, testCase.description, "response submittedAt")
		}
	}
}

func TestDeleteResponse(t *testing.T) {
	t.Parallel()

	assertion := assert.New(t)

	type args struct {
		invalidResponseID bool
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
				invalidResponseID: false,
			},
		},
		{
			description: "invalid",
			args: args{
				invalidResponseID: true,
			},
			expect: expect{
				isErr: true,
			},
		},
	}

	for _, testCase := range testCases {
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
		var responseID int
		if !testCase.args.invalidResponseID {

			newResponse := sampleAnswersFor(t, questionnaireDetail.QuestionnaireId, false)
			e := echo.New()
			body, err := json.Marshal(questionnaire)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
			rec := httptest.NewRecorder()
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			ctx := e.NewContext(req, rec)
			response, err := q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, "userOne")
			require.NoError(t, err)

			responseID = response.ResponseId
		} else {
			responseID = 10000
			valid := true
			for valid {
				c := context.Background()
				_, err := IRespondent.GetRespondent(c, responseID)
				if err == model.ErrRecordNotFound {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting respondent")
				} else {
					responseID *= 10
				}
			}
		}

		e = echo.New()
		req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/responses/%d", responseID), nil)
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		err = r.DeleteResponse(ctx, responseID)

		if !testCase.expect.isErr {
			assertion.NoError(err, testCase.description, "no error")
		} else if testCase.expect.err != nil {
			assertion.Equal(true, errors.Is(err, testCase.expect.err), testCase.description, "errorIs")
		} else {
			assertion.Error(err, testCase.description, "any error")
		}

		c := context.Background()
		_, err = IRespondent.GetRespondent(c, responseID)

		if err == nil {
			assertion.Fail("response not deleted")
		} else if err != model.ErrRecordNotFound {
			assertion.Fail("unexpected error during getting respondent")
		}
	}
}

func TestEditResponse(t *testing.T) {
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
		invalidResponseID   bool
		questionnaireDetail openapi.QuestionnaireDetail
		isAnonymous         bool
		params              openapi.PostQuestionnaireResponseJSONRequestBody
		userID              string
		isTimeAfterDue      bool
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

	sampleResponse := sampleAnswersFor(t, questionnaireDetail.QuestionnaireId, false)
	answers := sampleResponse.Body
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
			description: "invalid edit to draft",
			args: args{
				questionnaireDetail: questionnaireDetail,
				params: openapi.PostQuestionnaireResponseJSONRequestBody{
					Body:    answers,
					IsDraft: true,
				},
				userID: userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
		{
			description: "invalid response id",
			args: args{
				questionnaireDetail: questionnaireDetail,
				invalidResponseID:   true,
				params:              sampleResponse,
				userID:              userOne,
			},
			expect: expect{
				isErr: true,
			},
		},
	}
	sampleResponse = sampleAnswersFor(t, questionnaireDetailAnonymous.QuestionnaireId, false)
	testCases = append(testCases, test{
		description: "valid anonymous",
		args: args{
			questionnaireDetail: questionnaireDetailAnonymous,
			isAnonymous:         true,
			params:              sampleResponse,
			userID:              userOne,
		},
	})

	sampleResponse = sampleAnswersFor(t, questionnaireDetailNoDue.QuestionnaireId, false)
	testCases = append(testCases, test{
		description: "questionnaire no due",
		args: args{
			questionnaireDetail: questionnaireDetailNoDue,
			params:              sampleResponse,
			userID:              userOne,
		},
	})

	testCases = append(testCases, test{
		description: "expired questionnaire",
		args: args{
			questionnaireDetail: questionnaireDetail,
			params:              sampleResponse,
			userID:              userOne,
			isTimeAfterDue:      true,
		},
		expect: expect{
			isErr: true,
		},
	})

	for _, testCase := range testCases {

		sampleResponse := sampleAnswersFor(t, testCase.args.questionnaireDetail.QuestionnaireId, false)
		e = echo.New()
		body, err = json.Marshal(sampleResponse)
		require.NoError(t, err)
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaires/%d/responses", testCase.args.questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		response, err := q.PostQuestionnaireResponse(ctx, testCase.args.questionnaireDetail.QuestionnaireId, sampleResponse, testCase.args.userID)
		require.NoError(t, err)

		var responseID int
		if !testCase.args.invalidResponseID {
			responseID = response.ResponseId
		} else {
			responseID = 10000
			valid := true
			for valid {
				c := context.Background()
				_, err := IRespondent.GetRespondent(c, responseID)
				if err == model.ErrRecordNotFound {
					valid = false
				} else if err != nil {
					assertion.Fail("unexpected error during getting respondent")
				} else {
					responseID *= 10
				}
			}
		}

		if testCase.args.isTimeAfterDue {
			c := context.Background()
			responseDueDateTime := null.Time{}
			responseDueDateTime.Valid = true
			responseDueDateTime.Time = time.Now().Add(-24 * time.Hour)
			err = IQuestionnaire.UpdateQuestionnaire(c, testCase.args.questionnaireDetail.Title, testCase.args.questionnaireDetail.Description, responseDueDateTime, convertResponseViewableBy(testCase.args.questionnaireDetail.ResponseViewableBy), testCase.args.questionnaireDetail.QuestionnaireId, testCase.args.questionnaireDetail.IsPublished, testCase.args.questionnaireDetail.IsAnonymous, testCase.args.questionnaireDetail.IsDuplicateAnswerAllowed)
			require.NoError(t, err)
		}

		var responseEditPost openapi.EditResponseJSONRequestBody
		responseEditPost.Body = testCase.args.params.Body
		responseEditPost.IsDraft = testCase.args.params.IsDraft
		responseEditPost.ResponseId = &responseID

		e = echo.New()
		body, err = json.Marshal(responseEditPost)
		require.NoError(t, err)
		req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/responses/%d", responseID), bytes.NewReader(body))
		rec = httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx = e.NewContext(req, rec)
		err = r.EditResponse(ctx, responseID, responseEditPost)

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

		e := echo.New()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/responses/%d", responseID), nil)
		rec := httptest.NewRecorder()
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		ctx := e.NewContext(req, rec)
		responseEdited, err := r.GetResponse(ctx, responseID)
		require.NoError(t, err)

		assertion.Equal(response.QuestionnaireId, responseEdited.QuestionnaireId, testCase.description, "questionnaireId")
		if testCase.args.isAnonymous {
			assertion.Nil(responseEdited.Respondent, testCase.description, "anonymous response with respondent")
		} else {
			assertion.Equal(response.Respondent, responseEdited.Respondent, testCase.description, "respondent")
		}
		assertion.Equal(response.ResponseId, responseEdited.ResponseId, testCase.description, "responseId")
		assertion.Equal(response.IsAnonymous, responseEdited.IsAnonymous, testCase.description, "isAnonymous")
		assertion.WithinDuration(response.SubmittedAt.UTC().Truncate(time.Second), responseEdited.SubmittedAt.UTC(), time.Second, testCase.description, "submittedAt")
		modifiedAtDiff := time.Since(responseEdited.ModifiedAt)
		assertion.True(modifiedAtDiff > -time.Second && modifiedAtDiff < time.Minute, testCase.description, "modifiedAt", responseEdited.ModifiedAt)

		actualResponseBody := make([]openapi.ResponseBody, len(testCase.args.params.Body))
		for i, body := range responseEditPost.Body {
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
		assertion.Equal(actualResponseBody, responseEdited.Body, testCase.description, "response body")
		assertion.Equal(responseEditPost.IsDraft, responseEdited.IsDraft, testCase.description, "response isDraft")

	}
}

func TestEditResponseWhitespaceRequiredAndSubmittedToDraftBadRequest(t *testing.T) {
	setupSampleQuestionnaire()
	e := echo.New()
	textLongQ := openapi.NewQuestion{Title: "Required TextLong", IsRequired: true}
	require.NoError(t, textLongQ.FromQuestionSettingsTextLong(openapi.QuestionSettingsTextLong{
		QuestionType: openapi.QuestionSettingsTextLongQuestionTypeTextLong,
	}))

	created, err := q.PostQuestionnaire(e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()), openapi.PostQuestionnaireJSONRequestBody{
		Admin:                    sampleAdmin,
		Description:              "desc",
		IsPublished:              true,
		IsDuplicateAnswerAllowed: true,
		ResponseViewableBy:       openapi.Anyone,
		Target:                   sampleTarget,
		Title:                    "edit response validation test",
		Questions:                []openapi.NewQuestion{textLongQ},
	})
	require.NoError(t, err)
	require.Len(t, created.Questions, 1)
	questionID := *created.Questions[0].QuestionId

	draftBody := openapi.NewResponseBody{QuestionId: questionID}
	require.NoError(t, draftBody.FromResponseBodyTextLong(openapi.ResponseBodyTextLong{
		QuestionType: "TextLong",
		Answer:       "initial draft",
	}))
	createdResp, err := q.PostQuestionnaireResponse(
		e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: true,
			Body:    []openapi.NewResponseBody{draftBody},
		},
		userOne,
	)
	require.NoError(t, err)

	wsBody := openapi.NewResponseBody{QuestionId: questionID}
	require.NoError(t, wsBody.FromResponseBodyTextLong(openapi.ResponseBodyTextLong{
		QuestionType: "TextLong",
		Answer:       " \t\n ",
	}))
	err = r.EditResponse(
		e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
		createdResp.ResponseId,
		openapi.EditResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{wsBody},
		},
	)
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)

	submitBody := openapi.NewResponseBody{QuestionId: questionID}
	require.NoError(t, submitBody.FromResponseBodyTextLong(openapi.ResponseBodyTextLong{
		QuestionType: "TextLong",
		Answer:       "submitted text",
	}))
	require.NoError(t, r.EditResponse(
		e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
		createdResp.ResponseId,
		openapi.EditResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{submitBody},
		},
	))

	txSpy := &countingTransaction{ITransaction: ITransaction}
	rSpy := NewResponse(IQuestionnaire, IRespondent, IResponse, NewQuestionStore(IQuestion, IOption, IScaleLabel, IValidation), txSpy, model.NewIdempotencyKey())
	err = rSpy.EditResponse(
		e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
		createdResp.ResponseId,
		openapi.EditResponseJSONRequestBody{
			IsDraft: true,
			Body:    []openapi.NewResponseBody{submitBody},
		},
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
	assert.Equal(t, 0, txSpy.calls)
}

func TestDeleteEmptyDraftAndEditDeleteUnpublishedAndConcurrentRace(t *testing.T) {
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
		IsDuplicateAnswerAllowed: true,
		ResponseViewableBy:       openapi.Anyone,
		Target:                   sampleTarget,
		Title:                    "response delete/unpublished/race test",
		Questions:                []openapi.NewQuestion{textQ},
	})
	require.NoError(t, err)
	qID := *created.Questions[0].QuestionId

	t.Run("DeleteResponse on empty draft succeeds without ErrNoRecordDeleted", func(t *testing.T) {
		emptyDraft, err := q.PostQuestionnaireResponse(
			e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
			created.QuestionnaireId,
			openapi.PostQuestionnaireResponseJSONRequestBody{IsDraft: true, Body: []openapi.NewResponseBody{}},
			userOne,
		)
		require.NoError(t, err)
		require.NoError(t, r.DeleteResponse(e.NewContext(httptest.NewRequest(http.MethodDelete, "/", nil), httptest.NewRecorder()), emptyDraft.ResponseId))
	})

	t.Run("EditResponse concurrent submit vs draft never overwrites submitted body with draft", func(t *testing.T) {
		draftResp, err := q.PostQuestionnaireResponse(
			e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
			created.QuestionnaireId,
			openapi.PostQuestionnaireResponseJSONRequestBody{IsDraft: true, Body: []openapi.NewResponseBody{}},
			userOne,
		)
		require.NoError(t, err)

		submitBody := openapi.NewResponseBody{QuestionId: qID}
		require.NoError(t, submitBody.FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "final committed answer"}))
		draftBody := openapi.NewResponseBody{QuestionId: qID}
		require.NoError(t, draftBody.FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "   "}))

		var wg sync.WaitGroup
		start := make(chan struct{})
		var submitErr, draftErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			submitErr = r.EditResponse(e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()), draftResp.ResponseId, openapi.EditResponseJSONRequestBody{
				IsDraft: false, Body: []openapi.NewResponseBody{submitBody},
			})
		}()
		go func() {
			defer wg.Done()
			<-start
			draftErr = r.EditResponse(e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()), draftResp.ResponseId, openapi.EditResponseJSONRequestBody{
				IsDraft: true, Body: []openapi.NewResponseBody{draftBody},
			})
		}()
		close(start)
		wg.Wait()

		require.NoError(t, submitErr)
		if draftErr != nil {
			var httpErr *echo.HTTPError
			require.ErrorAs(t, draftErr, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
		}

		finalResp, err := r.GetResponse(e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder()), draftResp.ResponseId)
		require.NoError(t, err)
		assert.False(t, finalResp.IsDraft)
		require.Len(t, finalResp.Body, 1)
		txt, err := finalResp.Body[0].AsResponseBodyText()
		require.NoError(t, err)
		assert.Equal(t, "final committed answer", txt.Answer)
	})

	t.Run("EditResponse and DeleteResponse fail with 405 when questionnaire becomes unpublished", func(t *testing.T) {
		draftResp, err := q.PostQuestionnaireResponse(
			e.NewContext(httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()),
			created.QuestionnaireId,
			openapi.PostQuestionnaireResponseJSONRequestBody{IsDraft: true, Body: []openapi.NewResponseBody{}},
			userOne,
		)
		require.NoError(t, err)

		require.NoError(t, q.EditQuestionnaire(
			e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()),
			created.QuestionnaireId,
			openapi.EditQuestionnaireJSONRequestBody{
				Title:                    created.Title,
				Description:              created.Description,
				ResponseViewableBy:       created.ResponseViewableBy,
				IsPublished:              false,
				IsAnonymous:              created.IsAnonymous,
				IsDuplicateAnswerAllowed: created.IsDuplicateAnswerAllowed,
				Questions:                created.Questions,
			},
		))

		submitBody := openapi.NewResponseBody{QuestionId: qID}
		require.NoError(t, submitBody.FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "blocked"}))
		var httpErr *echo.HTTPError
		err = r.EditResponse(e.NewContext(httptest.NewRequest(http.MethodPatch, "/", nil), httptest.NewRecorder()), draftResp.ResponseId, openapi.EditResponseJSONRequestBody{
			IsDraft: false, Body: []openapi.NewResponseBody{submitBody},
		})
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusMethodNotAllowed, httpErr.Code)

		err = r.DeleteResponse(e.NewContext(httptest.NewRequest(http.MethodDelete, "/", nil), httptest.NewRecorder()), draftResp.ResponseId)
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusMethodNotAllowed, httpErr.Code)
	})
}

func TestEditResponseConcurrentRevision(t *testing.T) {
	detail := createQuestionnaireFor(t, "revisionadmin", "revisionuser", true)
	initial, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId,
		sampleAnswersFor(t, detail.QuestionnaireId, false), "revisionuser")
	require.NoError(t, err)
	require.NotNil(t, initial.Revision)

	edit := changedAnswers(t, detail.QuestionnaireId)
	edit.Revision = initial.Revision
	results := make(chan error, 2)
	for range 2 {
		go func() {
			results <- r.EditResponse(newTestEchoContext(), initial.ResponseId, edit)
		}()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	requireHTTPStatus(t, second, http.StatusConflict)

	current, err := r.GetResponse(newTestEchoContext(), initial.ResponseId)
	require.NoError(t, err)
	require.NotNil(t, current.Revision)
	require.Equal(t, *initial.Revision+1, *current.Revision)
	edit.Revision = current.Revision
	require.NoError(t, r.EditResponse(newTestEchoContext(), initial.ResponseId, edit))
}

func TestInvalidAnswers(t *testing.T) {
	t.Parallel()
	id := postListQuestionnaire(t, newSampleQuestionnaire())
	responseID := postSampleResponse(t, id, userOne, false)
	valid := sampleAnswersFor(t, id, false)
	for _, tc := range []struct {
		name   string
		index  int
		change func(*openapi.NewResponseBody) error
	}{
		{"text too long", 0, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyText(openapi.ResponseBodyText{Answer: strings.Repeat("a", 101), QuestionType: "Text"})
		}},
		{"long text too long", 1, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyTextLong(openapi.ResponseBodyTextLong{Answer: strings.Repeat("a", 501), QuestionType: "TextLong"})
		}},
		{"number above maximum", 2, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyNumber(openapi.ResponseBodyNumber{Answer: 101.5, QuestionType: "Number"})
		}},
		{"unknown single choice", 3, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodySingleChoice(openapi.ResponseBodySingleChoice{Answer: "選択肢が存在しない", QuestionType: "SingleChoice"})
		}},
		{"unknown multiple choice", 4, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyMultipleChoice(openapi.ResponseBodyMultipleChoice{Answer: []string{"選択肢が存在しない"}, QuestionType: "MultipleChoice"})
		}},
		{"scale below minimum", 5, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyScale(openapi.ResponseBodyScale{Answer: 0, QuestionType: "Scale"})
		}},
		{"scale for text question", 0, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyScale(openapi.ResponseBodyScale{Answer: 1, QuestionType: "Scale"})
		}},
		{"scale for long text question", 1, func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyScale(openapi.ResponseBodyScale{Answer: 1, QuestionType: "Scale"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := valid
			invalid.Body = slices.Clone(valid.Body)
			require.NoError(t, tc.change(&invalid.Body[tc.index]))
			t.Run("post", func(t *testing.T) {
				_, err := q.PostQuestionnaireResponse(newTestEchoContext(), id, invalid, userOne)
				requireHTTPStatus(t, err, http.StatusBadRequest)
			})
			t.Run("edit", func(t *testing.T) {
				err := r.EditResponse(newTestEchoContext(), responseID, openapi.EditResponse{ResponseId: &responseID, Body: invalid.Body})
				requireHTTPStatus(t, err, http.StatusBadRequest)
			})
		})
	}
}

// staleDraftReader simulates a submission between the initial read and the
// transaction. LockRespondentForUpdate still reads the submitted row.
type staleDraftReader struct{ model.IRespondent }

func (s staleDraftReader) GetRespondentDetail(ctx context.Context, id int) (model.RespondentDetail, error) {
	detail, err := s.IRespondent.GetRespondentDetail(ctx, id)
	detail.SubmittedAt = null.Time{}
	return detail, err
}

func TestEditResponseRechecksDraftStatusUnderLock(t *testing.T) {
	t.Parallel()
	id := postListQuestionnaire(t, newSampleQuestionnaire())
	responseID := postSampleResponse(t, id, userOne, false)
	before, err := r.GetResponse(newTestEchoContext(), responseID)
	require.NoError(t, err)
	require.False(t, before.IsDraft)

	repos := dbRepos()
	repos.respondent = staleDraftReader{repos.respondent}
	editor := newQuestionnaireAPI(repos)
	err = editor.EditResponse(newTestEchoContext(), responseID, openapi.EditResponse{IsDraft: true, Body: []openapi.NewResponseBody{}})
	requireHTTPStatus(t, err, http.StatusBadRequest)

	after, err := r.GetResponse(newTestEchoContext(), responseID)
	require.NoError(t, err)
	assert.Equal(t, before, after)
}
