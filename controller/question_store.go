package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

// QuestionStore 設問と、その選択肢・目盛り・制約をまとめて読み書きする
type QuestionStore struct {
	questions   model.IQuestion
	options     model.IOption
	scaleLabels model.IScaleLabel
	validations model.IValidation
}

func NewQuestionStore(question model.IQuestion, option model.IOption, scaleLabel model.IScaleLabel, validation model.IValidation) *QuestionStore {
	return &QuestionStore{questions: question, options: option, scaleLabels: scaleLabel, validations: validation}
}

// load アンケートの設問を、設定とあわせて並び順どおりに読む
func (s *QuestionStore) load(ctx context.Context, questionnaireID int) ([]storedQuestion, error) {
	questions, err := s.questions.GetQuestions(ctx, questionnaireID)
	if err != nil {
		return nil, fmt.Errorf("failed to get questions: %w", err)
	}
	if len(questions) == 0 {
		return []storedQuestion{}, nil
	}
	ids := make([]int, len(questions))
	for i, q := range questions {
		ids[i] = q.ID
	}

	options, err := s.options.GetOptions(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get options: %w", err)
	}
	optionsByID := make(map[int][]string, len(questions))
	for _, o := range options {
		optionsByID[o.QuestionID] = append(optionsByID[o.QuestionID], o.Body)
	}
	scaleLabels, err := s.scaleLabels.GetScaleLabels(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get scale labels: %w", err)
	}
	scaleByID := make(map[int]model.ScaleLabels, len(scaleLabels))
	for _, l := range scaleLabels {
		scaleByID[l.QuestionID] = l
	}
	validations, err := s.validations.GetValidations(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to get validations: %w", err)
	}
	validationByID := make(map[int]model.Validations, len(validations))
	for _, v := range validations {
		validationByID[v.QuestionID] = v
	}

	stored := make([]storedQuestion, 0, len(questions))
	for _, q := range questions {
		sq := storedQuestion{Questions: q, Options: optionsByID[q.ID]}
		if l, ok := scaleByID[q.ID]; ok {
			sq.Scale = &l
		}
		if v, ok := validationByID[q.ID]; ok {
			sq.Validation = &v
		}
		stored = append(stored, sq)
	}
	return stored, nil
}

// insert 設問を num 番目に追加し、その ID を返す
func (s *QuestionStore) insert(ctx context.Context, questionnaireID, num int, spec usecase.QuestionSpec) (int, error) {
	sq := storedQuestionFromSpec(spec)
	questionID, err := s.questions.InsertQuestion(ctx, questionnaireID, 1, num, sq.Type, sq.Body, sq.Description, sq.IsRequired)
	if err != nil {
		return 0, fmt.Errorf("failed to insert question: %w", err)
	}
	for i, option := range sq.Options {
		if err := s.options.InsertOption(ctx, questionID, i+1, option); err != nil {
			return 0, fmt.Errorf("failed to insert option: %w", err)
		}
	}
	if sq.Scale != nil {
		if err := s.scaleLabels.InsertScaleLabel(ctx, questionID, *sq.Scale); err != nil {
			return 0, fmt.Errorf("failed to insert scale label: %w", err)
		}
	}
	if sq.Validation != nil {
		if err := s.validations.InsertValidation(ctx, questionID, *sq.Validation); err != nil {
			return 0, fmt.Errorf("failed to insert validation: %w", err)
		}
	}
	return questionID, nil
}

// update 既存の設問を num 番目として書き換える。preservedRegex は保存済みの正規表現の制約で、そのまま残す
func (s *QuestionStore) update(ctx context.Context, questionnaireID, num int, spec usecase.QuestionSpec, preservedRegex string) error {
	sq := storedQuestionFromSpec(spec)
	questionID := *spec.ID
	err := s.questions.UpdateQuestion(ctx, questionnaireID, 1, num, sq.Type, sq.Body, sq.Description, sq.IsRequired, questionID)
	if err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
		return fmt.Errorf("failed to update question: %w", err)
	}
	if spec.Type.HasOptions() {
		if err := s.options.UpdateOptions(ctx, sq.Options, questionID); err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
			return fmt.Errorf("failed to update options: %w", err)
		}
	}
	if sq.Scale != nil {
		if err := s.scaleLabels.UpdateScaleLabel(ctx, questionID, *sq.Scale); err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
			return fmt.Errorf("failed to update scale label: %w", err)
		}
	}
	if sq.Validation != nil {
		validation := *sq.Validation
		validation.RegexPattern = preservedRegex
		if err := s.validations.UpdateValidation(ctx, questionID, validation); err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
			return fmt.Errorf("failed to update validation: %w", err)
		}
	}
	return nil
}

// preservedRegexes 既存の設問の正規表現の制約のうち、編集後も残すもの。
// 旧形式の文字数制限 (^.{0,N}$) は max_length に置き換わるため残さない
func (s *QuestionStore) preservedRegexes(ctx context.Context, questionIDs []int) (map[int]string, error) {
	preserved := make(map[int]string, len(questionIDs))
	if len(questionIDs) == 0 {
		return preserved, nil
	}
	validations, err := s.validations.GetValidations(ctx, questionIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing validations: %w", err)
	}
	for _, v := range validations {
		if v.RegexPattern == "" {
			continue
		}
		if _, isLegacy := model.ParseLegacyMaxLengthRegex(v.RegexPattern); !isLegacy {
			preserved[v.QuestionID] = v.RegexPattern
		}
	}
	return preserved, nil
}

// deleteAll アンケートの設問を設定ごと消す
func (s *QuestionStore) deleteAll(ctx context.Context, questionnaireID int) error {
	questions, err := s.questions.GetQuestions(ctx, questionnaireID)
	if err != nil {
		return fmt.Errorf("failed to get questions: %w", err)
	}
	for _, question := range questions {
		if err := s.options.DeleteOptions(ctx, question.ID); err != nil {
			return fmt.Errorf("failed to delete options: %w", err)
		}
		questionType := domain.QuestionType(question.Type)
		if questionType == domain.QuestionScale {
			if err := s.scaleLabels.DeleteScaleLabel(ctx, question.ID); err != nil {
				return fmt.Errorf("failed to delete scale label: %w", err)
			}
		}
		if questionType.HasValidation() {
			if err := s.validations.DeleteValidation(ctx, question.ID); err != nil {
				return fmt.Errorf("failed to delete validation: %w", err)
			}
		}
		if err := s.questions.DeleteQuestion(ctx, question.ID); err != nil {
			return fmt.Errorf("failed to delete question: %w", err)
		}
	}
	return nil
}

// answerableQuestions 回答の検証に使う形にする
func answerableQuestions(questions []storedQuestion) []usecase.AnswerableQuestion {
	answerable := make([]usecase.AnswerableQuestion, 0, len(questions))
	for _, q := range questions {
		answerable = append(answerable, usecase.AnswerableQuestion{
			ID:         q.ID,
			Type:       domain.QuestionType(q.Type),
			IsRequired: q.IsRequired,
			Options:    q.Options,
		})
	}
	return answerable
}

// answerChecker 保存済みの制約で回答の値を確かめる
func (s *QuestionStore) answerChecker(questions []storedQuestion) usecase.AnswerChecker {
	byID := make(map[int]storedQuestion, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	return func(q usecase.AnswerableQuestion, value string) error {
		sq := byID[q.ID]
		var validation model.Validations
		if sq.Validation != nil {
			validation = *sq.Validation
		}
		switch q.Type {
		case domain.QuestionText, domain.QuestionTextLong:
			return s.validations.CheckTextValidation(validation, value)
		case domain.QuestionNumber:
			return s.validations.CheckNumberValidation(validation, value)
		case domain.QuestionScale:
			if sq.Scale == nil {
				return fmt.Errorf("%w: scale label not found for question %d", usecase.ErrInconsistentStorage, q.ID)
			}
			return s.scaleLabels.CheckScaleLabel(*sq.Scale, value)
		}
		return nil
	}
}

// buildAnswers 回答を保存済みの設問と照らし合わせ、保存する行にする。拒否は HTTPError で返す
func (s *QuestionStore) buildAnswers(ctx context.Context, questionnaireID int, body []openapi.NewResponseBody, isDraft bool) ([]*model.ResponseMeta, error) {
	questions, err := s.load(ctx, questionnaireID)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	answers, err := answersFromAPI(body)
	if err != nil {
		return nil, usecaseHTTPError(err)
	}
	stored, err := usecase.BuildAnswers(answers, answerableQuestions(questions), isDraft, s.answerChecker(questions))
	if err != nil {
		return nil, usecaseHTTPError(err)
	}
	metas := make([]*model.ResponseMeta, 0, len(stored))
	for _, a := range stored {
		metas = append(metas, &model.ResponseMeta{QuestionID: a.QuestionID, Data: a.Value})
	}
	return metas, nil
}
