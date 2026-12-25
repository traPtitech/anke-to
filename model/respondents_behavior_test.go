package model

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/usecase"
	"gorm.io/gorm"
)

// TestUnansweredQuestionsInResponseLists は一覧系の取得で未回答・NULL本文の設問が
// 「選択式は空配列」「それ以外はnull」として、単体取得と一覧取得で揃って返ることを確認する。
func TestUnansweredQuestionsInResponseLists(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const user = "unanswered_user"

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "unanswered questions", "", null.Time{}, "public", true, false, true)
	require.NoError(t, err)
	textID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 1, "Text", "text", "", false)
	require.NoError(t, err)
	choiceID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 2, "MultipleChoice", "choice", "", false)
	require.NoError(t, err)
	checkboxID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 3, "Checkbox", "checkbox", "", false)
	require.NoError(t, err)

	answeredID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	require.NoError(t, responseImpl.InsertResponses(ctx, answeredID, []*ResponseMeta{
		{QuestionID: textID, Data: "hello"},
		{QuestionID: choiceID, Data: "option"},
		{QuestionID: checkboxID, Data: "a"},
		{QuestionID: checkboxID, Data: "b"},
	}))

	unansweredID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	// 旧データにある本文 NULL の回答は未回答と同じ扱いになる
	require.NoError(t, db.Session(&gorm.Session{NewDB: true}).Create(&[]Responses{
		{ResponseID: unansweredID, QuestionID: textID},
		{ResponseID: unansweredID, QuestionID: checkboxID},
	}).Error)

	wantAnswered := []ResponseBody{
		{QuestionID: textID, QuestionType: "Text", Body: null.StringFrom("hello")},
		{QuestionID: choiceID, QuestionType: "MultipleChoice", OptionResponse: []string{"option"}},
		{QuestionID: checkboxID, QuestionType: "Checkbox", OptionResponse: []string{"a", "b"}},
	}
	wantUnanswered := []ResponseBody{
		{QuestionID: textID, QuestionType: "Text", Body: null.NewString("", false)},
		{QuestionID: choiceID, QuestionType: "MultipleChoice", OptionResponse: []string{}},
		{QuestionID: checkboxID, QuestionType: "Checkbox", OptionResponse: []string{}},
	}
	bodiesByResponseID := func(details []RespondentDetail) map[int][]ResponseBody {
		got := map[int][]ResponseBody{}
		for _, detail := range details {
			got[detail.ResponseID] = detail.Responses
		}
		return got
	}

	t.Run("GetRespondentDetails", func(t *testing.T) {
		t.Parallel()
		details, err := respondentImpl.GetRespondentDetails(ctx, questionnaireID, "", usecase.ResponseFilter{})
		require.NoError(t, err)
		assert.Equal(t, map[int][]ResponseBody{answeredID: wantAnswered, unansweredID: wantUnanswered}, bodiesByResponseID(details))
	})

	t.Run("GetRespondentDetail", func(t *testing.T) {
		t.Parallel()
		got := map[int][]ResponseBody{}
		for _, responseID := range []int{answeredID, unansweredID} {
			detail, err := respondentImpl.GetRespondentDetail(ctx, responseID)
			require.NoError(t, err)
			got[responseID] = detail.Responses
		}
		assert.Equal(t, map[int][]ResponseBody{answeredID: wantAnswered, unansweredID: wantUnanswered}, got)
	})

	t.Run("GetMyResponseGroups", func(t *testing.T) {
		t.Parallel()
		groups, _, err := respondentImpl.GetMyResponseGroups(ctx, user, []int{questionnaireID}, nil, 1)
		require.NoError(t, err)
		require.Len(t, groups, 1)
		assert.Equal(t, map[int][]ResponseBody{answeredID: wantAnswered, unansweredID: wantUnanswered}, bodiesByResponseID(groups[0].Responses))
	})
}

func TestGetMyResponseGroupsPaging(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const user = "paging_user"
	submitted, draft := false, true

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "my response paging", "", null.Time{}, "public", true, false, true)
	require.NoError(t, err)
	submittedID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	draftID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.Time{})
	require.NoError(t, err)

	responseIDs := func(groups []MyResponseGroup) []int {
		var ids []int
		for _, group := range groups {
			for _, response := range group.Responses {
				ids = append(ids, response.ResponseID)
			}
		}
		return ids
	}

	tests := []struct {
		name        string
		user        string
		isDraft     *bool
		pageNum     int
		wantIDs     []int
		wantPageMax int
		wantErr     error
	}{
		{name: "all responses", user: user, pageNum: 1, wantIDs: []int{submittedID, draftID}, wantPageMax: 1},
		{name: "only submitted", user: user, isDraft: &submitted, pageNum: 1, wantIDs: []int{submittedID}, wantPageMax: 1},
		{name: "only drafts", user: user, isDraft: &draft, pageNum: 1, wantIDs: []int{draftID}, wantPageMax: 1},
		{name: "page beyond the last", user: user, pageNum: 2, wantErr: ErrTooLargePageNum},
		{name: "user without responses", user: "nobody", pageNum: 1, wantIDs: nil, wantPageMax: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			groups, pageMax, err := respondentImpl.GetMyResponseGroups(ctx, tc.user, []int{questionnaireID}, tc.isDraft, tc.pageNum)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, groups, "empty result must be an empty slice")
			assert.Equal(t, tc.wantPageMax, pageMax)
			assert.Equal(t, tc.wantIDs, responseIDs(groups))
		})
	}
}

func TestGetMyResponseIDsFiltersByDraftState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const user = "draft_filter_user"
	submitted, draft := false, true

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "my response ids", "", null.Time{}, "public", true, false, true)
	require.NoError(t, err)
	submittedID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	draftID, err := respondentImpl.InsertRespondent(ctx, user, questionnaireID, null.Time{})
	require.NoError(t, err)

	tests := []struct {
		name    string
		isDraft *bool
		want    []int
	}{
		{name: "nil returns both", isDraft: nil, want: []int{submittedID, draftID}},
		{name: "false returns submitted", isDraft: &submitted, want: []int{submittedID}},
		{name: "true returns drafts", isDraft: &draft, want: []int{draftID}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := respondentImpl.GetMyResponseIDs(ctx, usecase.ResponseSortDefault, user, []int{questionnaireID}, tc.isDraft)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLockForUpdateNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	err := NewTransaction().Do(ctx, nil, func(ctx context.Context) error {
		respondent, err := respondentImpl.LockRespondentForUpdate(ctx, -1)
		assert.ErrorIs(t, err, ErrRecordNotFound)
		assert.Nil(t, respondent)

		questionnaire, err := questionnaireImpl.LockQuestionnaireForUpdate(ctx, -1)
		assert.ErrorIs(t, err, ErrRecordNotFound)
		assert.Nil(t, questionnaire)
		return nil
	})
	require.NoError(t, err)
}

func TestSortRespondentDetailByAnswerText(t *testing.T) {
	t.Parallel()

	type answer struct {
		body    null.String
		options []string
	}
	responsesOf := func(questionType string, answers []answer) []RespondentDetail {
		details := make([]RespondentDetail, 0, len(answers))
		for i, a := range answers {
			details = append(details, RespondentDetail{
				ResponseID: i + 1,
				Responses: []ResponseBody{
					// 1列目は並び替えに使わない設問
					{QuestionType: "Text", Body: null.StringFrom("ignored")},
					{QuestionType: questionType, Body: a.body, OptionResponse: a.options},
				},
			})
		}
		return details
	}

	tests := []struct {
		name         string
		questionType string
		answers      []answer
		column       int
		want         []int
	}{
		{
			name:         "multiple choice ascending",
			questionType: "MultipleChoice",
			answers:      []answer{{options: []string{"b"}}, {options: []string{"a"}}, {options: []string{"c"}}},
			column:       2,
			want:         []int{2, 1, 3},
		},
		{
			name:         "multiple choice descending",
			questionType: "MultipleChoice",
			answers:      []answer{{options: []string{"b"}}, {options: []string{"a"}}, {options: []string{"c"}}},
			column:       -2,
			want:         []int{3, 1, 2},
		},
		{
			name:         "checkbox compares all selections",
			questionType: "Checkbox",
			answers:      []answer{{options: []string{"a", "c"}}, {options: []string{"b"}}, {options: []string{"a", "b"}}},
			column:       2,
			want:         []int{3, 1, 2},
		},
		{
			name:         "checkbox descending",
			questionType: "Checkbox",
			answers:      []answer{{options: []string{"a", "c"}}, {options: []string{"b"}}, {options: []string{"a", "b"}}},
			column:       -2,
			want:         []int{2, 1, 3},
		},
		{
			name:         "text ascending",
			questionType: "Text",
			answers:      []answer{{body: null.StringFrom("b")}, {body: null.StringFrom("a")}, {body: null.StringFrom("c")}},
			column:       2,
			want:         []int{2, 1, 3},
		},
		{
			name:         "text descending",
			questionType: "Text",
			answers:      []answer{{body: null.StringFrom("b")}, {body: null.StringFrom("a")}, {body: null.StringFrom("c")}},
			column:       -2,
			want:         []int{3, 1, 2},
		},
		{
			name:         "unanswered multiple choice is last in ascending order",
			questionType: "MultipleChoice",
			answers:      []answer{{options: []string{}}, {options: []string{"b"}}, {}, {options: []string{"a"}}},
			column:       2,
			want:         []int{4, 2, 1, 3},
		},
		{
			name:         "unanswered multiple choice is last in descending order",
			questionType: "MultipleChoice",
			answers:      []answer{{options: []string{}}, {options: []string{"b"}}, {}, {options: []string{"a"}}},
			column:       -2,
			want:         []int{2, 4, 1, 3},
		},
		{
			name:         "unanswered checkbox is last in ascending order",
			questionType: "Checkbox",
			answers:      []answer{{options: []string{}}, {options: []string{"b"}}, {options: []string{"a", "c"}}},
			column:       2,
			want:         []int{3, 2, 1},
		},
		{
			name:         "dropdown sorts by the selected option with unanswered last",
			questionType: "Dropdown",
			answers:      []answer{{options: []string{}}, {options: []string{"b"}}, {options: []string{"a"}}},
			column:       -2,
			want:         []int{2, 3, 1},
		},
		{
			name:         "null or empty text is last in ascending order",
			questionType: "Text",
			answers:      []answer{{body: null.NewString("", false)}, {body: null.StringFrom("b")}, {body: null.StringFrom("")}, {body: null.StringFrom("a")}},
			column:       2,
			want:         []int{4, 2, 1, 3},
		},
		{
			name:         "null or empty text is last in descending order",
			questionType: "TextArea",
			answers:      []answer{{body: null.NewString("", false)}, {body: null.StringFrom("b")}, {body: null.StringFrom("")}, {body: null.StringFrom("a")}},
			column:       -2,
			want:         []int{2, 4, 1, 3},
		},
		{
			name:         "column 0 keeps the original order",
			questionType: "Text",
			answers:      []answer{{body: null.StringFrom("b")}, {body: null.StringFrom("a")}, {body: null.StringFrom("c")}},
			column:       0,
			want:         []int{1, 2, 3},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sorted, err := sortRespondentDetail(tc.column, 2, responsesOf(tc.questionType, tc.answers))
			require.NoError(t, err)
			var ids []int
			for _, detail := range sorted {
				ids = append(ids, detail.ResponseID)
			}
			assert.Equal(t, tc.want, ids)
		})
	}
}

func TestStreamRespondentDetailsControl(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "stream control", "", null.Time{}, "public", true, false, true)
	require.NoError(t, err)
	questionID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 1, "Text", "text", "", false)
	require.NoError(t, err)

	var submittedIDs []int
	for _, body := range []string{"b", "a", "c"} {
		responseID, err := respondentImpl.InsertRespondent(ctx, userOne, questionnaireID, null.TimeFrom(time.Now()))
		require.NoError(t, err)
		require.NoError(t, responseImpl.InsertResponses(ctx, responseID, []*ResponseMeta{{QuestionID: questionID, Data: body}}))
		submittedIDs = append(submittedIDs, responseID)
	}
	draftID, err := respondentImpl.InsertRespondent(ctx, userOne, questionnaireID, null.Time{})
	require.NoError(t, err)

	collect := func(filter usecase.ResponseFilter) ([]int, error) {
		var ids []int
		err := respondentImpl.StreamRespondentDetails(ctx, questionnaireID, "", filter, func(detail RespondentDetail, _ bool) error {
			ids = append(ids, detail.ResponseID)
			return nil
		})
		return ids, err
	}

	t.Run("draft filter", func(t *testing.T) {
		t.Parallel()
		submitted, draft := false, true

		ids, err := collect(usecase.ResponseFilter{IsDraft: &submitted})
		require.NoError(t, err)
		assert.Equal(t, submittedIDs, ids)

		ids, err = collect(usecase.ResponseFilter{IsDraft: &draft})
		require.NoError(t, err)
		assert.Equal(t, []int{draftID}, ids)
	})

	t.Run("sorted by answer", func(t *testing.T) {
		t.Parallel()
		submitted := false
		ids, err := collect(usecase.ResponseFilter{SortByAnswer: 1, IsDraft: &submitted})
		require.NoError(t, err)
		assert.Equal(t, []int{submittedIDs[1], submittedIDs[0], submittedIDs[2]}, ids)
	})

	t.Run("invalid sort is rejected before yielding", func(t *testing.T) {
		t.Parallel()
		for _, filter := range []usecase.ResponseFilter{{Sort: usecase.ResponseSort(255)}, {SortByAnswer: 2}, {SortByAnswer: -2}} {
			ids, err := collect(filter)
			assert.Error(t, err, filter)
			assert.Empty(t, ids, filter)
		}
	})

	// yield がエラーを返したら以降の回答を流さず、そのエラーをそのまま返す
	for name, filter := range map[string]usecase.ResponseFilter{"default": {}, "answer": {SortByAnswer: 1}} {
		t.Run("yield error stops streaming/"+name, func(t *testing.T) {
			t.Parallel()
			errStop := errors.New("client disconnected")
			calls := 0
			err := respondentImpl.StreamRespondentDetails(ctx, questionnaireID, "", filter, func(RespondentDetail, bool) error {
				calls++
				return errStop
			})
			assert.ErrorIs(t, err, errStop)
			assert.Equal(t, 1, calls)
		})
	}
}
