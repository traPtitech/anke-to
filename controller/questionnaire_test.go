package controller

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq"
	"github.com/traPtitech/anke-to/traq/mock_traq"
	"go.uber.org/mock/gomock"
)

const (
	userOne   = "userOne"
	userTwo   = "userTwo"
	userThree = "userThree"
	userFour  = "userFour"
	userFive  = "userFive"
)

type recordingWebhook struct {
	messages []string
}

func (w *recordingWebhook) PostMessage(message string) error {
	w.messages = append(w.messages, message)
	return nil
}

func newTestQuestionnaireWithWebhook(webhook traq.IWebhook) *questionnaireAPI {
	repos := dbRepos()
	repos.webhook = webhook
	return newQuestionnaireAPI(repos)
}

func sampleMembers(user string) openapi.UsersAndGroups {
	return openapi.UsersAndGroups{Users: []string{user}, Groups: []uuid.UUID{}}
}

func newSampleQuestionnaire() openapi.NewQuestionnaire {
	questions := []openapi.NewQuestion{
		{Title: "質問（テキスト）", IsRequired: true},
		{Title: "質問（ロングテキスト）", IsRequired: true},
		{Title: "質問（数値）", IsRequired: true},
		{Title: "質問（単一選択）", IsRequired: true},
		{Title: "質問（複数選択）", IsRequired: true},
		{Title: "質問（スケール）", IsRequired: true},
	}
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	options := []string{"選択肢A", "選択肢B", "選択肢C", "選択肢D"}
	must(questions[0].FromQuestionSettingsText(openapi.QuestionSettingsText{QuestionType: "Text", MaxLength: new(100)}))
	must(questions[1].FromQuestionSettingsTextLong(openapi.QuestionSettingsTextLong{QuestionType: "TextLong", MaxLength: new(500)}))
	must(questions[2].FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{QuestionType: "Number", MinValue: new(0.5), MaxValue: new(100.5)}))
	must(questions[3].FromQuestionSettingsSingleChoice(openapi.QuestionSettingsSingleChoice{QuestionType: "SingleChoice", Options: options}))
	must(questions[4].FromQuestionSettingsMultipleChoice(openapi.QuestionSettingsMultipleChoice{QuestionType: "MultipleChoice", Options: options}))
	must(questions[5].FromQuestionSettingsScale(openapi.QuestionSettingsScale{QuestionType: "Scale", MinValue: 1, MaxValue: 10, MinLabel: new("最小値"), MaxLabel: new("最大値")}))
	return openapi.NewQuestionnaire{
		Admin: sampleMembers(userOne), Target: sampleMembers(userThree),
		Title: "第1回集会らん☆ぷろ募集アンケート", Description: "第1回集会らん☆ぷろ参加者募集",
		IsDuplicateAnswerAllowed: true, IsPublished: true, ResponseViewableBy: "anyone", Questions: questions,
	}
}

func newQuestion2Question(questionID *int, createdAt *time.Time, newQuestion openapi.NewQuestion) (openapi.Question, error) {
	data, err := json.Marshal(newQuestion)
	if err != nil {
		return openapi.Question{}, err
	}
	var question openapi.Question
	if err := json.Unmarshal(data, &question); err != nil {
		return openapi.Question{}, err
	}
	question.QuestionId = questionID
	question.CreatedAt = createdAt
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

type questionnaireCase struct {
	name      string
	change    func(*openapi.NewQuestionnaire)
	wantError int
}

func questionnaireCases(t *testing.T) []questionnaireCase {
	t.Helper()
	future := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	questions := newSampleQuestionnaire().Questions
	invalidNumber, invalidScale := questions[2], questions[5]
	require.NoError(t, invalidNumber.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{QuestionType: "Number", MinValue: new(100.5), MaxValue: new(0.5)}))
	require.NoError(t, invalidScale.FromQuestionSettingsScale(openapi.QuestionSettingsScale{QuestionType: "Scale", MinValue: 10, MaxValue: 1, MinLabel: new("最小値"), MaxLabel: new("最大値")}))
	type form = openapi.NewQuestionnaire
	return []questionnaireCase{
		{"default", func(*form) {}, 0},
		{"deadline", func(p *form) { p.ResponseDueDateTime = &future }, 0},
		{"expired", func(p *form) { p.ResponseDueDateTime = new(time.Now().Add(-24 * time.Hour)) }, http.StatusBadRequest},
		{"just expired", func(p *form) { p.ResponseDueDateTime = new(time.Now().Add(-3 * time.Second)) }, http.StatusBadRequest},
		{"empty title", func(p *form) { p.Title = "" }, http.StatusBadRequest},
		{"long title", func(p *form) { p.Title = strings.Repeat("a", 1025) }, http.StatusBadRequest},
		{"admins", func(p *form) { p.ResponseViewableBy = "admins" }, 0},
		{"respondents", func(p *form) { p.ResponseViewableBy = "respondents" }, 0},
		{"unknown visibility defaults to admins", func(p *form) { p.ResponseViewableBy = "invalid" }, 0},
		{"no admin", func(p *form) { p.Admin = openapi.UsersAndGroups{} }, http.StatusBadRequest},
		{"single submission", func(p *form) { p.IsDuplicateAnswerAllowed = false }, 0},
		{"anonymous", func(p *form) { p.IsAnonymous = true }, 0},
		{"draft", func(p *form) { p.IsPublished = false }, 0},
		{"draft with deadline", func(p *form) { p.IsPublished = false; p.ResponseDueDateTime = &future }, 0},
		{"reversed number range", func(p *form) { p.Questions[2] = invalidNumber }, http.StatusBadRequest},
		{"reversed scale", func(p *form) { p.Questions[5] = invalidScale }, http.StatusBadRequest},
	}
}

func assertQuestionnaire(t *testing.T, want openapi.NewQuestionnaire, got openapi.QuestionnaireDetail) {
	t.Helper()
	assert.Equal(t, want.Title, got.Title)
	assert.Equal(t, want.Description, got.Description)
	assert.Equal(t, want.IsPublished, got.IsPublished)
	assert.Equal(t, want.IsAnonymous, got.IsAnonymous)
	assert.Equal(t, want.IsDuplicateAnswerAllowed, got.IsDuplicateAnswerAllowed)
	assert.ElementsMatch(t, want.Admin.Users, got.Admin.Users)
	assert.ElementsMatch(t, want.Admin.Groups, got.Admin.Groups)
	assert.ElementsMatch(t, want.Target.Users, got.Target.Users)
	assert.ElementsMatch(t, want.Target.Groups, got.Target.Groups)
	if want.ResponseViewableBy == "invalid" {
		want.ResponseViewableBy = "admins"
	}
	assert.Equal(t, want.ResponseViewableBy, got.ResponseViewableBy)
	if want.ResponseDueDateTime == nil {
		assert.Nil(t, got.ResponseDueDateTime)
	} else {
		require.NotNil(t, got.ResponseDueDateTime)
		assert.WithinDuration(t, *want.ResponseDueDateTime, *got.ResponseDueDateTime, time.Second)
		enabled, err := re.CheckRemindStatus(got.QuestionnaireId)
		require.NoError(t, err)
		assert.Equal(t, want.IsPublished, enabled, "reminder")
	}
	require.Len(t, got.Questions, len(want.Questions))
	for i, item := range got.Questions {
		require.NotNil(t, item.QuestionId)
		require.NotNil(t, item.CreatedAt)
		item.QuestionId, item.CreatedAt = nil, nil
		expected, err := json.Marshal(want.Questions[i])
		require.NoError(t, err)
		actual, err := json.Marshal(item)
		require.NoError(t, err)
		assert.JSONEq(t, string(expected), string(actual), "question %d", i)
	}
}

func TestPostQuestionnaire(t *testing.T) {
	t.Parallel()
	for _, tc := range questionnaireCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			p := newSampleQuestionnaire()
			tc.change(&p)
			got, err := q.PostQuestionnaire(newTestEchoContext(), p)
			if tc.wantError != 0 {
				requireHTTPStatus(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			assertQuestionnaire(t, p, got)
		})
	}
}

func TestQuestionnairePublicationNotification(t *testing.T) {
	assertion := assert.New(t)

	post := func(t *testing.T, questionnaireController *questionnaireAPI, params openapi.PostQuestionnaireJSONRequestBody) openapi.QuestionnaireDetail {
		t.Helper()

		ctx := newTestEchoContext()
		detail, err := questionnaireController.PostQuestionnaire(ctx, params)
		require.NoError(t, err)
		return detail
	}

	edit := func(t *testing.T, questionnaireController *questionnaireAPI, detail openapi.QuestionnaireDetail, params openapi.PostQuestionnaireJSONRequestBody) {
		t.Helper()

		editParams := postQuestionnaireParams2EditQuestionnaireParams(detail.QuestionnaireId, detail.Questions, params)
		ctx := newTestEchoContext()
		err := questionnaireController.EditQuestionnaire(ctx, detail.QuestionnaireId, editParams)
		require.NoError(t, err)
	}

	t.Run("not published on create does not notify", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := newSampleQuestionnaire()
		params.IsPublished = false

		post(t, questionnaireController, params)

		assertion.Len(webhook.messages, 0)
	})

	t.Run("published on create notifies", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := newSampleQuestionnaire()
		params.IsPublished = true

		post(t, questionnaireController, params)

		assertion.Len(webhook.messages, 1)
	})

	t.Run("draft to published notifies", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := newSampleQuestionnaire()
		params.IsPublished = false
		detail := post(t, questionnaireController, params)

		params.IsPublished = true
		edit(t, questionnaireController, detail, params)

		assertion.Len(webhook.messages, 1)
	})

	t.Run("published to published edit does not notify", func(t *testing.T) {
		webhook := &recordingWebhook{}
		questionnaireController := newTestQuestionnaireWithWebhook(webhook)
		params := newSampleQuestionnaire()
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
		params := newSampleQuestionnaire()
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

func createSampleQuestionnaire(t *testing.T, p openapi.NewQuestionnaire) openapi.QuestionnaireDetail {
	t.Helper()
	detail, err := q.PostQuestionnaire(newTestEchoContext(), p)
	require.NoError(t, err)
	return detail
}

func TestGetQuestionnaire(t *testing.T) {
	t.Parallel()
	original := createSampleQuestionnaire(t, newSampleQuestionnaire())
	got, err := q.GetQuestionnaire(newTestEchoContext(), original.QuestionnaireId)
	require.NoError(t, err)
	assert.Equal(t, original, got)
	_, err = q.GetQuestionnaire(newTestEchoContext(), 1<<30)
	require.ErrorIs(t, err, model.ErrRecordNotFound)
}

func TestGetQuestionnaireRespondentsWithAnonymous(t *testing.T) {
	t.Parallel()

	for _, anonymous := range []bool{false, true} {
		t.Run(fmt.Sprintf("anonymous=%t", anonymous), func(t *testing.T) {
			p := newSampleQuestionnaire()
			p.IsAnonymous = anonymous
			id := createSampleQuestionnaire(t, p).QuestionnaireId
			postSampleResponse(t, id, userOne, false)
			got, err := q.GetQuestionnaire(newTestEchoContext(), id)
			require.NoError(t, err)
			if !anonymous {
				assert.Equal(t, []string{userOne}, got.Respondents)
				return
			}
			assert.NotNil(t, got.Respondents)
			assert.Empty(t, got.Respondents)
			data, err := json.Marshal(got)
			require.NoError(t, err)
			assert.Contains(t, string(data), `"respondents":[]`)
		})
	}
}

func TestGetQuestionnaireRespondentCountAndResponseCount(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name             string
		anonymous        bool
		users, responses int
	}{
		{"public", false, 2, 3}, {"anonymous", true, 2, 3}, {"empty", false, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newSampleQuestionnaire()
			p.IsAnonymous = tc.anonymous
			id := createSampleQuestionnaire(t, p).QuestionnaireId
			if tc.responses > 0 {
				postSampleResponse(t, id, userOne, false)
				postSampleResponse(t, id, userOne, false)
				postSampleResponse(t, id, userTwo, false)
				postSampleResponse(t, id, userThree, true)
			}
			got, err := q.GetQuestionnaire(newTestEchoContext(), id)
			require.NoError(t, err)
			require.NotNil(t, got.RespondentCount)
			require.NotNil(t, got.ResponseCount)
			assert.Equal(t, tc.users, *got.RespondentCount)
			assert.Equal(t, tc.responses, *got.ResponseCount)
			if tc.anonymous {
				assert.Empty(t, got.Respondents)
			}
		})
	}
}

func TestEditQuestionnaire(t *testing.T) {
	t.Parallel()
	for _, tc := range questionnaireCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			original := createSampleQuestionnaire(t, newSampleQuestionnaire())
			p := newSampleQuestionnaire()
			p.Title = "edited"
			p.Description = "updated description"
			tc.change(&p)
			questions := make([]openapi.Question, len(p.Questions))
			for i, item := range p.Questions {
				old := original.Questions[i]
				var err error
				questions[i], err = newQuestion2Question(old.QuestionId, old.CreatedAt, item)
				require.NoError(t, err)
			}
			id := original.QuestionnaireId
			err := q.EditQuestionnaire(newTestEchoContext(), id, postQuestionnaireParams2EditQuestionnaireParams(id, questions, p))
			if tc.wantError != 0 {
				requireHTTPStatus(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			got, err := q.GetQuestionnaire(newTestEchoContext(), id)
			require.NoError(t, err)
			assert.Equal(t, id, got.QuestionnaireId)
			assertQuestionnaire(t, p, got)
			for i, item := range got.Questions {
				assert.Equal(t, original.Questions[i].QuestionId, item.QuestionId)
			}
		})
	}
	t.Run("cannot remove anonymity", func(t *testing.T) {
		p := newSampleQuestionnaire()
		p.IsAnonymous = true
		original := createSampleQuestionnaire(t, p)
		p.IsAnonymous = false
		edit := postQuestionnaireParams2EditQuestionnaireParams(original.QuestionnaireId, original.Questions, p)
		requireHTTPStatus(t, q.EditQuestionnaire(newTestEchoContext(), original.QuestionnaireId, edit), http.StatusMethodNotAllowed)
	})
	t.Run("unknown question", func(t *testing.T) {
		p := newSampleQuestionnaire()
		original := createSampleQuestionnaire(t, p)
		edit := postQuestionnaireParams2EditQuestionnaireParams(original.QuestionnaireId, original.Questions, p)
		edit.Questions[0].QuestionId = new(1 << 30)
		require.Error(t, q.EditQuestionnaire(newTestEchoContext(), original.QuestionnaireId, edit))
	})
}

func TestEditQuestionnaireReplacesQuestions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		replace   []int
		removeAll bool
	}{
		{"replace all", []int{0, 1, 2, 3, 4, 5}, false},
		{"replace alternate questions", []int{0, 2, 4}, false},
		{"remove all", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newSampleQuestionnaire()
			original := createSampleQuestionnaire(t, p)
			id := original.QuestionnaireId
			questions := slices.Clone(original.Questions)
			var removed []int
			for _, i := range tc.replace {
				removed = append(removed, *questions[i].QuestionId)
				questions[i].QuestionId, questions[i].CreatedAt = nil, nil
			}
			if tc.removeAll {
				questions = []openapi.Question{}
				p.Questions = nil
			}
			edit := postQuestionnaireParams2EditQuestionnaireParams(id, questions, p)
			require.NoError(t, q.EditQuestionnaire(newTestEchoContext(), id, edit))
			got, err := q.GetQuestionnaire(newTestEchoContext(), id)
			require.NoError(t, err)
			assertQuestionnaire(t, p, got)
			for i, item := range got.Questions {
				assert.NotContains(t, removed, *item.QuestionId)
				if questions[i].QuestionId != nil {
					assert.Equal(t, original.Questions[i].QuestionId, item.QuestionId)
				}
			}
		})
	}
}

func TestDeleteQuestionnaire(t *testing.T) {
	t.Parallel()
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	require.NoError(t, q.DeleteQuestionnaire(newTestEchoContext(), id))
	_, err := IQuestionnaire.GetQuestionnaireInfo(t.Context(), id)
	require.ErrorIs(t, err, model.ErrRecordNotFound)
	require.Error(t, q.DeleteQuestionnaire(newTestEchoContext(), 1<<30))
}

func TestDeleteQuestionnaireWithResponses(t *testing.T) {
	t.Parallel()

	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	responseID := postSampleResponse(t, id, userOne, false)
	require.NoError(t, q.DeleteQuestionnaire(newTestEchoContext(), id))
	_, err := r.GetResponse(newTestEchoContext(), responseID)
	requireHTTPStatus(t, err, http.StatusNotFound)
}

func TestCloseQuestionnaire(t *testing.T) {
	t.Parallel()
	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	before := time.Now().Truncate(time.Second)
	require.NoError(t, q.CloseQuestionnaire(newTestEchoContext(), id))
	limit, err := IQuestionnaire.GetQuestionnaireLimit(t.Context(), id)
	require.NoError(t, err)
	require.True(t, limit.Valid)
	assert.WithinRange(t, limit.Time, before, time.Now().Add(time.Second))
	requireHTTPStatus(t, q.CloseQuestionnaire(newTestEchoContext(), 1<<30), http.StatusNotFound)
}

func TestEditQuestionnairePublishWebhookLockAndRepublish(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	mockWebhook := mock_traq.NewMockIWebhook(ctrl)
	repos := dbRepos()
	repos.webhook = mockWebhook
	repos.reminder = re
	qWithHook := newQuestionnaireAPI(repos)

	draft := newSampleQuestionnaire()
	draft.IsPublished = false
	detail, err := qWithHook.PostQuestionnaire(newTestEchoContext(), draft)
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
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			editParams := makeEditBody(true)
			errs <- qWithHook.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, editParams)
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for editErr := range errs {
		require.NoError(t, editErr)
	}

	revertParams := makeEditBody(false)
	require.NoError(t, qWithHook.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, revertParams))

	mockWebhook.EXPECT().PostMessage(gomock.Any()).Return(nil).Times(1)
	republishParams := makeEditBody(true)
	require.NoError(t, qWithHook.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, republishParams))
}

func TestDeleteQuestionnaireWithEmptyDraft(t *testing.T) {
	t.Parallel()

	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	draft, err := q.PostQuestionnaireResponse(newTestEchoContext(), id, openapi.NewResponse{Body: []openapi.NewResponseBody{}, IsDraft: true}, userOne)
	require.NoError(t, err)
	require.NoError(t, q.DeleteQuestionnaire(newTestEchoContext(), id))
	_, err = r.GetResponse(newTestEchoContext(), draft.ResponseId)
	requireHTTPStatus(t, err, http.StatusNotFound)
}

func TestGetQuestionnaireMyRemindStatus(t *testing.T) {
	t.Parallel()

	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	for _, tc := range []struct {
		user    string
		enabled bool
	}{{userThree, true}, {userOne, false}} {
		t.Run(tc.user, func(t *testing.T) {
			enabled, err := q.GetQuestionnaireMyRemindStatus(newTestEchoContext(), id, tc.user)
			require.NoError(t, err)
			assert.Equal(t, tc.enabled, enabled)
		})
	}
}

func TestEditQuestionnaireMyRemindStatus(t *testing.T) {
	t.Parallel()

	id := createSampleQuestionnaire(t, newSampleQuestionnaire()).QuestionnaireId
	for _, tc := range []struct {
		user    string
		enabled bool
	}{{userOne, true}, {userThree, false}} {
		t.Run(tc.user, func(t *testing.T) {
			require.NoError(t, q.EditQuestionnaireMyRemindStatus(newTestEchoContext(), id, tc.user, tc.enabled))
			enabled, err := q.GetQuestionnaireMyRemindStatus(newTestEchoContext(), id, tc.user)
			require.NoError(t, err)
			assert.Equal(t, tc.enabled, enabled)
		})
	}
}

func TestEditQuestionnaireMyRemindStatusPersistsExplicitSubscriptionAfterTargetRemoval(t *testing.T) {
	t.Parallel()

	p := newSampleQuestionnaire()
	p.Target.Users = []string{userThree, userFour}
	detail := createSampleQuestionnaire(t, p)
	id := detail.QuestionnaireId
	require.NoError(t, q.EditQuestionnaireMyRemindStatus(newTestEchoContext(), id, userThree, true))
	edit := postQuestionnaireParams2EditQuestionnaireParams(id, detail.Questions, p)
	edit.Target = &openapi.UsersAndGroups{Users: []string{}, Groups: []uuid.UUID{}}
	require.NoError(t, q.EditQuestionnaire(newTestEchoContext(), id, edit))
	optedIn, err := q.GetQuestionnaireMyRemindStatus(newTestEchoContext(), id, userThree)
	require.NoError(t, err)
	assert.True(t, optedIn, "explicit subscription survives target removal")
	defaultStatus, err := q.GetQuestionnaireMyRemindStatus(newTestEchoContext(), id, userFour)
	require.NoError(t, err)
	assert.False(t, defaultStatus, "implicit subscription ends with target removal")
}

func TestPostQuestionnaireResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                                                    string
		draft, anonymous, single, noDue, expired, missingAnswer bool
		wantError                                               int
	}{
		{name: "submitted"},
		{name: "draft", draft: true},
		{name: "anonymous", anonymous: true},
		{name: "single submission", single: true},
		{name: "no deadline", noDue: true},
		{name: "expired", expired: true, wantError: http.StatusUnprocessableEntity},
		{name: "missing required text", missingAnswer: true, wantError: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newSampleQuestionnaire()
			p.IsAnonymous = tc.anonymous
			p.IsDuplicateAnswerAllowed = !tc.single
			if !tc.noDue {
				p.ResponseDueDateTime = new(time.Now().Add(24 * time.Hour))
			}
			id := createSampleQuestionnaire(t, p).QuestionnaireId
			if tc.expired {
				expireQuestionnaire(t, id)
			}
			answers := sampleAnswersFor(t, id, tc.draft)
			if tc.missingAnswer {
				answers.Body = answers.Body[1:]
			}
			got, err := q.PostQuestionnaireResponse(newTestEchoContext(), id, answers, userOne)
			if tc.wantError != 0 {
				requireHTTPStatus(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			assertResponse(t, id, tc.anonymous, answers, got)
			answers.IsDraft = false
			_, err = q.PostQuestionnaireResponse(newTestEchoContext(), id, answers, userOne)
			if tc.single {
				requireHTTPStatus(t, err, http.StatusConflict)
			} else {
				require.NoError(t, err)
			}
		})
	}
	_, err := q.PostQuestionnaireResponse(newTestEchoContext(), 1<<30, openapi.NewResponse{}, userOne)
	requireHTTPStatus(t, err, http.StatusNotFound)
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
			ctx := newTestEchoContext()

			_, err := q.PostQuestionnaire(ctx, reqBody)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
		}
	})

	t.Run("restores max_length > 1000, rejects <= 0 or > MaxInt32 on edit, and preserves custom regex", func(t *testing.T) {
		textMax := 1200
		longMax := 2500
		createBody := makeRequest(&textMax, &longMax)
		ctx := newTestEchoContext()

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
		require.NoError(t, q.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, editOK))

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
			editCtx := newTestEchoContext()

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
		detail, err := q.PostQuestionnaire(newTestEchoContext(), reqBody)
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
	txSpy := &countingTransaction{ITransaction: ITransaction}
	repos := dbRepos()
	repos.transaction = txSpy
	repos.webhook = &recordingWebhook{}
	qSpy := newQuestionnaireAPI(repos)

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
				Admin:              sampleMembers(userOne),
				Description:        "desc",
				ResponseViewableBy: openapi.Anyone,
				Target:             sampleMembers(userThree),
				Title:              "invalid question test",
				Questions:          []openapi.NewQuestion{tc.question},
			}
			_, err := qSpy.PostQuestionnaire(newTestEchoContext(), params)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
			assert.Equal(t, 0, txSpy.calls)
		})
	}

	created, err := q.PostQuestionnaire(newTestEchoContext(), openapi.PostQuestionnaireJSONRequestBody{
		Admin:              sampleMembers(userOne),
		Description:        "desc",
		ResponseViewableBy: openapi.Anyone,
		Target:             sampleMembers(userThree),
		Title:              "valid before invalid edit",
		Questions:          []openapi.NewQuestion{newSampleQuestionnaire().Questions[0]},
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
			err := qSpy.EditQuestionnaire(newTestEchoContext(), created.QuestionnaireId, params)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusBadRequest, httpErr.Code)
			assert.Equal(t, 0, txSpy.calls)
		})
	}
}

func TestPostQuestionnaireResponseValidationAndDuplicatePolicy(t *testing.T) {
	textQ := openapi.NewQuestion{Title: "Required Text", IsRequired: true}
	require.NoError(t, textQ.FromQuestionSettingsText(openapi.QuestionSettingsText{
		QuestionType: openapi.QuestionSettingsTextQuestionTypeText,
	}))

	created, err := q.PostQuestionnaire(newTestEchoContext(), openapi.PostQuestionnaireJSONRequestBody{
		Admin:                    sampleMembers(userOne),
		Description:              "desc",
		IsPublished:              true,
		IsDuplicateAnswerAllowed: false,
		ResponseViewableBy:       openapi.Anyone,
		Target:                   sampleMembers(userThree),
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
		newTestEchoContext(),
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
		newTestEchoContext(),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{validBody},
		},
		userOne,
	)
	require.NoError(t, err)

	_, err = q.PostQuestionnaireResponse(
		newTestEchoContext(),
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
		newTestEchoContext(),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: true,
			Body:    []openapi.NewResponseBody{validBody},
		},
		userTwo,
	)
	require.NoError(t, err)
	_, err = q.PostQuestionnaireResponse(
		newTestEchoContext(),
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
		newTestEchoContext(),
		created.QuestionnaireId,
		openapi.PostQuestionnaireResponseJSONRequestBody{
			IsDraft: false,
			Body:    []openapi.NewResponseBody{wsBody, validBody},
		},
		userThree,
	)
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)

	unpub, err := q.PostQuestionnaire(newTestEchoContext(), openapi.PostQuestionnaireJSONRequestBody{
		Admin:              sampleMembers(userOne),
		Description:        "desc",
		IsPublished:        false,
		ResponseViewableBy: openapi.Anyone,
		Target:             sampleMembers(userThree),
		Title:              "unpublished post response rejected",
		Questions:          []openapi.NewQuestion{textQ},
	})
	require.NoError(t, err)
	_, err = q.PostQuestionnaireResponse(
		newTestEchoContext(),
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

	var httpErr *echo.HTTPError
	_, err := q.PostQuestionnaire(
		newTestEchoContext(),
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
		newTestEchoContext(),
		openapi.PostQuestionnaireJSONRequestBody{
			Admin:               sampleMembers(userOne),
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
		newTestEchoContext(),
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
		newTestEchoContext(),
		created.QuestionnaireId,
		userTwo,
	)
	require.NoError(t, err)
	assert.True(t, status)

	require.NoError(t, q.EditQuestionnaireMyRemindStatus(
		newTestEchoContext(),
		created.QuestionnaireId,
		userTwo,
		false,
	))
	status, err = q.GetQuestionnaireMyRemindStatus(
		newTestEchoContext(),
		created.QuestionnaireId,
		userTwo,
	)
	require.NoError(t, err)
	assert.False(t, status)

	anonCreated, err := q.PostQuestionnaire(
		newTestEchoContext(),
		openapi.PostQuestionnaireJSONRequestBody{
			Admin:               sampleMembers(userOne),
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
		newTestEchoContext(),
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
