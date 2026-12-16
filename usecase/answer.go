package usecase

import (
	"errors"
	"fmt"

	"github.com/traPtitech/anke-to/domain"
)

var (
	ErrInvalidAnswer       = errors.New("invalid response body")
	ErrRequiredUnanswered  = errors.New("required question is not answered")
	ErrInconsistentStorage = errors.New("stored question is inconsistent")
)

// Answer 送られた回答の1設問分。Values は保存する形の文字列で、選択式なら選んだ選択肢ごとに1つ
type Answer struct {
	QuestionID int
	Type       domain.QuestionType
	Values     []string
}

// AnswerableQuestion 回答の検証に使う保存済みの設問
type AnswerableQuestion struct {
	ID         int
	Type       domain.QuestionType
	IsRequired bool
	Options    []string
}

// StoredAnswer 保存する回答の1行
type StoredAnswer struct {
	QuestionID int
	Value      string
}

// AnswerChecker 文字数・数値・目盛りの範囲を確かめる。保存済みの設定が壊れていれば ErrInconsistentStorage を包んで返す
type AnswerChecker func(q AnswerableQuestion, value string) error

// BuildAnswers 回答が設問に合っているか確かめ、保存する行にする。
// 下書きでは範囲と必須の検証をしない。1つでも不正なら何も返さない
func BuildAnswers(answers []Answer, questions []AnswerableQuestion, isDraft bool, check AnswerChecker) ([]StoredAnswer, error) {
	unanswered := make(map[int]AnswerableQuestion, len(questions))
	for _, q := range questions {
		unanswered[q.ID] = q
	}

	stored := make([]StoredAnswer, 0, len(answers))
	for _, answer := range answers {
		q, ok := unanswered[answer.QuestionID]
		if !ok {
			return nil, fmt.Errorf("%w: unknown or duplicate question_id: %d", ErrInvalidAnswer, answer.QuestionID)
		}
		delete(unanswered, answer.QuestionID)
		if err := matchAnswer(q, answer); err != nil {
			return nil, fmt.Errorf("question %d: %w", answer.QuestionID, err)
		}
		for _, value := range answer.Values {
			stored = append(stored, StoredAnswer{QuestionID: q.ID, Value: value})
		}
	}

	byID := make(map[int]AnswerableQuestion, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	filled := make(map[int]bool, len(questions))
	for _, a := range stored {
		q := byID[a.QuestionID]
		if q.Type.IsAnswerFilled(a.Value) {
			filled[q.ID] = true
		}
		if isDraft || q.Type.HasOptions() {
			continue
		}
		if err := check(q, a.Value); err != nil {
			if errors.Is(err, ErrInconsistentStorage) {
				return nil, err
			}
			return nil, fmt.Errorf("%w: %w", ErrInvalidAnswer, err)
		}
	}

	if !isDraft {
		for _, q := range questions {
			if q.IsRequired && !filled[q.ID] {
				return nil, ErrRequiredUnanswered
			}
		}
	}
	return stored, nil
}

func matchAnswer(q AnswerableQuestion, answer Answer) error {
	if !q.Type.IsKnown() {
		return fmt.Errorf("%w: unknown question type %q", ErrInconsistentStorage, q.Type)
	}
	if answer.Type != q.Type {
		return fmt.Errorf("%w: expected %s answer", ErrInvalidAnswer, q.Type)
	}
	switch q.Type {
	case domain.QuestionSingleChoice:
		if len(answer.Values) != 1 {
			return fmt.Errorf("%w: expected one choice", ErrInvalidAnswer)
		}
	case domain.QuestionMultipleChoice:
		if len(answer.Values) == 0 {
			return fmt.Errorf("%w: expected non-empty choices", ErrInvalidAnswer)
		}
	default:
		if len(answer.Values) != 1 {
			return fmt.Errorf("%w: expected one value", ErrInvalidAnswer)
		}
		return nil
	}
	remaining := make(map[string]struct{}, len(q.Options))
	for _, option := range q.Options {
		remaining[option] = struct{}{}
	}
	for _, value := range answer.Values {
		if _, ok := remaining[value]; !ok {
			return fmt.Errorf("%w: invalid or duplicate choice", ErrInvalidAnswer)
		}
		delete(remaining, value)
	}
	return nil
}
