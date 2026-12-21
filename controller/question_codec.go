package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

// OpenAPI の question_type と、保存する設問の種類の対応
var (
	questionTypeFromAPI = map[string]domain.QuestionType{
		"Text":           domain.QuestionText,
		"TextLong":       domain.QuestionTextLong,
		"Number":         domain.QuestionNumber,
		"SingleChoice":   domain.QuestionSingleChoice,
		"MultipleChoice": domain.QuestionMultipleChoice,
		"Scale":          domain.QuestionScale,
	}
	questionTypeToAPI = func() map[domain.QuestionType]string {
		m := make(map[domain.QuestionType]string, len(questionTypeFromAPI))
		for api, stored := range questionTypeFromAPI {
			m[stored] = api
		}
		return m
	}()
)

// readQuestionType JSON の question_type を読む。生成コードは判別子を検証しないため自前で読む
func readQuestionType(raw []byte) (string, error) {
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return "", errors.New("failed to parse question")
	}
	value, ok := fields["question_type"]
	if !ok {
		return "", errors.New("question type is required")
	}
	questionType, ok := value.(string)
	if !ok {
		return "", errors.New("question type must be string")
	}
	return questionType, nil
}

type questionSettingsInput interface {
	MarshalJSON() ([]byte, error)
	AsQuestionSettingsSingleChoice() (openapi.QuestionSettingsSingleChoice, error)
	AsQuestionSettingsMultipleChoice() (openapi.QuestionSettingsMultipleChoice, error)
	AsQuestionSettingsScale() (openapi.QuestionSettingsScale, error)
	AsQuestionSettingsText() (openapi.QuestionSettingsText, error)
	AsQuestionSettingsTextLong() (openapi.QuestionSettingsTextLong, error)
	AsQuestionSettingsNumber() (openapi.QuestionSettingsNumber, error)
}

// questionSpecFromAPI 送られた設問を読み、種類ごとの設定を検証する。失敗は 400 の HTTPError
func questionSpecFromAPI(id *int, title, description string, isRequired bool, input questionSettingsInput) (usecase.QuestionSpec, error) {
	raw, err := input.MarshalJSON()
	if err != nil {
		return usecase.QuestionSpec{}, echo.NewHTTPError(http.StatusBadRequest, "failed to parse question")
	}
	apiType, err := readQuestionType(raw)
	if err != nil {
		return usecase.QuestionSpec{}, echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	spec := usecase.QuestionSpec{
		ID:          id,
		Title:       title,
		Description: description,
		IsRequired:  isRequired,
		Type:        questionTypeFromAPI[apiType],
	}

	switch spec.Type {
	case domain.QuestionText:
		var s openapi.QuestionSettingsText
		if s, err = input.AsQuestionSettingsText(); err == nil {
			spec.MaxLength = s.MaxLength
		}
	case domain.QuestionTextLong:
		var s openapi.QuestionSettingsTextLong
		if s, err = input.AsQuestionSettingsTextLong(); err == nil {
			spec.MaxLength = s.MaxLength
		}
	case domain.QuestionNumber:
		var s openapi.QuestionSettingsNumber
		if s, err = input.AsQuestionSettingsNumber(); err == nil {
			spec.MinValue, spec.MaxValue = s.MinValue, s.MaxValue
		}
	case domain.QuestionSingleChoice:
		var s openapi.QuestionSettingsSingleChoice
		if s, err = input.AsQuestionSettingsSingleChoice(); err == nil {
			spec.Options = s.Options
		}
	case domain.QuestionMultipleChoice:
		var s openapi.QuestionSettingsMultipleChoice
		if s, err = input.AsQuestionSettingsMultipleChoice(); err == nil {
			spec.Options = s.Options
		}
	case domain.QuestionScale:
		var s openapi.QuestionSettingsScale
		if s, err = input.AsQuestionSettingsScale(); err == nil {
			spec.Scale = usecase.ScaleSpec{Min: s.MinValue, Max: s.MaxValue}
			if s.MinLabel != nil {
				spec.Scale.MinLabel = *s.MinLabel
			}
			if s.MaxLabel != nil {
				spec.Scale.MaxLabel = *s.MaxLabel
			}
		}
	}
	if err != nil {
		return usecase.QuestionSpec{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
	}
	if err := spec.Validate(); err != nil {
		return usecase.QuestionSpec{}, usecaseHTTPError(err)
	}
	return spec, nil
}

func newQuestionSpecsFromAPI(questions []openapi.NewQuestion) ([]usecase.QuestionSpec, error) {
	specs := make([]usecase.QuestionSpec, 0, len(questions))
	for _, q := range questions {
		spec, err := questionSpecFromAPI(nil, q.Title, q.Description, q.IsRequired, q)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func editQuestionSpecsFromAPI(questions []openapi.Question) ([]usecase.QuestionSpec, error) {
	specs := make([]usecase.QuestionSpec, 0, len(questions))
	for _, q := range questions {
		spec, err := questionSpecFromAPI(q.QuestionId, q.Title, q.Description, q.IsRequired, q)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// storedQuestion 設問と、種類に応じた選択肢・目盛り・制約
type storedQuestion struct {
	model.Questions
	Options    []string
	Scale      *model.ScaleLabels
	Validation *model.Validations
}

func formatNumberBound(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}

func parseNumberBound(raw string) (*float64, error) {
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// storedQuestionFromSpec 設問を保存する形にする。ID と並び順は保存時に決まる
func storedQuestionFromSpec(spec usecase.QuestionSpec) storedQuestion {
	sq := storedQuestion{Questions: model.Questions{
		Type:        string(spec.Type),
		Body:        spec.Title,
		Description: spec.Description,
		IsRequired:  spec.IsRequired,
	}}
	switch spec.Type {
	case domain.QuestionText, domain.QuestionTextLong:
		maxLength := null.Int{}
		if spec.MaxLength != nil {
			maxLength = null.IntFrom(int64(*spec.MaxLength))
		}
		sq.Validation = &model.Validations{MaxLength: maxLength}
	case domain.QuestionNumber:
		sq.Validation = &model.Validations{MinBound: formatNumberBound(spec.MinValue), MaxBound: formatNumberBound(spec.MaxValue)}
	case domain.QuestionSingleChoice, domain.QuestionMultipleChoice:
		sq.Options = spec.Options
	case domain.QuestionScale:
		sq.Scale = &model.ScaleLabels{
			ScaleLabelLeft:  spec.Scale.MinLabel,
			ScaleLabelRight: spec.Scale.MaxLabel,
			ScaleMin:        spec.Scale.Min,
			ScaleMax:        spec.Scale.Max,
		}
	}
	return sq
}

// questionToAPI 保存済みの設問を API の形にする
func questionToAPI(sq storedQuestion) (openapi.Question, error) {
	createdAt := sq.CreatedAt
	questionID := sq.ID
	q := openapi.Question{
		CreatedAt:   &createdAt,
		Title:       sq.Body,
		Description: sq.Description,
		IsRequired:  sq.IsRequired,
		QuestionId:  &questionID,
	}
	var maxLength *int
	if sq.Validation != nil {
		if n, ok := model.EffectiveMaxLength(*sq.Validation); ok {
			maxLength = &n
		}
	}

	var err error
	switch domain.QuestionType(sq.Type) {
	case domain.QuestionText:
		err = q.FromQuestionSettingsText(openapi.QuestionSettingsText{QuestionType: "Text", MaxLength: maxLength})
	case domain.QuestionTextLong:
		err = q.FromQuestionSettingsTextLong(openapi.QuestionSettingsTextLong{QuestionType: "TextLong", MaxLength: maxLength})
	case domain.QuestionNumber:
		var minValue, maxValue *float64
		if sq.Validation != nil {
			if minValue, err = parseNumberBound(sq.Validation.MinBound); err != nil {
				return openapi.Question{}, fmt.Errorf("invalid min_bound for question %d: %w", sq.ID, err)
			}
			if maxValue, err = parseNumberBound(sq.Validation.MaxBound); err != nil {
				return openapi.Question{}, fmt.Errorf("invalid max_bound for question %d: %w", sq.ID, err)
			}
		}
		err = q.FromQuestionSettingsNumber(openapi.QuestionSettingsNumber{QuestionType: "Number", MinValue: minValue, MaxValue: maxValue})
	case domain.QuestionSingleChoice:
		err = q.FromQuestionSettingsSingleChoice(openapi.QuestionSettingsSingleChoice{QuestionType: "SingleChoice", Options: nonNilStrings(sq.Options)})
	case domain.QuestionMultipleChoice:
		err = q.FromQuestionSettingsMultipleChoice(openapi.QuestionSettingsMultipleChoice{QuestionType: "MultipleChoice", Options: nonNilStrings(sq.Options)})
	case domain.QuestionScale:
		if sq.Scale == nil {
			return openapi.Question{}, fmt.Errorf("scale label not found for question %d", sq.ID)
		}
		minLabel, maxLabel := sq.Scale.ScaleLabelLeft, sq.Scale.ScaleLabelRight
		err = q.FromQuestionSettingsScale(openapi.QuestionSettingsScale{
			QuestionType: "Scale",
			MinLabel:     &minLabel,
			MaxLabel:     &maxLabel,
			MinValue:     sq.Scale.ScaleMin,
			MaxValue:     sq.Scale.ScaleMax,
		})
	default:
		// Dropdown など旧形式の設問は従来どおり共通項目だけ返す。
		return q, nil
	}
	if err != nil {
		return openapi.Question{}, err
	}
	return q, nil
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// answerFromAPI 送られた回答の1設問分を、判別子に従って読む
func answerFromAPI(item openapi.NewResponseBody) (usecase.Answer, error) {
	invalid := func(detail string) (usecase.Answer, error) {
		return usecase.Answer{}, fmt.Errorf("%w: question %d: %s", usecase.ErrInvalidAnswer, item.QuestionId, detail)
	}
	raw, err := item.MarshalJSON()
	if err != nil {
		return invalid("failed to parse answer")
	}
	apiType, err := readQuestionType(raw)
	if err != nil {
		return invalid(err.Error())
	}
	answer := usecase.Answer{QuestionID: item.QuestionId, Type: questionTypeFromAPI[apiType]}
	switch answer.Type {
	case domain.QuestionText:
		var v openapi.ResponseBodyText
		if v, err = item.AsResponseBodyText(); err == nil {
			answer.Values = []string{v.Answer}
		}
	case domain.QuestionTextLong:
		var v openapi.ResponseBodyTextLong
		if v, err = item.AsResponseBodyTextLong(); err == nil {
			answer.Values = []string{v.Answer}
		}
	case domain.QuestionNumber:
		var v openapi.ResponseBodyNumber
		if v, err = item.AsResponseBodyNumber(); err == nil {
			answer.Values = []string{strconv.FormatFloat(v.Answer, 'f', -1, 64)}
		}
	case domain.QuestionScale:
		var v openapi.ResponseBodyScale
		if v, err = item.AsResponseBodyScale(); err == nil {
			answer.Values = []string{strconv.Itoa(v.Answer)}
		}
	case domain.QuestionSingleChoice:
		var v openapi.ResponseBodySingleChoice
		if v, err = item.AsResponseBodySingleChoice(); err == nil {
			answer.Values = []string{v.Answer}
		}
	case domain.QuestionMultipleChoice:
		var v openapi.ResponseBodyMultipleChoice
		if v, err = item.AsResponseBodyMultipleChoice(); err == nil {
			answer.Values = v.Answer
		}
	default:
		return invalid(fmt.Sprintf("unknown question_type %q", apiType))
	}
	if err != nil {
		return invalid(fmt.Sprintf("expected %s answer", apiType))
	}
	return answer, nil
}

func answersFromAPI(body []openapi.NewResponseBody) ([]usecase.Answer, error) {
	answers := make([]usecase.Answer, 0, len(body))
	for _, item := range body {
		answer, err := answerFromAPI(item)
		if err != nil {
			return nil, err
		}
		answers = append(answers, answer)
	}
	return answers, nil
}

// responseBodyToAPI 保存済みの回答を API の形にする。回答がなければ false を返す
func responseBodyToAPI(r model.ResponseBody) (openapi.ResponseBody, bool, error) {
	body := openapi.ResponseBody{QuestionId: r.QuestionID}
	var err error
	switch domain.QuestionType(r.QuestionType) {
	case domain.QuestionText:
		if !r.Body.Valid {
			return body, false, nil
		}
		err = body.FromResponseBodyText(openapi.ResponseBodyText{Answer: r.Body.String, QuestionType: "Text"})
	case domain.QuestionTextLong:
		if !r.Body.Valid {
			return body, false, nil
		}
		err = body.FromResponseBodyTextLong(openapi.ResponseBodyTextLong{Answer: r.Body.String, QuestionType: "TextLong"})
	case domain.QuestionNumber:
		if !r.Body.Valid {
			return body, false, nil
		}
		answer, parseErr := strconv.ParseFloat(r.Body.String, 64)
		if parseErr != nil {
			return body, false, fmt.Errorf("failed to convert string to float: %w", parseErr)
		}
		err = body.FromResponseBodyNumber(openapi.ResponseBodyNumber{Answer: answer, QuestionType: "Number"})
	case domain.QuestionScale:
		if !r.Body.Valid {
			return body, false, nil
		}
		answer, parseErr := strconv.Atoi(r.Body.String)
		if parseErr != nil {
			return body, false, fmt.Errorf("failed to convert string to int: %w", parseErr)
		}
		err = body.FromResponseBodyScale(openapi.ResponseBodyScale{Answer: answer, QuestionType: "Scale"})
	case domain.QuestionSingleChoice:
		if len(r.OptionResponse) == 0 {
			return body, false, nil
		}
		if len(r.OptionResponse) > 1 {
			return body, false, errors.New("too many responses")
		}
		err = body.FromResponseBodySingleChoice(openapi.ResponseBodySingleChoice{Answer: r.OptionResponse[0], QuestionType: "SingleChoice"})
	case domain.QuestionMultipleChoice:
		if len(r.OptionResponse) == 0 {
			return body, false, nil
		}
		err = body.FromResponseBodyMultipleChoice(openapi.ResponseBodyMultipleChoice{Answer: r.OptionResponse, QuestionType: "MultipleChoice"})
	default:
		return body, false, nil
	}
	if err != nil {
		return body, false, err
	}
	return body, true, nil
}
