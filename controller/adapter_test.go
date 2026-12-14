package controller

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

func TestResponseAnswersMatchQuestionnaire(t *testing.T) {
	t.Parallel()
	questions := []model.Questions{{ID: 1, Type: "Text"}, {ID: 2, Type: "Checkbox"}, {ID: 3, Type: "MultipleChoice"}, {ID: 4, Type: "Number"}}
	options := map[int][]model.Options{
		2: {{Body: "月"}, {Body: "火"}, {Body: "水"}},
		3: {{Body: "参加"}, {Body: "欠席"}},
	}
	convert := func(t *testing.T, raw string) ([]*model.ResponseMeta, error) {
		t.Helper()
		var body []openapi.NewResponseBody
		require.NoError(t, json.Unmarshal([]byte(raw), &body))
		return responseBody2ResponseMetas(body, questions, options)
	}
	t.Run("answers need not follow question order and zero is a valid number", func(t *testing.T) {
		got, err := convert(t, `[
   {"question_id":4,"question_type":"Number","answer":0},
   {"question_id":2,"question_type":"MultipleChoice","answer":["水","月"]},
   {"question_id":1,"question_type":"Text","answer":"参加"}
  ]`)
		require.NoError(t, err)
		require.Equal(t, []*model.ResponseMeta{{QuestionID: 4, Data: "0"}, {QuestionID: 2, Data: "水"}, {QuestionID: 2, Data: "月"}, {QuestionID: 1, Data: "参加"}}, got)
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := convert(t, tc.raw)
			require.Error(t, err)
			require.Nil(t, got, "a rejected submission must not yield partial answers")
		})
	}
}
