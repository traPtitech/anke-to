package usecase

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/domain"
)

func TestValidateQuestionnaireFields(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Second), now.Add(time.Hour)

	assert.NoError(t, ValidateQuestionnaireFields("t", nil, now))
	assert.NoError(t, ValidateQuestionnaireFields(strings.Repeat("a", MaxTitleLength), &future, now))
	assert.ErrorIs(t, ValidateQuestionnaireFields("", nil, now), ErrInvalidTitle)
	assert.ErrorIs(t, ValidateQuestionnaireFields(strings.Repeat("a", MaxTitleLength+1), nil, now), ErrInvalidTitle)
	assert.ErrorIs(t, ValidateQuestionnaireFields("t", &past, now), ErrDueDateInPast)
	assert.ErrorIs(t, ValidateQuestionnaireFields("", &past, now), ErrDueDateInPast, "期限をタイトルより先に検証する")
}

func TestValidateAdministratorsAndAnonymity(t *testing.T) {
	t.Parallel()

	assert.NoError(t, ValidateAdministrators([]string{"alice"}))
	assert.ErrorIs(t, ValidateAdministrators(nil), ErrNoAdministrators)
	assert.ErrorIs(t, ValidateAdministrators([]string{"alice", domain.AllMentionUser}), ErrInvalidAdministrator)

	assert.NoError(t, CheckAnonymityChange(false, true))
	assert.NoError(t, CheckAnonymityChange(true, true))
	assert.ErrorIs(t, CheckAnonymityChange(true, false), ErrAnonymityRevert)
}

func TestQuestionSpecValidate(t *testing.T) {
	t.Parallel()
	intPtr := func(v int) *int { return &v }
	floatPtr := func(v float64) *float64 { return &v }

	for _, tc := range []struct {
		name string
		spec QuestionSpec
		want error
	}{
		{"text without limit", QuestionSpec{Type: domain.QuestionText}, nil},
		{"text limit", QuestionSpec{Type: domain.QuestionTextLong, MaxLength: intPtr(10)}, nil},
		{"zero limit", QuestionSpec{Type: domain.QuestionText, MaxLength: intPtr(0)}, ErrInvalidMaxLength},
		{"limit beyond int32", QuestionSpec{Type: domain.QuestionTextLong, MaxLength: intPtr(math.MaxInt32 + 1)}, ErrInvalidMaxLength},
		{"number with one bound", QuestionSpec{Type: domain.QuestionNumber, MinValue: floatPtr(3)}, nil},
		{"number with equal bounds", QuestionSpec{Type: domain.QuestionNumber, MinValue: floatPtr(3), MaxValue: floatPtr(3)}, nil},
		{"number with reversed bounds", QuestionSpec{Type: domain.QuestionNumber, MinValue: floatPtr(3), MaxValue: floatPtr(2)}, ErrInvalidNumberRange},
		{"scale", QuestionSpec{Type: domain.QuestionScale, Scale: ScaleSpec{Min: 1, Max: 5}}, nil},
		{"reversed scale", QuestionSpec{Type: domain.QuestionScale, Scale: ScaleSpec{Min: 5, Max: 1}}, ErrInvalidScale},
		{"choice", QuestionSpec{Type: domain.QuestionSingleChoice, Options: []string{"a"}}, nil},
		{"unknown type", QuestionSpec{Type: "Essay"}, ErrInvalidQuestionType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.want == nil {
				assert.NoError(t, tc.spec.Validate())
			} else {
				assert.ErrorIs(t, tc.spec.Validate(), tc.want)
			}
		})
	}
}

func TestQuestionsToDelete(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []int{2, 4}, QuestionsToDelete([]int{1, 2, 3, 4}, []int{3, 1, 9}))
	assert.Empty(t, QuestionsToDelete([]int{1}, []int{1}))
	assert.Empty(t, QuestionsToDelete(nil, []int{1}))
}
