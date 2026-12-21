package model

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/usecase"
)

// TestGetQuestionnairesFilters は締切・自分の回答・自分の下書きによる絞り込みを確認する。
func TestGetQuestionnairesFilters(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const user = "filter_user"
	prefix := fmt.Sprintf("filter-%d", time.Now().UnixNano())

	insert := func(name string, limit null.Time) int {
		id, err := questionnaireImpl.InsertQuestionnaire(ctx, prefix+"-"+name, "", limit, "public", true, false, true)
		require.NoError(t, err)
		return id
	}
	// overDue: 締切を過ぎていて提出済み / open: 締切前で下書きあり / noLimit: 締切なしで回答なし
	overDue := insert("over-due", null.TimeFrom(time.Now().Add(-time.Hour)))
	open := insert("open", null.TimeFrom(time.Now().Add(time.Hour)))
	noLimit := insert("no-limit", null.Time{})

	_, err := respondentImpl.InsertRespondent(ctx, user, overDue, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, user, open, null.Time{})
	require.NoError(t, err)
	// 他人の提出・下書きは自分の回答として扱わない
	_, err = respondentImpl.InsertRespondent(ctx, userTwo, noLimit, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	_, err = respondentImpl.InsertRespondent(ctx, userTwo, noLimit, null.Time{})
	require.NoError(t, err)

	yes, no := true, false
	tests := []struct {
		name          string
		notOverDue    bool
		hasMyResponse *bool
		hasMyDraft    *bool
		want          []int
	}{
		{name: "no filter", want: []int{overDue, open, noLimit}},
		{name: "not over due", notOverDue: true, want: []int{open, noLimit}},
		{name: "has my response", hasMyResponse: &yes, want: []int{overDue}},
		{name: "has no my response", hasMyResponse: &no, want: []int{open, noLimit}},
		{name: "has my draft", hasMyDraft: &yes, want: []int{open}},
		{name: "has no my draft", hasMyDraft: &no, want: []int{overDue, noLimit}},
		{name: "combined", notOverDue: true, hasMyResponse: &no, hasMyDraft: &no, want: []int{noLimit}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			page, err := questionnaireImpl.GetQuestionnaires(ctx, usecase.QuestionnaireSearch{UserID: user, Search: "^" + prefix, PageNum: 1, NotOverDue: tc.notOverDue, HasMyResponse: tc.hasMyResponse, HasMyDraft: tc.hasMyDraft})
			questionnaires, count := page.Questionnaires, page.TotalRecords
			require.NoError(t, err)

			var ids []int
			for _, questionnaire := range questionnaires {
				ids = append(ids, questionnaire.ID)
			}
			assert.ElementsMatch(t, tc.want, ids)
			assert.Equal(t, len(tc.want), count)
		})
	}
}
