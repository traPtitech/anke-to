package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func boolPtr(v bool) *bool { return &v }

func TestNormalizeQuestionnaireSearch(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name                  string
		in                    QuestionnaireSearch
		wantPage              int
		wantOnlyAdministrated bool
		wantIsDraft           *bool
	}{
		{"省略時は1ページ目の公開済みだけ", QuestionnaireSearch{}, 1, false, boolPtr(false)},
		{"負のページは1ページ目", QuestionnaireSearch{PageNum: -3}, 1, false, boolPtr(false)},
		{"ページ番号はそのまま", QuestionnaireSearch{PageNum: 4}, 4, false, boolPtr(false)},
		{"下書きは自分が管理するものだけ", QuestionnaireSearch{IsDraft: boolPtr(true)}, 1, true, boolPtr(true)},
		{"公開済みの指定はそのまま", QuestionnaireSearch{IsDraft: boolPtr(false)}, 1, false, boolPtr(false)},
		{"管理者で絞れば下書きも含める", QuestionnaireSearch{OnlyAdministratedByMe: true}, 1, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := NormalizeQuestionnaireSearch(tc.in)
			assert.Equal(t, tc.wantPage, got.PageNum)
			assert.Equal(t, tc.wantOnlyAdministrated, got.OnlyAdministratedByMe)
			assert.Equal(t, tc.wantIsDraft, got.IsDraft)
		})
	}

	in := QuestionnaireSearch{IsDraft: boolPtr(true)}
	_ = NormalizeQuestionnaireSearch(in)
	assert.False(t, in.OnlyAdministratedByMe, "入力は書き換えない")
}

func TestNormalizeResponseFilter(t *testing.T) {
	t.Parallel()

	assert.Equal(t, ResponseFilter{IsDraft: boolPtr(false)}, NormalizeResponseFilter(ResponseFilter{}))
	assert.Equal(t, ResponseFilter{OnlyMyResponse: true, IsDraft: boolPtr(true)}, NormalizeResponseFilter(ResponseFilter{IsDraft: boolPtr(true)}))
	assert.Equal(t, ResponseFilter{OnlyMyResponse: true}, NormalizeResponseFilter(ResponseFilter{OnlyMyResponse: true}))
	assert.Equal(t, ResponseFilter{Sort: "-submitted_at", IsDraft: boolPtr(false)}, NormalizeResponseFilter(ResponseFilter{Sort: "-submitted_at", IsDraft: boolPtr(false)}))
}
