package domain

import "strings"

// QuestionType 設問の種類。値は DB の questions.type 列に保存する文字列
type QuestionType string

const (
	QuestionText           QuestionType = "Text"
	QuestionTextLong       QuestionType = "TextArea"
	QuestionNumber         QuestionType = "Number"
	QuestionSingleChoice   QuestionType = "MultipleChoice"
	QuestionMultipleChoice QuestionType = "Checkbox"
	QuestionScale          QuestionType = "LinearScale"
)

// QuestionTypes すべての設問の種類
var QuestionTypes = []QuestionType{
	QuestionText,
	QuestionTextLong,
	QuestionNumber,
	QuestionSingleChoice,
	QuestionMultipleChoice,
	QuestionScale,
}

func (t QuestionType) IsKnown() bool {
	for _, known := range QuestionTypes {
		if t == known {
			return true
		}
	}
	return false
}

func (t QuestionType) HasOptions() bool {
	return t == QuestionSingleChoice || t == QuestionMultipleChoice
}

// HasValidation 文字数や数値の範囲の制約を持つ種類か
func (t QuestionType) HasValidation() bool {
	return t == QuestionText || t == QuestionTextLong || t == QuestionNumber
}

// IsAnswerFilled 必須の設問に答えたとみなせるか。文字の設問は空白だけなら未回答とする
func (t QuestionType) IsAnswerFilled(value string) bool {
	if t == QuestionText || t == QuestionTextLong {
		return strings.TrimSpace(value) != ""
	}
	return value != ""
}
