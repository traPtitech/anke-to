package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

type repoFailure struct {
	step   string
	err    error
	status int
}

func (f repoFailure) name() string {
	if errors.Is(f.err, model.ErrRecordNotFound) {
		return fmt.Sprintf("%s not found -> %d", f.step, f.status)
	}
	return fmt.Sprintf("%s fails -> %d", f.step, f.status)
}

func internalError(steps ...string) []repoFailure {
	failures := make([]repoFailure, 0, len(steps))
	for _, step := range steps {
		failures = append(failures, repoFailure{step: step, err: errInjected, status: http.StatusInternalServerError})
	}
	return failures
}

func notFound(steps ...string) []repoFailure {
	failures := make([]repoFailure, 0, len(steps))
	for _, step := range steps {
		failures = append(failures, repoFailure{step: step, err: model.ErrRecordNotFound, status: http.StatusNotFound})
	}
	return failures
}

func storedResponsesOf(t *testing.T, user string, questionnaireID int) []model.RespondentInfo {
	t.Helper()
	infos, err := IRespondent.GetRespondentInfos(context.Background(), user, questionnaireID)
	require.NoError(t, err)
	return infos
}

func TestPostQuestionnaireResponseRepositoryFailureStoresNothing(t *testing.T) {
	t.Parallel()

	failures := append(
		internalError(
			"GetResponseReadPrivilegeInfoByQuestionnaireID",
			"GetQuestionnaireLimit",
			"LockQuestionnaireForUpdate",
			"GetQuestions",
			"GetValidations",
			"GetOptions",
			"GetScaleLabels",
			"InsertRespondent",
			"InsertResponses",
		),
		notFound(
			"GetResponseReadPrivilegeInfoByQuestionnaireID",
			"GetQuestionnaireLimit",
			"LockQuestionnaireForUpdate",
		)...,
	)
	for i, f := range failures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			respondent := fmt.Sprintf("fpr%d", i)
			detail := createQuestionnaireFor(t, fmt.Sprintf("fpra%d", i), respondent, true)
			plan := failOn().failWith(f.step, f.err)
			controller, _ := newFaultyControllers(plan, &recordingWebhook{})

			_, err := controller.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent)

			requireHTTPStatus(t, err, f.status)
			require.True(t, plan.triggered())
			assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), "neither respondent nor answers may be stored")
		})
	}

	t.Run("failure to reload the committed response returns 500 although it was stored", func(t *testing.T) {
		t.Parallel()
		respondent := "fprreload"
		detail := createQuestionnaireFor(t, "fprareload", respondent, true)
		controller, _ := newFaultyControllers(failOn("GetRespondentDetail"), &recordingWebhook{})

		_, err := controller.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent)

		requireHTTPStatus(t, err, http.StatusInternalServerError)
		assert.Len(t, storedResponsesOf(t, respondent, detail.QuestionnaireId), 1)
	})
}

// changedAnswers returns a submission whose text answer differs from the sample.
func changedAnswers(t *testing.T, questionnaireID int) openapi.EditResponseJSONRequestBody {
	t.Helper()
	answers := sampleAnswersFor(t, questionnaireID, false)
	require.NoError(t, answers.Body[0].FromResponseBodyText(openapi.ResponseBodyText{Answer: "changed", QuestionType: "Text"}))
	questions, err := IQuestion.GetQuestions(context.Background(), questionnaireID)
	require.NoError(t, err)
	answers.Body[0].QuestionId = questions[0].ID
	return openapi.EditResponseJSONRequestBody{Body: answers.Body, IsDraft: false}
}

// Another request submits the draft after the initial read but before the row lock.
type staleRespondentRead struct {
	model.IRespondent
	draft model.RespondentDetail
}

func (r staleRespondentRead) GetRespondentDetail(context.Context, int) (model.RespondentDetail, error) {
	return r.draft, nil
}

func TestEditResponseRechecksDraftAfterLock(t *testing.T) {
	t.Parallel()
	detail := createQuestionnaireFor(t, "staleAdmin", "staleUser", true)
	answers := sampleAnswersFor(t, detail.QuestionnaireId, true)
	draft, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, answers, "staleUser")
	require.NoError(t, err)
	initial, err := IRespondent.GetRespondentDetail(t.Context(), draft.ResponseId)
	require.NoError(t, err)
	_, controller := newFaultyControllers(failOn(), &recordingWebhook{})
	require.NoError(t, controller.EditResponse(newTestEchoContext(), draft.ResponseId, changedAnswers(t, detail.QuestionnaireId)))

	controller.respondents = staleRespondentRead{IRespondent: controller.respondents, draft: initial}
	edit := openapi.EditResponseJSONRequestBody{IsDraft: true, Body: answers.Body}
	requireHTTPStatus(t, controller.EditResponse(newTestEchoContext(), draft.ResponseId, edit), http.StatusBadRequest)
	edit.Revision = &initial.Revision
	requireHTTPStatus(t, controller.EditResponse(newTestEchoContext(), draft.ResponseId, edit), http.StatusConflict)

	stored, err := q.GetResponse(newTestEchoContext(), draft.ResponseId)
	require.NoError(t, err)
	assert.False(t, stored.IsDraft)
	text, err := stored.Body[0].AsResponseBodyText()
	require.NoError(t, err)
	assert.Equal(t, "changed", text.Answer)
}

func TestEditResponseRepositoryFailureKeepsOriginalAnswers(t *testing.T) {
	t.Parallel()

	failures := append(
		internalError(
			"GetQuestionnaireLimitByResponseID",
			"GetRespondentDetail",
			"GetResponseReadPrivilegeInfoByQuestionnaireID",
			"LockQuestionnaireForUpdate",
			"LockRespondentForUpdate",
			"GetQuestions",
			"GetValidations",
			"DeleteResponse",
			"UpdateSubmittedAt",
			"UpdateModifiedAt",
			"InsertResponses",
		),
		notFound(
			"GetQuestionnaireLimitByResponseID",
			"GetRespondentDetail",
			"GetResponseReadPrivilegeInfoByQuestionnaireID",
			"LockQuestionnaireForUpdate",
			"LockRespondentForUpdate",
		)...,
	)
	for i, f := range failures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			respondent := fmt.Sprintf("fer%d", i)
			detail := createQuestionnaireFor(t, fmt.Sprintf("fera%d", i), respondent, true)
			// Start from a draft so that submitting it also exercises UpdateSubmittedAt.
			draft, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, true), respondent)
			require.NoError(t, err)
			plan := failOn().failWith(f.step, f.err)
			_, controller := newFaultyControllers(plan, &recordingWebhook{})

			err = controller.EditResponse(newTestEchoContext(), draft.ResponseId, changedAnswers(t, detail.QuestionnaireId))

			requireHTTPStatus(t, err, f.status)
			require.True(t, plan.triggered())
			stored, err := q.GetResponse(newTestEchoContext(), draft.ResponseId)
			require.NoError(t, err)
			assert.Equal(t, draft, stored, "answers, draft state and timestamps must be unchanged")
		})
	}

	t.Run("the same edit succeeds without faults", func(t *testing.T) {
		t.Parallel()
		respondent := "ferok"
		detail := createQuestionnaireFor(t, "feraok", respondent, true)
		draft, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, true), respondent)
		require.NoError(t, err)
		_, controller := newFaultyControllers(failOn(), &recordingWebhook{})

		require.NoError(t, controller.EditResponse(newTestEchoContext(), draft.ResponseId, changedAnswers(t, detail.QuestionnaireId)))

		stored, err := q.GetResponse(newTestEchoContext(), draft.ResponseId)
		require.NoError(t, err)
		assert.False(t, stored.IsDraft)
		text, err := stored.Body[0].AsResponseBodyText()
		require.NoError(t, err)
		assert.Equal(t, "changed", text.Answer)
	})
}

func TestDeleteResponseRepositoryFailureKeepsResponse(t *testing.T) {
	t.Parallel()

	failures := append(
		internalError(
			"GetRespondent",
			"LockQuestionnaireForUpdate",
			"LockRespondentForUpdate",
			"DeleteRespondent",
			"DeleteResponse",
		),
		notFound(
			"GetRespondent",
			"LockQuestionnaireForUpdate",
			"LockRespondentForUpdate",
		)...,
	)
	for i, f := range failures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			respondent := fmt.Sprintf("fdr%d", i)
			detail := createQuestionnaireFor(t, fmt.Sprintf("fdra%d", i), respondent, true)
			response, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent)
			require.NoError(t, err)
			plan := failOn().failWith(f.step, f.err)
			_, controller := newFaultyControllers(plan, &recordingWebhook{})

			err = controller.DeleteResponse(newTestEchoContext(), response.ResponseId)

			requireHTTPStatus(t, err, f.status)
			require.True(t, plan.triggered())
			stored, err := q.GetResponse(newTestEchoContext(), response.ResponseId)
			require.NoError(t, err, "the respondent row must survive (deletion rolled back)")
			assert.Equal(t, response, stored, "the answers must survive as well")
		})
	}
}

func TestResponseReadsPropagateRepositoryErrors(t *testing.T) {
	t.Parallel()
	respondent := "frread"
	detail := createQuestionnaireFor(t, "frreada", respondent, true)
	response, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent)
	require.NoError(t, err)

	t.Run("GetResponse returns 500 when the respondent lookup fails", func(t *testing.T) {
		t.Parallel()
		_, controller := newFaultyControllers(failOn("GetRespondentDetail"), &recordingWebhook{})
		_, err := controller.GetResponse(newTestEchoContext(), response.ResponseId)
		requireHTTPStatus(t, err, http.StatusInternalServerError)
	})

	t.Run("GetMyResponses returns 500 when the grouped lookup fails", func(t *testing.T) {
		t.Parallel()
		_, controller := newFaultyControllers(failOn("GetMyResponseGroups"), &recordingWebhook{})
		res, err := controller.GetMyResponses(newTestEchoContext(), openapi.GetMyResponsesParams{}, respondent)
		requireHTTPStatus(t, err, http.StatusInternalServerError)
		assert.Empty(t, res.ResponseGroups)
	})

	streamFailures := []repoFailure{
		{step: "StreamRespondentDetails", err: errInjected, status: http.StatusInternalServerError},
		{step: "StreamRespondentDetails", err: model.ErrRecordNotFound, status: http.StatusNotFound},
	}
	for _, f := range streamFailures {
		t.Run("GetQuestionnaireResponses: "+f.name(), func(t *testing.T) {
			t.Parallel()
			controller, _ := newFaultyControllers(failOn().failWith(f.step, f.err), &recordingWebhook{})
			res, err := controller.GetQuestionnaireResponses(newTestEchoContext(), detail.QuestionnaireId, openapi.GetQuestionnaireResponsesParams{}, respondent)
			requireHTTPStatus(t, err, f.status)
			assert.Empty(t, res)
		})
	}

	t.Run("StreamQuestionnaireResponses stops at and returns the consumer's error", func(t *testing.T) {
		t.Parallel()
		second, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), "frread2")
		require.NoError(t, err)
		require.NotEqual(t, response.ResponseId, second.ResponseId)
		errClientGone := errors.New("client disconnected")
		yielded := 0

		err = q.StreamQuestionnaireResponses(newTestEchoContext(), detail.QuestionnaireId, openapi.GetQuestionnaireResponsesParams{}, respondent, func(openapi.Response) error {
			yielded++
			return errClientGone
		})

		assert.ErrorIs(t, err, errClientGone)
		assert.Equal(t, 1, yielded, "streaming must stop after the first consumer error")
	})
}

// insertCorruptedResponse stores a submitted response whose rows cannot be
// rendered, bypassing request validation as legacy data or manual edits could.
func insertCorruptedResponse(t *testing.T, questionnaireID int, user string, corrupt func(questions []model.Questions) []*model.ResponseMeta) int {
	t.Helper()
	ctx := context.Background()
	questions, err := IQuestion.GetQuestions(ctx, questionnaireID)
	require.NoError(t, err)
	responseID, err := IRespondent.InsertRespondent(ctx, user, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	require.NoError(t, IResponse.InsertResponses(ctx, responseID, corrupt(questions)))
	return responseID
}

func TestResponseReadsFailClosedOnCorruptedAnswers(t *testing.T) {
	t.Parallel()

	// Sample question order: Text, TextArea, Number, MultipleChoice(single), Checkbox, LinearScale.
	testCases := []struct {
		description string
		corrupt     func(questions []model.Questions) []*model.ResponseMeta
	}{
		{
			description: "non-numeric number answer",
			corrupt: func(qs []model.Questions) []*model.ResponseMeta {
				return []*model.ResponseMeta{{QuestionID: qs[2].ID, Data: "abc"}}
			},
		},
		{
			description: "non-integer scale answer",
			corrupt: func(qs []model.Questions) []*model.ResponseMeta {
				return []*model.ResponseMeta{{QuestionID: qs[5].ID, Data: "1.5"}}
			},
		},
		{
			description: "two answers to a single-choice question",
			corrupt: func(qs []model.Questions) []*model.ResponseMeta {
				return []*model.ResponseMeta{{QuestionID: qs[3].ID, Data: "選択肢A"}, {QuestionID: qs[3].ID, Data: "選択肢B"}}
			},
		},
	}
	for i, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			user := fmt.Sprintf("fcr%d", i)
			detail := createQuestionnaireFor(t, fmt.Sprintf("fcra%d", i), user, true)
			responseID := insertCorruptedResponse(t, detail.QuestionnaireId, user, tc.corrupt)

			_, err := q.GetResponse(newTestEchoContext(), responseID)
			requireHTTPStatus(t, err, http.StatusInternalServerError)

			ids := []int{detail.QuestionnaireId}
			_, err = q.GetMyResponses(newTestEchoContext(), openapi.GetMyResponsesParams{QuestionnaireIDs: &ids}, user)
			requireHTTPStatus(t, err, http.StatusInternalServerError)

			res, err := q.GetQuestionnaireResponses(newTestEchoContext(), detail.QuestionnaireId, openapi.GetQuestionnaireResponsesParams{}, user)
			requireHTTPStatus(t, err, http.StatusInternalServerError)
			assert.Empty(t, res)
		})
	}
}
