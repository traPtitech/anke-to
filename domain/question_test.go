package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuestionTypes(t *testing.T) {
	t.Parallel()

	for _, questionType := range QuestionTypes {
		assert.True(t, questionType.IsKnown(), questionType)
	}
	assert.False(t, QuestionType("Essay").IsKnown())

	assert.True(t, QuestionSingleChoice.HasOptions())
	assert.True(t, QuestionMultipleChoice.HasOptions())
	assert.False(t, QuestionText.HasOptions())

	assert.True(t, QuestionText.HasValidation())
	assert.True(t, QuestionTextLong.HasValidation())
	assert.True(t, QuestionNumber.HasValidation())
	assert.False(t, QuestionScale.HasValidation())

	assert.False(t, QuestionText.IsAnswerFilled(" \t\n"), "空白だけの文字は未回答")
	assert.False(t, QuestionTextLong.IsAnswerFilled(""))
	assert.True(t, QuestionTextLong.IsAnswerFilled(" a "))
	assert.True(t, QuestionNumber.IsAnswerFilled("0"))
	assert.False(t, QuestionScale.IsAnswerFilled(""))
}
