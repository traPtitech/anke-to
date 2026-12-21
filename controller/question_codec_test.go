package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

// unionVariants 生成コードの From<名前> メソッドから、OpenAPI の oneOf に並ぶ型の名前を列挙する
func unionVariants(t reflect.Type, prefix string) []string {
	var variants []string
	for i := range t.NumMethod() {
		if name, ok := strings.CutPrefix(t.Method(i).Name, "From"+prefix); ok {
			variants = append(variants, prefix+name)
		}
	}
	return variants
}

func mapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// 設問の種類ごとの設定。OpenAPI に種類が増えたらここに足さないとテストが落ちる
var questionSettingsFixtures = map[string]string{
	"QuestionSettingsText":           `"question_type":"Text","max_length":20`,
	"QuestionSettingsTextLong":       `"question_type":"TextLong","max_length":200`,
	"QuestionSettingsNumber":         `"question_type":"Number","min_value":-1.5,"max_value":10`,
	"QuestionSettingsSingleChoice":   `"question_type":"SingleChoice","options":["a","b"]`,
	"QuestionSettingsMultipleChoice": `"question_type":"MultipleChoice","options":["x","y","z"]`,
	"QuestionSettingsScale":          `"question_type":"Scale","min_value":1,"max_value":5,"min_label":"low","max_label":"high"`,
}

func TestQuestionTypeMappingCoversEveryType(t *testing.T) {
	t.Parallel()

	require.ElementsMatch(t, unionVariants(reflect.TypeFor[*openapi.Question](), "QuestionSettings"), mapKeys(questionSettingsFixtures))
	require.ElementsMatch(t, unionVariants(reflect.TypeFor[*openapi.NewQuestion](), "QuestionSettings"), mapKeys(questionSettingsFixtures))
	require.Len(t, questionTypeFromAPI, len(domain.QuestionTypes), "API の種類と保存する種類は1対1")
	for _, stored := range domain.QuestionTypes {
		apiType, ok := questionTypeToAPI[stored]
		require.True(t, ok, "%s has no API name", stored)
		assert.Equal(t, stored, questionTypeFromAPI[apiType])
	}
}

// API の設問 → 保存する形 → API の設問 で元に戻ることを、OpenAPI の全種類で確かめる
func TestQuestionSettingsRoundTrip(t *testing.T) {
	t.Parallel()
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	for variant, settings := range questionSettingsFixtures {
		t.Run(variant, func(t *testing.T) {
			t.Parallel()
			raw := `{"question_id":7,"created_at":"2026-01-02T03:04:05Z","title":"t","description":"d","is_required":true,` + settings + `}`
			var in openapi.Question
			require.NoError(t, json.Unmarshal([]byte(raw), &in))

			spec, err := questionSpecFromAPI(in.QuestionId, in.Title, in.Description, in.IsRequired, in)
			require.NoError(t, err)
			stored := storedQuestionFromSpec(spec)
			stored.ID = 7
			stored.CreatedAt = createdAt
			out, err := questionToAPI(stored)
			require.NoError(t, err)

			want, err := json.Marshal(in)
			require.NoError(t, err)
			got, err := json.Marshal(out)
			require.NoError(t, err)
			assert.JSONEq(t, string(want), string(got))
		})
	}
}

// 作成して読み直すと、保存と読み込みを通っても全種類の設定が残る
func TestQuestionSettingsSurviveStorage(t *testing.T) {
	t.Parallel()
	params := newSampleQuestionnaire()
	params.Title = "every question type"
	params.Questions = nil
	variants := mapKeys(questionSettingsFixtures)
	slices.Sort(variants)
	for _, variant := range variants {
		var question openapi.NewQuestion
		require.NoError(t, json.Unmarshal([]byte(`{"title":"`+variant+`","description":"","is_required":false,`+questionSettingsFixtures[variant]+`}`), &question))
		params.Questions = append(params.Questions, question)
	}

	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })

	got, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)
	require.NoError(t, err)
	require.Len(t, got.Questions, len(variants))
	for i, variant := range variants {
		var settings map[string]any
		require.NoError(t, json.Unmarshal([]byte("{"+questionSettingsFixtures[variant]+"}"), &settings))
		raw, err := got.Questions[i].MarshalJSON()
		require.NoError(t, err)
		var stored map[string]any
		require.NoError(t, json.Unmarshal(raw, &stored))
		for key, value := range settings {
			assert.Equal(t, value, stored[key], "%s.%s", variant, key)
		}
	}
}

// 回答の種類ごとの値。OpenAPI に種類が増えたらここに足さないとテストが落ちる
var answerFixtures = map[string]struct {
	question usecase.AnswerableQuestion
	body     string
}{
	"ResponseBodyText":           {usecase.AnswerableQuestion{Type: domain.QuestionText}, `"question_type":"Text","answer":"hello"`},
	"ResponseBodyTextLong":       {usecase.AnswerableQuestion{Type: domain.QuestionTextLong}, `"question_type":"TextLong","answer":"line1\nline2"`},
	"ResponseBodyNumber":         {usecase.AnswerableQuestion{Type: domain.QuestionNumber}, `"question_type":"Number","answer":-2.5`},
	"ResponseBodyScale":          {usecase.AnswerableQuestion{Type: domain.QuestionScale}, `"question_type":"Scale","answer":3`},
	"ResponseBodySingleChoice":   {usecase.AnswerableQuestion{Type: domain.QuestionSingleChoice, Options: []string{"a", "b"}}, `"question_type":"SingleChoice","answer":"b"`},
	"ResponseBodyMultipleChoice": {usecase.AnswerableQuestion{Type: domain.QuestionMultipleChoice, Options: []string{"x", "y", "z"}}, `"question_type":"MultipleChoice","answer":["z","x"]`},
}

// 送られた回答 → 保存する行 → API の回答 で元に戻ることを、OpenAPI の全種類で確かめる
func TestAnswerRoundTrip(t *testing.T) {
	t.Parallel()
	require.ElementsMatch(t, unionVariants(reflect.TypeFor[*openapi.NewResponseBody](), "ResponseBody"), mapKeys(answerFixtures))
	require.ElementsMatch(t, unionVariants(reflect.TypeFor[*openapi.ResponseBody](), "ResponseBody"), mapKeys(answerFixtures))

	for variant, fixture := range answerFixtures {
		t.Run(variant, func(t *testing.T) {
			t.Parallel()
			raw := `{"question_id":5,` + fixture.body + `}`
			var in openapi.NewResponseBody
			require.NoError(t, json.Unmarshal([]byte(raw), &in))
			question := fixture.question
			question.ID = 5

			answers, err := answersFromAPI([]openapi.NewResponseBody{in})
			require.NoError(t, err)
			stored, err := usecase.BuildAnswers(answers, []usecase.AnswerableQuestion{question}, false, func(usecase.AnswerableQuestion, string) error { return nil })
			require.NoError(t, err)

			row := model.ResponseBody{QuestionID: 5, QuestionType: string(question.Type)}
			for _, a := range stored {
				if question.Type.HasOptions() {
					row.OptionResponse = append(row.OptionResponse, a.Value)
				} else {
					row.Body = null.StringFrom(a.Value)
				}
			}
			out, ok, err := responseBodyToAPI(row)
			require.NoError(t, err)
			require.True(t, ok)

			got, err := json.Marshal(out)
			require.NoError(t, err)
			assert.JSONEq(t, raw, string(got))
		})
	}
}

func TestStoredAnswerWithoutValueIsOmitted(t *testing.T) {
	t.Parallel()
	for _, questionType := range domain.QuestionTypes {
		_, ok, err := responseBodyToAPI(model.ResponseBody{QuestionID: 1, QuestionType: string(questionType)})
		require.NoError(t, err)
		assert.False(t, ok, questionType)
	}
	_, ok, err := responseBodyToAPI(model.ResponseBody{QuestionID: 1, QuestionType: "Essay", Body: null.StringFrom("x")})
	require.NoError(t, err)
	assert.False(t, ok)

	for _, broken := range []model.ResponseBody{
		{QuestionType: string(domain.QuestionNumber), Body: null.StringFrom("x")},
		{QuestionType: string(domain.QuestionScale), Body: null.StringFrom("x")},
		{QuestionType: string(domain.QuestionSingleChoice), OptionResponse: []string{"a", "b"}},
	} {
		_, _, err := responseBodyToAPI(broken)
		assert.Error(t, err, broken.QuestionType)
	}
}

func TestQuestionSpecFromAPIRejectsMalformedInput(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		`{"title":"t","description":"","is_required":false}`,
		`{"title":"t","description":"","is_required":false,"question_type":1}`,
		`{"title":"t","description":"","is_required":false,"question_type":"Essay"}`,
		`{"title":"t","description":"","is_required":false,"question_type":"Text","max_length":0}`,
	} {
		var question openapi.NewQuestion
		require.NoError(t, json.Unmarshal([]byte(raw), &question))
		_, err := newQuestionSpecsFromAPI([]openapi.NewQuestion{question})
		requireHTTPStatus(t, err, http.StatusBadRequest)
	}

	_, err := questionToAPI(storedQuestion{Questions: model.Questions{ID: 1, Type: string(domain.QuestionScale)}})
	assert.Error(t, err, "目盛りの設定がない目盛りの設問は壊れている")
	_, err = questionToAPI(storedQuestion{Questions: model.Questions{ID: 1, Type: string(domain.QuestionNumber)}, Validation: &model.Validations{MinBound: "x"}})
	assert.Error(t, err)
	_, err = questionToAPI(storedQuestion{Questions: model.Questions{ID: 1, Type: string(domain.QuestionNumber)}, Validation: &model.Validations{MaxBound: "x"}})
	assert.Error(t, err)
}

func TestLegacyQuestionKeepsItsMetadata(t *testing.T) {
	t.Parallel()
	q, err := questionToAPI(storedQuestion{Questions: model.Questions{ID: 7, Type: "Dropdown", Body: "希望日"}})
	require.NoError(t, err)
	require.NotNil(t, q.QuestionId)
	assert.Equal(t, 7, *q.QuestionId)
	assert.Equal(t, "希望日", q.Title)
	data, err := json.Marshal(q)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "question_type")
}

func TestDecisionAndUsecaseErrorStatus(t *testing.T) {
	t.Parallel()
	assert.Equal(t, http.StatusInternalServerError, DecisionStatus(domain.Decision(-1)), "未知の判断は成功にしない")
	assert.Equal(t, http.StatusMethodNotAllowed, DecisionStatus(domain.DecisionDisallowMutation))

	status := func(err error) int {
		var httpErr *echo.HTTPError
		require.True(t, errors.As(usecaseHTTPError(err), &httpErr))
		return httpErr.Code
	}
	assert.Equal(t, http.StatusMethodNotAllowed, status(usecase.ErrAnonymityRevert))
	assert.Equal(t, http.StatusBadRequest, status(usecase.ErrRequiredUnanswered))
	assert.Equal(t, http.StatusInternalServerError, status(usecase.ErrInconsistentStorage))
	cause := errors.New("db down")
	assert.Equal(t, http.StatusInternalServerError, status(cause))
	assert.ErrorIs(t, usecaseHTTPError(cause), cause)
}
