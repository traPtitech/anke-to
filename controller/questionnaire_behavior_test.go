package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/openapi"
)

func TestPostQuestionnaireRejectsMalformedQuestionSettingsBeforeWriting(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		description string
		settings    string
	}{
		{description: "missing question_type", settings: `"max_length": 10`},
		{description: "non-string question_type", settings: `"question_type": 1`},
		{description: "text max_length of wrong type", settings: `"question_type": "Text", "max_length": "ten"`},
		{description: "text max_length of zero", settings: `"question_type": "Text", "max_length": 0`},
		{description: "long text max_length of wrong type", settings: `"question_type": "TextLong", "max_length": "ten"`},
		{description: "long text max_length above int32", settings: `"question_type": "TextLong", "max_length": 2147483648`},
		{description: "number bound of wrong type", settings: `"question_type": "Number", "min_value": "zero"`},
		{description: "single choice options of wrong type", settings: `"question_type": "SingleChoice", "options": "A"`},
		{description: "multiple choice options of wrong type", settings: `"question_type": "MultipleChoice", "options": "A"`},
		{description: "scale bound of wrong type", settings: `"question_type": "Scale", "min_value": "one", "max_value": 5`},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			var question openapi.NewQuestion
			require.NoError(t, json.Unmarshal([]byte(`{"title":"q","description":"","is_required":false,`+tc.settings+`}`), &question))
			tx := &countingTransaction{ITransaction: ITransaction}
			controller := newTestQuestionnaireWithWebhook(&recordingWebhook{})
			controller.ITransaction = tx
			params := newSampleQuestionnaire()
			params.Questions = []openapi.NewQuestion{question}

			_, err := controller.PostQuestionnaire(newTestEchoContext(), params)

			requireHTTPStatus(t, err, http.StatusBadRequest)
			assert.Zero(t, tx.calls, "invalid input must be rejected before opening a transaction")
		})
	}
}

func TestNumberQuestionWithoutBoundsRoundTripsWithoutBounds(t *testing.T) {
	t.Parallel()
	var question openapi.NewQuestion
	require.NoError(t, json.Unmarshal([]byte(`{"title":"free number","description":"","is_required":false,"question_type":"Number"}`), &question))
	params := newSampleQuestionnaire()
	params.Questions = []openapi.NewQuestion{question}

	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })

	require.Len(t, detail.Questions, 1)
	settings, err := detail.Questions[0].AsQuestionSettingsNumber()
	require.NoError(t, err)
	assert.Nil(t, settings.MinValue)
	assert.Nil(t, settings.MaxValue)
}

func TestTextQuestionWithoutValidationRowHasNoMaxLength(t *testing.T) {
	t.Parallel()
	detail := createQuestionnaireFor(t, "flegacytext", "flegacytarget", true)
	insertRawQuestion(t, detail.QuestionnaireId, "Text")

	after, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)

	require.NoError(t, err)
	legacy := after.Questions[len(after.Questions)-1]
	settings, err := legacy.AsQuestionSettingsText()
	require.NoError(t, err)
	assert.Nil(t, settings.MaxLength, "legacy rows without validation are unconstrained")
}

type failingWebhook struct{ calls int }

func (w *failingWebhook) PostMessage(string) error {
	w.calls++
	return errors.New("traQ is down")
}

func TestPublicationSucceedsEvenIfNotificationFails(t *testing.T) {
	t.Parallel()
	webhook := &failingWebhook{}
	controller := newTestQuestionnaireWithWebhook(nil)
	controller.IWebhook = webhook
	params := newSampleQuestionnaire()
	params.Title = "notify-fails"
	params.IsPublished = false
	detail, err := controller.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })

	t.Run("create published", func(t *testing.T) {
		params := newSampleQuestionnaire()
		params.Title = "notify-fails-create"
		params.IsPublished = true
		created, err := controller.PostQuestionnaire(newTestEchoContext(), params)
		require.NoError(t, err, "a committed questionnaire must not be reported as failed")
		t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), created.QuestionnaireId) })
		assert.True(t, created.IsPublished)
	})

	t.Run("publish a draft", func(t *testing.T) {
		edit := postQuestionnaireParams2EditQuestionnaireParams(detail.QuestionnaireId, detail.Questions, params)
		edit.IsPublished = true
		require.NoError(t, controller.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, edit))
		after, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)
		require.NoError(t, err)
		assert.True(t, after.IsPublished)
	})

	assert.Equal(t, 2, webhook.calls, "each publication attempted one notification")
}

func TestMissingQuestionnaireIsNotFound(t *testing.T) {
	t.Parallel()
	const missing = 1 << 30
	ctx := newTestEchoContext()

	edit := postQuestionnaireParams2EditQuestionnaireParams(missing, nil, newSampleQuestionnaire())
	requireHTTPStatus(t, q.EditQuestionnaire(ctx, missing, edit), http.StatusNotFound)

	_, err := q.GetQuestionnaireMyRemindStatus(ctx, missing, "user")
	requireHTTPStatus(t, err, http.StatusNotFound)

	requireHTTPStatus(t, q.EditQuestionnaireMyRemindStatus(ctx, missing, "user", true), http.StatusNotFound)
}

func TestRemindStatusOfLiteralQuestionnaireUsesDatabase(t *testing.T) {
	t.Parallel()
	// Questionnaire values built without NewQuestionnaire (as handler tests do)
	// must still read reminder overrides from the database.
	detail := createQuestionnaireFor(t, "fliteral", "fliteraltarget", true)
	require.NoError(t, q.EditQuestionnaireMyRemindStatus(newTestEchoContext(), detail.QuestionnaireId, "fliteraltarget", false))
	literal := &Questionnaire{IQuestionnaire: IQuestionnaire}

	enabled, err := literal.GetQuestionnaireMyRemindStatus(newTestEchoContext(), detail.QuestionnaireId, "fliteraltarget")

	require.NoError(t, err)
	assert.False(t, enabled)
}

func TestGetQuestionnairesNormalizesFilters(t *testing.T) {
	t.Parallel()
	tag := "gqf" + uuid.NewString()[:8]
	admin := tag + "a"
	respondent := tag + "r"
	create := func(suffix string, published bool) openapi.QuestionnaireDetail {
		params := newSampleQuestionnaire()
		params.Title = tag + suffix
		params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}
		params.Target = openapi.UsersAndGroups{Users: []string{respondent}, Groups: []uuid.UUID{}}
		params.IsPublished = published
		due := time.Now().Add(24 * time.Hour).Truncate(time.Second)
		params.ResponseDueDateTime = &due
		detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
		require.NoError(t, err)
		t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
		return detail
	}
	open := create("open", true)
	closed := create("closed", true)
	draft := create("draft", false)
	require.NoError(t, q.CloseQuestionnaire(newTestEchoContext(), closed.QuestionnaireId))
	_, err := q.PostQuestionnaireResponse(newTestEchoContext(), open.QuestionnaireId, sampleAnswersFor(t, open.QuestionnaireId, true), respondent)
	require.NoError(t, err)

	list := func(user string, params openapi.GetQuestionnairesParams) map[int]openapi.QuestionnaireSummary {
		t.Helper()
		params.Search = &tag
		res, err := q.GetQuestionnaires(newTestEchoContext(), user, params)
		require.NoError(t, err)
		byID := map[int]openapi.QuestionnaireSummary{}
		for _, s := range res.Questionnaires {
			byID[s.QuestionnaireId] = s
		}
		return byID
	}
	ids := func(m map[int]openapi.QuestionnaireSummary) []int {
		out := []int{}
		for id := range m {
			out = append(out, id)
		}
		return out
	}

	testCases := []struct {
		description string
		user        string
		params      openapi.GetQuestionnairesParams
		want        []int
	}{
		{description: "default lists published only", user: respondent, want: []int{open.QuestionnaireId, closed.QuestionnaireId}},
		{description: "page 0 is treated as page 1", user: respondent, params: openapi.GetQuestionnairesParams{Page: ptr(0)}, want: []int{open.QuestionnaireId, closed.QuestionnaireId}},
		{description: "notOverDue hides closed questionnaires", user: respondent, params: openapi.GetQuestionnairesParams{NotOverDue: ptr(true)}, want: []int{open.QuestionnaireId}},
		{description: "isDraft lists the admin's drafts", user: admin, params: openapi.GetQuestionnairesParams{IsDraft: ptr(true)}, want: []int{draft.QuestionnaireId}},
		{description: "isDraft never exposes others' drafts", user: respondent, params: openapi.GetQuestionnairesParams{IsDraft: ptr(true)}, want: []int{}},
		{description: "onlyAdministratedByMe includes drafts", user: admin, params: openapi.GetQuestionnairesParams{OnlyAdministratedByMe: ptr(true)}, want: []int{open.QuestionnaireId, closed.QuestionnaireId, draft.QuestionnaireId}},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			assert.ElementsMatch(t, tc.want, ids(list(tc.user, tc.params)))
		})
	}

	t.Run("a saved draft response is flagged without counting as answered", func(t *testing.T) {
		summary := list(respondent, openapi.GetQuestionnairesParams{})[open.QuestionnaireId]
		assert.True(t, summary.HasMyDraft)
		assert.False(t, summary.HasMyResponse)
		assert.Nil(t, summary.RespondedDateTimeByMe)
	})
}

func TestAnswerTypeMustMatchQuestionType(t *testing.T) {
	t.Parallel()
	respondent := "fanswertype"
	detail := createQuestionnaireFor(t, "fanswertypea", respondent, true)

	// Sample question order: Text, TextArea, Number, SingleChoice, MultipleChoice, Scale.
	testCases := []struct {
		description string
		index       int
		answer      func(b *openapi.NewResponseBody) error
	}{
		{description: "number answer to a text question", index: 0, answer: func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyNumber(openapi.ResponseBodyNumber{QuestionType: "Number", Answer: 1})
		}},
		{description: "text answer to a scale question", index: 5, answer: func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "1"})
		}},
		{description: "text-long answer typed as text", index: 1, answer: func(b *openapi.NewResponseBody) error {
			return b.FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "x"})
		}},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			answers := sampleAnswersFor(t, detail.QuestionnaireId, false)
			id := answers.Body[tc.index].QuestionId
			require.NoError(t, tc.answer(&answers.Body[tc.index]))
			answers.Body[tc.index].QuestionId = id

			_, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, answers, respondent)

			requireHTTPStatus(t, err, http.StatusBadRequest)
			assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId))
		})
	}
}

func TestAnsweringScaleQuestionWithMissingLabelIsServerError(t *testing.T) {
	t.Parallel()
	respondent := "fnolabel"
	params := newSampleQuestionnaire()
	params.Title = "no-label"
	params.Questions = nil
	params.Target = openapi.UsersAndGroups{Users: []string{respondent}, Groups: []uuid.UUID{}}
	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
	questionID := insertRawQuestion(t, detail.QuestionnaireId, "LinearScale")
	var body openapi.NewResponseBody
	require.NoError(t, body.FromResponseBodyScale(openapi.ResponseBodyScale{QuestionType: "Scale", Answer: 1}))
	body.QuestionId = questionID

	_, err = q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, openapi.NewResponse{Body: []openapi.NewResponseBody{body}}, respondent)

	// The stored questionnaire is broken, not the request.
	requireHTTPStatus(t, err, http.StatusInternalServerError)
	assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId))
}

func TestResponseToQuestionWithUnknownStoredTypeIsServerError(t *testing.T) {
	t.Parallel()
	const respondent = "unknowntype_resp"
	params := newSampleQuestionnaire()
	params.Title = "unknown-type"
	params.Questions = nil
	params.Target = openapi.UsersAndGroups{Users: []string{respondent}, Groups: []uuid.UUID{}}
	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
	questionID := insertRawQuestion(t, detail.QuestionnaireId, "Bogus")
	var body openapi.NewResponseBody
	require.NoError(t, body.FromResponseBodyText(openapi.ResponseBodyText{QuestionType: "Text", Answer: "x"}))
	body.QuestionId = questionID

	_, err = q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, openapi.NewResponse{Body: []openapi.NewResponseBody{body}}, respondent)

	// 回答者には直せない、保存済みの設問の不整合なのでサーバーエラーとして扱う
	requireHTTPStatus(t, err, http.StatusInternalServerError)
	assert.Empty(t, storedResponsesOf(t, respondent, detail.QuestionnaireId))
}

func TestResponseViewableByConversionRoundTripsAndFailsClosed(t *testing.T) {
	t.Parallel()
	for _, shareType := range []openapi.ResShareType{openapi.Admins, openapi.Respondents, openapi.Anyone} {
		t.Run(string(shareType), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, shareType, convertResSharedTo(convertResponseViewableBy(shareType)))
		})
	}
	t.Run("unknown stored value is shown as admins-only", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, openapi.Admins, convertResSharedTo("bogus"))
	})
}
