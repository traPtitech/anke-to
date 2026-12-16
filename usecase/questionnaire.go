package usecase

import (
	"errors"
	"math"
	"time"

	"github.com/traPtitech/anke-to/domain"
)

const MaxTitleLength = 1024

var (
	ErrInvalidTitle         = errors.New("invalid title")
	ErrDueDateInPast        = errors.New("invalid resTimeLimit")
	ErrNoAdministrators     = errors.New("no administrators")
	ErrInvalidAdministrator = errors.New("invalid administrator: traP cannot be an administrator")
	ErrAnonymityRevert      = errors.New("unable to change the questionnaire from anonymous to non-anonymous")

	ErrInvalidQuestionType = errors.New("invalid question type")
	ErrInvalidMaxLength    = errors.New("invalid max_length")
	ErrInvalidNumberRange  = errors.New("invalid number")
	ErrInvalidScale        = errors.New("invalid scale")
)

// ValidateQuestionnaireFields 作成・編集で共通の、回答期限とタイトルの検証
func ValidateQuestionnaireFields(title string, due *time.Time, now time.Time) error {
	if due != nil && due.Before(now) {
		return ErrDueDateInPast
	}
	if len(title) == 0 || len(title) > MaxTitleLength {
		return ErrInvalidTitle
	}
	return nil
}

// ValidateAdministrators 個人とグループを展開した管理者の検証
func ValidateAdministrators(admins []string) error {
	if len(admins) == 0 {
		return ErrNoAdministrators
	}
	if domain.ValidateAdministrators(admins) != domain.DecisionAllowed {
		return ErrInvalidAdministrator
	}
	return nil
}

// CheckAnonymityChange 匿名のアンケートは匿名でなくできない
func CheckAnonymityChange(currentlyAnonymous, nextIsAnonymous bool) error {
	if domain.AuthorizeAnonymityChange(currentlyAnonymous, nextIsAnonymous) != domain.DecisionAllowed {
		return ErrAnonymityRevert
	}
	return nil
}

// ScaleSpec 目盛りの設問の範囲とラベル
type ScaleSpec struct {
	Min      int
	Max      int
	MinLabel string
	MaxLabel string
}

// QuestionSpec 作成・編集で送られた設問。ID が nil なら新しい設問
type QuestionSpec struct {
	ID          *int
	Title       string
	Description string
	IsRequired  bool
	Type        domain.QuestionType
	Options     []string
	Scale       ScaleSpec
	MaxLength   *int
	MinValue    *float64
	MaxValue    *float64
}

// Validate 設問の種類ごとの設定を検証する
func (q QuestionSpec) Validate() error {
	switch q.Type {
	case domain.QuestionText, domain.QuestionTextLong:
		if q.MaxLength != nil && (*q.MaxLength <= 0 || *q.MaxLength > math.MaxInt32) {
			return ErrInvalidMaxLength
		}
	case domain.QuestionNumber:
		if q.MinValue != nil && q.MaxValue != nil && *q.MinValue > *q.MaxValue {
			return ErrInvalidNumberRange
		}
	case domain.QuestionScale:
		if q.Scale.Max < q.Scale.Min {
			return ErrInvalidScale
		}
	case domain.QuestionSingleChoice, domain.QuestionMultipleChoice:
	default:
		return ErrInvalidQuestionType
	}
	return nil
}

// QuestionsToDelete 保存済みの設問のうち、編集後に残らないもの
func QuestionsToDelete(stored []int, kept []int) []int {
	keep := make(map[int]struct{}, len(kept))
	for _, id := range kept {
		keep[id] = struct{}{}
	}
	var deleted []int
	for _, id := range stored {
		if _, ok := keep[id]; !ok {
			deleted = append(deleted, id)
		}
	}
	return deleted
}
