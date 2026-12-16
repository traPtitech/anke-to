// Package usecase は各ユースケースの純粋な判断 (入力の正規化・検証・保存内容の組み立て) を持つ。
// DB・Echo・OpenAPI には依存しない。
package usecase

// QuestionnaireSearch アンケート一覧の検索条件
type QuestionnaireSearch struct {
	UserID                string
	Sort                  string
	Search                string
	PageNum               int
	OnlyTargetingMe       bool
	OnlyAdministratedByMe bool
	NotOverDue            bool
	HasMyResponse         *bool
	HasMyDraft            *bool
	IsDraft               *bool
	CountOnly             bool
}

// NormalizeQuestionnaireSearch 下書きは自分が管理するものに限り、
// 下書きの指定も管理者での絞り込みもなければ公開済みだけにする
func NormalizeQuestionnaireSearch(s QuestionnaireSearch) QuestionnaireSearch {
	s.PageNum = NormalizePage(s.PageNum)
	if s.IsDraft != nil && *s.IsDraft {
		s.OnlyAdministratedByMe = true
	}
	if !s.OnlyAdministratedByMe && s.IsDraft == nil {
		published := false
		s.IsDraft = &published
	}
	return s
}

// NormalizePage 1未満 (省略を含む) のページ番号を1ページ目にする
func NormalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

// ResponseFilter アンケートの回答一覧の絞り込み
type ResponseFilter struct {
	Sort           string
	OnlyMyResponse bool
	IsDraft        *bool
}

// NormalizeResponseFilter 下書きは自分のものに限り、どちらの指定もなければ提出済みだけにする
func NormalizeResponseFilter(f ResponseFilter) ResponseFilter {
	if f.IsDraft != nil && *f.IsDraft {
		f.OnlyMyResponse = true
	}
	if !f.OnlyMyResponse && f.IsDraft == nil {
		submitted := false
		f.IsDraft = &submitted
	}
	return f
}
