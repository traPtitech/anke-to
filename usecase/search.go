// Package usecase は各ユースケースの純粋な判断 (入力の正規化・検証・保存内容の組み立て) を持つ。
// DB・Echo・OpenAPI には依存しない。
package usecase

// QuestionnaireSort のゼロ値はアンケートIDの降順。
type QuestionnaireSort uint8

const (
	QuestionnaireSortDefault QuestionnaireSort = iota
	QuestionnaireCreatedAtAsc
	QuestionnaireCreatedAtDesc
	QuestionnaireModifiedAtAsc
	QuestionnaireModifiedAtDesc
	QuestionnaireTitleAsc
	QuestionnaireTitleDesc
)

// QuestionnaireSearch アンケート一覧の検索条件
type QuestionnaireSearch struct {
	UserID                string
	Sort                  QuestionnaireSort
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

// ResponseSort のゼロ値は回答IDの昇順。
type ResponseSort uint8

const (
	ResponseSortDefault ResponseSort = iota
	ResponseSubmittedAtAsc
	ResponseSubmittedAtDesc
	ResponseModifiedAtAsc
	ResponseModifiedAtDesc
	ResponseTraQIDAsc
	ResponseTraQIDDesc
)

// ResponseFilter アンケートの回答一覧の絞り込み
type ResponseFilter struct {
	Sort           ResponseSort
	OnlyMyResponse bool
	IsDraft        *bool
	// 内部で回答内容を使って並べ替える場合の設問番号。1始まりで、負なら降順、0なら並べ替えない。
	SortByAnswer int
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
