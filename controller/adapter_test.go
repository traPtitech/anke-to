package controller

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

func TestResponseAnswersMatchQuestionnaire(t *testing.T) {
	t.Parallel()
	questions := []usecase.AnswerableQuestion{
		{ID: 1, Type: domain.QuestionText},
		{ID: 2, Type: domain.QuestionMultipleChoice, Options: []string{"月", "火", "水"}},
		{ID: 3, Type: domain.QuestionSingleChoice, Options: []string{"参加", "欠席"}},
		{ID: 4, Type: domain.QuestionNumber},
	}
	convert := func(t *testing.T, raw string) ([]usecase.StoredAnswer, error) {
		t.Helper()
		var body []openapi.NewResponseBody
		require.NoError(t, json.Unmarshal([]byte(raw), &body))
		answers, err := answersFromAPI(body)
		if err != nil {
			return nil, err
		}
		return usecase.BuildAnswers(answers, questions, true, nil)
	}
	t.Run("answers need not follow question order and zero is a valid number", func(t *testing.T) {
		got, err := convert(t, `[
   {"question_id":4,"question_type":"Number","answer":0},
   {"question_id":2,"question_type":"MultipleChoice","answer":["水","月"]},
   {"question_id":1,"question_type":"Text","answer":"参加"}
  ]`)
		require.NoError(t, err)
		require.Equal(t, []usecase.StoredAnswer{{QuestionID: 4, Value: "0"}, {QuestionID: 2, Value: "水"}, {QuestionID: 2, Value: "月"}, {QuestionID: 1, Value: "参加"}}, got)
	})
	for _, tc := range []struct{ name, raw string }{
		{"foreign question", `[{"question_id":77,"question_type":"Text","answer":"x"}]`},
		{"multiple bodies for one question", `[{"question_id":1,"question_type":"Text","answer":"x"},{"question_id":1,"question_type":"Text","answer":"y"}]`},
		{"same JSON shape but wrong question type", `[{"question_id":3,"question_type":"Text","answer":"参加"}]`},
		{"scale sent for number", `[{"question_id":4,"question_type":"Scale","answer":1}]`},
		{"duplicate votes", `[{"question_id":2,"question_type":"MultipleChoice","answer":["月","月"]}]`},
		{"empty selection", `[{"question_id":2,"question_type":"MultipleChoice","answer":[]}]`},
		{"options from another question", `[{"question_id":2,"question_type":"MultipleChoice","answer":["月","参加"]}]`},
		{"invalid trailing answer", `[{"question_id":1,"question_type":"Text","answer":"yes"},{"question_id":3,"question_type":"SingleChoice","answer":"月"}]`},
		{"unknown question type", `[{"question_id":1,"question_type":"Essay","answer":"x"}]`},
		{"answer of wrong JSON shape", `[{"question_id":4,"question_type":"Number","answer":"zero"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := convert(t, tc.raw)
			require.ErrorIs(t, err, usecase.ErrInvalidAnswer)
			require.Nil(t, got, "a rejected submission must not yield partial answers")
		})
	}
}
