package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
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
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	body := newSampleQuestionnaire()
	body.IsAnonymous = true
	anon := createSampleQuestionnaire(t, body).QuestionnaireId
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

func assertResponse(t *testing.T, id int, anonymous bool, want openapi.NewResponse, got openapi.Response) {
	t.Helper()
	assert.Equal(t, id, got.QuestionnaireId)
	assert.Equal(t, anonymous, got.IsAnonymous)
	if anonymous {
		assert.Nil(t, got.Respondent)
	} else {
		require.NotNil(t, got.Respondent)
		assert.Equal(t, userOne, *got.Respondent)
	}
	assert.Equal(t, want.IsDraft, got.IsDraft)
	assert.Equal(t, want.IsDraft, got.SubmittedAt.IsZero())
	assert.NotZero(t, got.ModifiedAt)
	expected, err := json.Marshal(want.Body)
	require.NoError(t, err)
	actual, err := json.Marshal(got.Body)
	require.NoError(t, err)
	assert.JSONEq(t, string(expected), string(actual))
}

func expireQuestionnaire(t *testing.T, id int) {
	t.Helper()
	require.NoError(t, IQuestionnaire.UpdateQuestionnaireLimit(t.Context(), id, null.TimeFrom(time.Now().Add(-24*time.Hour))))
}

func TestGetResponse(t *testing.T) {
	t.Parallel()
	for _, anonymous := range []bool{false, true} {
		t.Run(fmt.Sprintf("anonymous=%t", anonymous), func(t *testing.T) {
			p := newSampleQuestionnaire()
			p.IsAnonymous = anonymous
			id := createSampleQuestionnaire(t, p).QuestionnaireId
			answers := sampleAnswersFor(t, id, false)
			posted, err := q.PostQuestionnaireResponse(newTestEchoContext(), id, answers, userOne)
			require.NoError(t, err)
			got, err := r.GetResponse(newTestEchoContext(), posted.ResponseId)
			require.NoError(t, err)
			assert.Equal(t, posted, got)
			assertResponse(t, id, anonymous, answers, got)
		})
	}
	_, err := r.GetResponse(newTestEchoContext(), 1<<30)
	requireHTTPStatus(t, err, http.StatusNotFound)
}

func TestDeleteResponse(t *testing.T) {
	t.Parallel()
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	responseID := postSampleResponse(t, id, userOne, false)
	require.NoError(t, r.DeleteResponse(newTestEchoContext(), responseID))
	_, err := IRespondent.GetRespondent(t.Context(), responseID)
	require.ErrorIs(t, err, model.ErrRecordNotFound)
	requireHTTPStatus(t, r.DeleteResponse(newTestEchoContext(), responseID), http.StatusNotFound)
}

func TestEditResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                             string
		anonymous, noDue, draft, expired bool
		wantError                        int
	}{
		{name: "submitted"},
		{name: "anonymous", anonymous: true},
		{name: "no deadline", noDue: true},
		{name: "submitted to draft", draft: true, wantError: http.StatusBadRequest},
		{name: "expired", expired: true, wantError: http.StatusMethodNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newSampleQuestionnaire()
			p.IsAnonymous = tc.anonymous
			if !tc.noDue {
				p.ResponseDueDateTime = new(time.Now().Add(24 * time.Hour))
			}
			id := createSampleQuestionnaire(t, p).QuestionnaireId
			responseID := postSampleResponse(t, id, userOne, false)
			if tc.expired {
				expireQuestionnaire(t, id)
			}
			answers := sampleAnswersFor(t, id, tc.draft)
			require.NoError(t, answers.Body[0].FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "変更後"}))
			edit := openapi.EditResponse{ResponseId: &responseID, Body: answers.Body, IsDraft: tc.draft}
			err := r.EditResponse(newTestEchoContext(), responseID, edit)
			if tc.wantError != 0 {
				requireHTTPStatus(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			got, err := r.GetResponse(newTestEchoContext(), responseID)
			require.NoError(t, err)
			assert.Equal(t, responseID, got.ResponseId)
			assertResponse(t, id, tc.anonymous, answers, got)
		})
	}
	requireHTTPStatus(t, r.EditResponse(newTestEchoContext(), 1<<30, openapi.EditResponse{}), http.StatusNotFound)
}

func TestEditResponseWhitespaceRequiredAndSubmittedToDraftBadRequest(t *testing.T) {
	textLongQ := openapi.NewQuestion{Title: "Required TextLong", IsRequired: true}
	require.NoError(t, textLongQ.FromQuestionSettingsTextLong(openapi.QuestionSettingsTextLong{
		QuestionType: openapi.QuestionSettingsTextLongQuestionTypeTextLong,
	}))

	created, err := q.PostQuestionnaire(newTestEchoContext(), openapi.PostQuestionnaireJSONRequestBody{
		Admin:                    sampleMembers(userOne),
		Description:              "desc",
		IsPublished:              true,
		IsDuplicateAnswerAllowed: true,
		ResponseViewableBy:       openapi.Anyone,
		Target:                   sampleMembers(userThree),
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
		newTestEchoContext(),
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
		newTestEchoContext(),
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
		newTestEchoContext(),
		createdResp.ResponseId,
		openapi.EditResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{submitBody},
		},
	))

	txSpy := &countingTransaction{ITransaction: ITransaction}
	rSpy := NewResponse(IQuestionnaire, IRespondent, IResponse, NewQuestionStore(IQuestion, IOption, IScaleLabel, IValidation), txSpy, model.NewIdempotencyKey())
	err = rSpy.EditResponse(
		newTestEchoContext(),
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

	textQ := openapi.NewQuestion{Title: "Required Text", IsRequired: true}
	require.NoError(t, textQ.FromQuestionSettingsText(openapi.QuestionSettingsText{
		QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
	}))

	created, err := q.PostQuestionnaire(newTestEchoContext(), openapi.PostQuestionnaireJSONRequestBody{
		Admin:                    sampleMembers(userOne),
		Description:              "desc",
		IsPublished:              true,
		IsDuplicateAnswerAllowed: true,
		ResponseViewableBy:       openapi.Anyone,
		Target:                   sampleMembers(userThree),
		Title:                    "response delete/unpublished/race test",
		Questions:                []openapi.NewQuestion{textQ},
	})
	require.NoError(t, err)
	qID := *created.Questions[0].QuestionId

	t.Run("DeleteResponse on empty draft succeeds without ErrNoRecordDeleted", func(t *testing.T) {
		emptyDraft, err := q.PostQuestionnaireResponse(
			newTestEchoContext(),
			created.QuestionnaireId,
			openapi.PostQuestionnaireResponseJSONRequestBody{IsDraft: true, Body: []openapi.NewResponseBody{}},
			userOne,
		)
		require.NoError(t, err)
		require.NoError(t, r.DeleteResponse(newTestEchoContext(), emptyDraft.ResponseId))
	})

	t.Run("EditResponse concurrent submit vs draft never overwrites submitted body with draft", func(t *testing.T) {
		draftResp, err := q.PostQuestionnaireResponse(
			newTestEchoContext(),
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
			submitErr = r.EditResponse(newTestEchoContext(), draftResp.ResponseId, openapi.EditResponseJSONRequestBody{
				IsDraft: false, Body: []openapi.NewResponseBody{submitBody},
			})
		}()
		go func() {
			defer wg.Done()
			<-start
			draftErr = r.EditResponse(newTestEchoContext(), draftResp.ResponseId, openapi.EditResponseJSONRequestBody{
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

		finalResp, err := r.GetResponse(newTestEchoContext(), draftResp.ResponseId)
		require.NoError(t, err)
		assert.False(t, finalResp.IsDraft)
		require.Len(t, finalResp.Body, 1)
		txt, err := finalResp.Body[0].AsResponseBodyText()
		require.NoError(t, err)
		assert.Equal(t, "final committed answer", txt.Answer)
	})

	t.Run("EditResponse and DeleteResponse fail with 405 when questionnaire becomes unpublished", func(t *testing.T) {
		draftResp, err := q.PostQuestionnaireResponse(
			newTestEchoContext(),
			created.QuestionnaireId,
			openapi.PostQuestionnaireResponseJSONRequestBody{IsDraft: true, Body: []openapi.NewResponseBody{}},
			userOne,
		)
		require.NoError(t, err)

		require.NoError(t, q.EditQuestionnaire(
			newTestEchoContext(),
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
		err = r.EditResponse(newTestEchoContext(), draftResp.ResponseId, openapi.EditResponseJSONRequestBody{
			IsDraft: false, Body: []openapi.NewResponseBody{submitBody},
		})
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusMethodNotAllowed, httpErr.Code)

		err = r.DeleteResponse(newTestEchoContext(), draftResp.ResponseId)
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
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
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
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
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

// staleDeadlineReader returns the pre-expiry state only for the initial check.
// LockQuestionnaireForUpdate still reads the expired deadline from the database.
type staleDeadlineReader struct{ model.IQuestionnaire }

func (staleDeadlineReader) GetQuestionnaireLimit(context.Context, int) (null.Time, error) {
	return null.Time{}, nil
}

func (staleDeadlineReader) GetQuestionnaireLimitByResponseID(context.Context, int) (null.Time, error) {
	return null.Time{}, nil
}

func TestResponseWritesRecheckDeadlineUnderLock(t *testing.T) {
	t.Parallel()
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	responseID := postSampleResponse(t, id, userOne, false)
	before, err := r.GetResponse(newTestEchoContext(), responseID)
	require.NoError(t, err)
	expireQuestionnaire(t, id)

	repos := dbRepos()
	repos.questionnaire = staleDeadlineReader{repos.questionnaire}
	api := newQuestionnaireAPI(repos)

	t.Run("post", func(t *testing.T) {
		_, err := api.PostQuestionnaireResponse(newTestEchoContext(), id, sampleAnswersFor(t, id, false), userTwo)
		requireHTTPStatus(t, err, http.StatusUnprocessableEntity)
		assert.Empty(t, storedResponsesOf(t, userTwo, id))
	})

	t.Run("edit", func(t *testing.T) {
		err := api.EditResponse(newTestEchoContext(), responseID, changedAnswers(t, id))
		requireHTTPStatus(t, err, http.StatusMethodNotAllowed)
		after, err := r.GetResponse(newTestEchoContext(), responseID)
		require.NoError(t, err)
		assert.Equal(t, before, after)
	})
}
