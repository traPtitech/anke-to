package usecase

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/domain"
)

func TestBuildAnswers(t *testing.T) {
	t.Parallel()
	questions := []AnswerableQuestion{
		{ID: 1, Type: domain.QuestionText, IsRequired: true},
		{ID: 2, Type: domain.QuestionMultipleChoice, Options: []string{"月", "火"}},
		{ID: 3, Type: domain.QuestionSingleChoice, Options: []string{"参加", "欠席"}},
		{ID: 4, Type: domain.QuestionScale},
	}
	var checked []string
	check := func(q AnswerableQuestion, value string) error {
		checked = append(checked, fmt.Sprintf("%d:%s", q.ID, value))
		if value == "too long" {
			return errors.New("exceeds max_length")
		}
		if q.Type == domain.QuestionScale && value == "broken" {
			return fmt.Errorf("%w: no scale", ErrInconsistentStorage)
		}
		return nil
	}

	t.Run("choices are stored one row each and only free inputs are checked", func(t *testing.T) {
		checked = nil
		got, err := BuildAnswers([]Answer{
			{QuestionID: 2, Type: domain.QuestionMultipleChoice, Values: []string{"火", "月"}},
			{QuestionID: 1, Type: domain.QuestionText, Values: []string{"はい"}},
			{QuestionID: 4, Type: domain.QuestionScale, Values: []string{"3"}},
		}, questions, false, check)
		require.NoError(t, err)
		assert.Equal(t, []StoredAnswer{{2, "火"}, {2, "月"}, {1, "はい"}, {4, "3"}}, got)
		assert.Equal(t, []string{"1:はい", "4:3"}, checked)
	})

	t.Run("a required text of blanks is unanswered", func(t *testing.T) {
		_, err := BuildAnswers([]Answer{{QuestionID: 1, Type: domain.QuestionText, Values: []string{"  "}}}, questions, false, check)
		assert.ErrorIs(t, err, ErrRequiredUnanswered)
	})

	t.Run("drafts skip constraints and required questions", func(t *testing.T) {
		checked = nil
		got, err := BuildAnswers([]Answer{{QuestionID: 1, Type: domain.QuestionText, Values: []string{"too long"}}}, questions, true, check)
		require.NoError(t, err)
		assert.Equal(t, []StoredAnswer{{1, "too long"}}, got)
		assert.Empty(t, checked)
	})

	t.Run("constraint violations are invalid answers", func(t *testing.T) {
		_, err := BuildAnswers([]Answer{{QuestionID: 1, Type: domain.QuestionText, Values: []string{"too long"}}}, questions, false, check)
		assert.ErrorIs(t, err, ErrInvalidAnswer)
	})

	t.Run("broken stored settings are not the client's fault", func(t *testing.T) {
		_, err := BuildAnswers([]Answer{
			{QuestionID: 1, Type: domain.QuestionText, Values: []string{"x"}},
			{QuestionID: 4, Type: domain.QuestionScale, Values: []string{"broken"}},
		}, questions, false, check)
		assert.ErrorIs(t, err, ErrInconsistentStorage)
		assert.NotErrorIs(t, err, ErrInvalidAnswer)

		_, err = BuildAnswers([]Answer{{QuestionID: 9, Type: "Essay", Values: []string{"x"}}}, []AnswerableQuestion{{ID: 9, Type: "Essay"}}, true, check)
		assert.ErrorIs(t, err, ErrInconsistentStorage)
	})

	for _, tc := range []struct {
		name   string
		answer Answer
	}{
		{"unknown question", Answer{QuestionID: 77, Type: domain.QuestionText, Values: []string{"x"}}},
		{"wrong type", Answer{QuestionID: 3, Type: domain.QuestionText, Values: []string{"参加"}}},
		{"two values for a text", Answer{QuestionID: 1, Type: domain.QuestionText, Values: []string{"a", "b"}}},
		{"two values for a single choice", Answer{QuestionID: 3, Type: domain.QuestionSingleChoice, Values: []string{"参加", "欠席"}}},
		{"empty multiple choice", Answer{QuestionID: 2, Type: domain.QuestionMultipleChoice}},
		{"duplicate choice", Answer{QuestionID: 2, Type: domain.QuestionMultipleChoice, Values: []string{"月", "月"}}},
		{"choice of another question", Answer{QuestionID: 3, Type: domain.QuestionSingleChoice, Values: []string{"月"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildAnswers([]Answer{tc.answer}, questions, true, check)
			assert.ErrorIs(t, err, ErrInvalidAnswer)
			assert.Nil(t, got)
		})
	}

	t.Run("answering the same question twice", func(t *testing.T) {
		answer := Answer{QuestionID: 1, Type: domain.QuestionText, Values: []string{"x"}}
		_, err := BuildAnswers([]Answer{answer, answer}, questions, true, check)
		assert.ErrorIs(t, err, ErrInvalidAnswer)
	})
}
