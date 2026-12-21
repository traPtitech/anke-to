// todo: set up the mock server for user group and add testCases for user group

package controller

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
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
	"github.com/traPtitech/anke-to/traq"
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

func newTestQuestionnaireWithWebhook(webhook traq.IWebhook) *questionnaireAPI {
	repos := dbRepos()
	repos.webhook = webhook
	return newQuestionnaireAPI(repos)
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

type questionnaireCase struct {
	name      string
	change    func(*openapi.NewQuestionnaire)
	wantError int
}

func questionnaireCases(t *testing.T) []questionnaireCase {
	t.Helper()
	future := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	invalidNumber, invalidScale := newSampleQuestionnaire().Questions[2], newSampleQuestionnaire().Questions[5]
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

	edit := func(t *testing.T, questionnaireController *questionnaireAPI, detail openapi.QuestionnaireDetail, params openapi.PostQuestionnaireJSONRequestBody) {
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

	newResponse := sampleAnswersFor(t, questionnaireDetail.QuestionnaireId, false)
	body, err = json.Marshal(newResponse)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/questionnaire/%d/responses", questionnaireDetail.QuestionnaireId), bytes.NewReader(body))
	rec = httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)
	_, err = q.PostQuestionnaireResponse(ctx, questionnaireDetail.QuestionnaireId, newResponse, userOne)
	require.NoError(t, err)

	newResponse = sampleAnswersFor(t, questionnaireAnonymousDetail.QuestionnaireId, false)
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

	postResponse := func(questionnaireID int, user string, isDraft bool) {
		resp := sampleAnswersFor(t, questionnaireID, isDraft)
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
