package controller

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"gopkg.in/guregu/null.v4"
)

func questionnaireInfo2questionnaireSummary(questionnaireInfo model.QuestionnaireInfo, allResponded bool, hasMyDraft bool, hasMyResponse bool, respondedDateTimeByMe null.Time) *openapi.QuestionnaireSummary {
	res := openapi.QuestionnaireSummary{
		AllResponded:             allResponded,
		CreatedAt:                questionnaireInfo.CreatedAt,
		Description:              questionnaireInfo.Description,
		HasMyDraft:               hasMyDraft,
		HasMyResponse:            hasMyResponse,
		IsAdministratedByMe:      questionnaireInfo.IsAdministratedByMe,
		IsDuplicateAnswerAllowed: questionnaireInfo.IsDuplicateAnswerAllowed,
		IsAnonymous:              questionnaireInfo.IsAnonymous,
		IsPublished:              questionnaireInfo.IsPublished,
		IsTargetingMe:            questionnaireInfo.IsTargeted,
		ModifiedAt:               questionnaireInfo.ModifiedAt,
		QuestionnaireId:          questionnaireInfo.ID,
		ResponseViewableBy:       convertResSharedTo(questionnaireInfo.ResSharedTo),
		Title:                    questionnaireInfo.Title,
	}
	if respondedDateTimeByMe.Valid {
		res.RespondedDateTimeByMe = &respondedDateTimeByMe.Time
	} else {
		res.RespondedDateTimeByMe = nil
	}
	if questionnaireInfo.ResTimeLimit.Valid {
		res.ResponseDueDateTime = &questionnaireInfo.ResTimeLimit.Time
	} else {
		res.ResponseDueDateTime = nil
	}
	return &res
}

func convertResponseViewableBy(resShareType openapi.ResShareType) string {
	switch resShareType {
	case "admins":
		return "administrators"
	case "respondents":
		return "respondents"
	case "anyone":
		return "public"
	default:
		return "administrators"
	}
}

func convertResSharedTo(resSharedTo string) openapi.ResShareType {
	switch resSharedTo {
	case "administrators":
		return "admins"
	case "respondents":
		return "respondents"
	case "public":
		return "anyone"
	default:
		return "admins"
	}

}

func createUsersAndGroups(users []string, groups uuid.UUIDs) openapi.UsersAndGroups {
	res := openapi.UsersAndGroups{
		Users:  users,
		Groups: groups,
	}
	return res
}

func convertOptions(options []model.Options) openapi.QuestionSettingsSingleChoice {
	res := openapi.QuestionSettingsSingleChoice{
		Options: make([]string, 0, len(options)),
	}
	for _, option := range options {
		res.Options = append(res.Options, option.Body)
	}
	return res
}

func convertQuestions(ctx context.Context, questions []model.Questions) ([]openapi.Question, error) {
	res := make([]openapi.Question, 0, len(questions))
	if len(questions) == 0 {
		return res, nil
	}

	questionIDs := make([]int, len(questions))
	for i, question := range questions {
		questionIDs[i] = question.ID
	}

	optionsList, err := model.NewOption().GetOptions(ctx, questionIDs)
	if err != nil {
		return nil, err
	}
	optionsByQuestionID := make(map[int][]model.Options)
	for _, option := range optionsList {
		optionsByQuestionID[option.QuestionID] = append(optionsByQuestionID[option.QuestionID], option)
	}

	scaleLabelsList, err := model.NewScaleLabel().GetScaleLabels(ctx, questionIDs)
	if err != nil {
		return nil, err
	}
	scaleLabelsByQuestionID := make(map[int]model.ScaleLabels, len(scaleLabelsList))
	for _, scaleLabel := range scaleLabelsList {
		scaleLabelsByQuestionID[scaleLabel.QuestionID] = scaleLabel
	}

	validationsList, err := model.NewValidation().GetValidations(ctx, questionIDs)
	if err != nil {
		return nil, err
	}
	validationsByQuestionID := make(map[int]model.Validations, len(validationsList))
	for _, validation := range validationsList {
		validationsByQuestionID[validation.QuestionID] = validation
	}

	for _, question := range questions {
		createdAt := question.CreatedAt
		questionID := question.ID
		q := openapi.Question{
			CreatedAt:   &createdAt,
			Title:       question.Body,
			Description: question.Description,
			IsRequired:  question.IsRequired,
			QuestionId:  &questionID,
		}
		switch question.Type {
		case "Text":
			maxLength := resolveQuestionMaxLength(validationsByQuestionID, question.ID)
			err := q.FromQuestionSettingsText(
				openapi.QuestionSettingsText{
					QuestionType: "Text",
					MaxLength:    maxLength,
				},
			)
			if err != nil {
				return nil, err
			}
		case "TextArea":
			maxLength := resolveQuestionMaxLength(validationsByQuestionID, question.ID)
			err := q.FromQuestionSettingsTextLong(
				openapi.QuestionSettingsTextLong{
					QuestionType: "TextLong",
					MaxLength:    maxLength,
				},
			)
			if err != nil {
				return nil, err
			}
		case "Number":
			var minValue, maxValue *float64
			if validation, ok := validationsByQuestionID[question.ID]; ok {
				if validation.MinBound != "" {
					v, err := strconv.ParseFloat(validation.MinBound, 64)
					if err != nil {
						return nil, fmt.Errorf("invalid min_bound for question %d: %w", question.ID, err)
					}
					minValue = &v
				}
				if validation.MaxBound != "" {
					v, err := strconv.ParseFloat(validation.MaxBound, 64)
					if err != nil {
						return nil, fmt.Errorf("invalid max_bound for question %d: %w", question.ID, err)
					}
					maxValue = &v
				}
			}
			err := q.FromQuestionSettingsNumber(
				openapi.QuestionSettingsNumber{
					QuestionType: "Number",
					MinValue:     minValue,
					MaxValue:     maxValue,
				},
			)
			if err != nil {
				return nil, err
			}
		case "MultipleChoice":
			err = q.FromQuestionSettingsSingleChoice(
				openapi.QuestionSettingsSingleChoice{
					QuestionType: "SingleChoice",
					Options:      convertOptions(optionsByQuestionID[question.ID]).Options,
				},
			)
			if err != nil {
				return nil, err
			}
		case "Checkbox":
			err = q.FromQuestionSettingsMultipleChoice(
				openapi.QuestionSettingsMultipleChoice{
					QuestionType: "MultipleChoice",
					Options:      convertOptions(optionsByQuestionID[question.ID]).Options,
				},
			)
			if err != nil {
				return nil, err
			}
		case "LinearScale":
			scaleLabel, ok := scaleLabelsByQuestionID[question.ID]
			if !ok {
				return nil, fmt.Errorf("scale label not found for question %d", question.ID)
			}
			minLabel := scaleLabel.ScaleLabelLeft
			maxLabel := scaleLabel.ScaleLabelRight
			err = q.FromQuestionSettingsScale(
				openapi.QuestionSettingsScale{
					QuestionType: "Scale",
					MinLabel:     &minLabel,
					MaxLabel:     &maxLabel,
					MinValue:     scaleLabel.ScaleMin,
					MaxValue:     scaleLabel.ScaleMax,
				},
			)
			if err != nil {
				return nil, err
			}
		}
		res = append(res, q)
	}
	return res, nil
}

func questionnaire2QuestionnaireDetail(ctx context.Context, questionnaires model.Questionnaires, admins []string, adminUsers []string, adminGroups []uuid.UUID, targets []string, targetUsers []string, targetGroups []uuid.UUID, respondents []string) (openapi.QuestionnaireDetail, error) {
	questions, err := model.NewQuestion().GetQuestions(ctx, questionnaires.ID)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	questionsConverted, err := convertQuestions(ctx, questions)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	responseDueDateTime := &questionnaires.ResTimeLimit.Time
	if !questionnaires.ResTimeLimit.Valid {
		responseDueDateTime = nil
	}
	responseCount := len(respondents)
	uniqueRespondents := make(map[string]struct{}, len(respondents))
	for _, r := range respondents {
		uniqueRespondents[r] = struct{}{}
	}
	respondentCount := len(uniqueRespondents)

	if questionnaires.IsAnonymous {
		respondents = []string{}
	}
	res := openapi.QuestionnaireDetail{
		Admin:                    createUsersAndGroups(adminUsers, adminGroups),
		Admins:                   admins,
		CreatedAt:                questionnaires.CreatedAt,
		Description:              questionnaires.Description,
		IsDuplicateAnswerAllowed: questionnaires.IsDuplicateAnswerAllowed,
		IsAnonymous:              questionnaires.IsAnonymous,
		IsPublished:              questionnaires.IsPublished,
		ModifiedAt:               questionnaires.ModifiedAt,
		QuestionnaireId:          questionnaires.ID,
		Questions:                questionsConverted,
		Respondents:              respondents,
		RespondentCount:          &respondentCount,
		ResponseCount:            &responseCount,
		ResponseDueDateTime:      responseDueDateTime,
		ResponseViewableBy:       convertResSharedTo(questionnaires.ResSharedTo),
		Target:                   createUsersAndGroups(targetUsers, targetGroups),
		Targets:                  targets,
		Title:                    questionnaires.Title,
	}
	return res, nil
}

func respondentDetail2ResponseWithMetadata(ctx echo.Context, respondentDetail model.RespondentDetail, respondent *string, isAnonymous bool) (openapi.Response, error) {
	oResponseBodies := []openapi.ResponseBody{}
	for _, r := range respondentDetail.Responses {
		oResponseBody := openapi.ResponseBody{}
		oResponseBody.QuestionId = r.QuestionID
		isResponseExists := false
		switch r.QuestionType {
		case "Text":
			if r.Body.Valid {
				err := oResponseBody.FromResponseBodyText(
					openapi.ResponseBodyText{
						Answer:       r.Body.String,
						QuestionType: "Text",
					},
				)
				if err != nil {
					return openapi.Response{}, err
				}
				isResponseExists = true
			}
		case "TextArea":
			if r.Body.Valid {
				err := oResponseBody.FromResponseBodyTextLong(
					openapi.ResponseBodyTextLong{
						Answer:       r.Body.String,
						QuestionType: "TextLong",
					},
				)
				if err != nil {
					return openapi.Response{}, err
				}
				isResponseExists = true
			}
		case "Number":
			if r.Body.Valid {
				answer, err := strconv.ParseFloat(r.Body.String, 64)
				if err != nil {
					ctx.Logger().Errorf("failed to convert string to float: %+v", err)
					return openapi.Response{}, err
				}
				err = oResponseBody.FromResponseBodyNumber(
					openapi.ResponseBodyNumber{
						Answer:       answer,
						QuestionType: "Number",
					},
				)
				if err != nil {
					return openapi.Response{}, err
				}
				isResponseExists = true
			}
		case "Checkbox":
			if len(r.OptionResponse) > 0 {
				options := r.OptionResponse
				err := oResponseBody.FromResponseBodyMultipleChoice(
					openapi.ResponseBodyMultipleChoice{
						Answer:       options,
						QuestionType: "MultipleChoice",
					},
				)
				if err != nil {
					return openapi.Response{}, err
				}
				isResponseExists = true
			}
		case "MultipleChoice":
			if len(r.OptionResponse) > 0 {
				if len(r.OptionResponse) > 1 {
					return openapi.Response{}, errors.New("too many responses")
				}
				option := r.OptionResponse[0]
				err := oResponseBody.FromResponseBodySingleChoice(
					openapi.ResponseBodySingleChoice{
						Answer:       option,
						QuestionType: "SingleChoice",
					},
				)
				if err != nil {
					return openapi.Response{}, err
				}
				isResponseExists = true
			}
		case "LinearScale":
			if r.Body.Valid {
				answer, err := strconv.Atoi(r.Body.String)
				if err != nil {
					ctx.Logger().Errorf("failed to convert string to int: %+v", err)
					return openapi.Response{}, err
				}
				err = oResponseBody.FromResponseBodyScale(
					openapi.ResponseBodyScale{
						Answer:       answer,
						QuestionType: "Scale",
					},
				)
				if err != nil {
					return openapi.Response{}, err
				}
				isResponseExists = true
			}
		}
		if !isResponseExists {
			continue
		}
		oResponseBodies = append(oResponseBodies, oResponseBody)
	}

	if isAnonymous {
		respondent = nil
	}

	res := openapi.Response{
		Body:            oResponseBodies,
		IsAnonymous:     isAnonymous,
		IsDraft:         !respondentDetail.SubmittedAt.Valid,
		ModifiedAt:      respondentDetail.ModifiedAt,
		QuestionnaireId: respondentDetail.QuestionnaireID,
		Respondent:      respondent,
		ResponseId:      respondentDetail.ResponseID,
		SubmittedAt:     respondentDetail.SubmittedAt.Time,
	}

	return res, nil
}

func respondentDetail2Response(ctx echo.Context, respondentDetail model.RespondentDetail) (openapi.Response, error) {
	isAnonymous, err := model.NewQuestionnaire().GetResponseIsAnonymousByQuestionnaireID(ctx.Request().Context(), respondentDetail.QuestionnaireID)
	if err != nil {
		ctx.Logger().Errorf("failed to get response is anonymous: %+v", err)
		return openapi.Response{}, err
	}

	respondent := &respondentDetail.TraqID
	if isAnonymous {
		respondent = nil
	}

	return respondentDetail2ResponseWithMetadata(ctx, respondentDetail, respondent, isAnonymous)
}

// errUnknownStoredQuestionType 保存済みの設問の種別が不明なとき (リクエストではなくデータの不整合) に返す
var errUnknownStoredQuestionType = errors.New("unknown stored question type")

func responseBody2ResponseMetas(body []openapi.NewResponseBody, questions []model.Questions, optionsByQuestion map[int][]model.Options) ([]*model.ResponseMeta, error) {
	types := make(map[int]string, len(questions))
	for _, q := range questions {
		types[q.ID] = q.Type
	}
	result := make([]*model.ResponseMeta, 0, len(body))
	for _, item := range body {
		id := item.QuestionId
		kind, ok := types[id]
		if !ok {
			return nil, fmt.Errorf("unknown or duplicate question_id: %d", id)
		}
		delete(types, id)
		answers, err := decodeAnswers(item, kind, optionsByQuestion[id])
		if err != nil {
			return nil, fmt.Errorf("question %d: %w", id, err)
		}
		for _, answer := range answers {
			result = append(result, &model.ResponseMeta{QuestionID: id, Data: answer})
		}
	}
	return result, nil
}

// The generated AsResponseBody methods decode JSON but do not validate the
// discriminator. Several question types use the same JSON representation.
func decodeAnswers(item openapi.NewResponseBody, kind string, options []model.Options) ([]string, error) {
	var selected []string
	switch kind {
	case "Text":
		v, err := item.AsResponseBodyText()
		if err != nil || v.QuestionType != "Text" {
			return nil, errors.New("expected Text answer")
		}
		return []string{v.Answer}, nil
	case "TextArea":
		v, err := item.AsResponseBodyTextLong()
		if err != nil || v.QuestionType != "TextLong" {
			return nil, errors.New("expected TextLong answer")
		}
		return []string{v.Answer}, nil
	case "Number":
		v, err := item.AsResponseBodyNumber()
		if err != nil || v.QuestionType != "Number" {
			return nil, errors.New("expected Number answer")
		}
		return []string{strconv.FormatFloat(v.Answer, 'f', -1, 64)}, nil
	case "LinearScale":
		v, err := item.AsResponseBodyScale()
		if err != nil || v.QuestionType != "Scale" {
			return nil, errors.New("expected Scale answer")
		}
		return []string{strconv.Itoa(v.Answer)}, nil
	case "MultipleChoice":
		v, err := item.AsResponseBodySingleChoice()
		if err != nil || v.QuestionType != "SingleChoice" {
			return nil, errors.New("expected SingleChoice answer")
		}
		selected = []string{v.Answer}
	case "Checkbox":
		v, err := item.AsResponseBodyMultipleChoice()
		if err != nil || v.QuestionType != "MultipleChoice" || len(v.Answer) == 0 {
			return nil, errors.New("expected non-empty MultipleChoice answer")
		}
		selected = v.Answer
	default:
		return nil, fmt.Errorf("%w: %s", errUnknownStoredQuestionType, kind)
	}
	remaining := make(map[string]struct{}, len(options))
	for _, option := range options {
		remaining[option.Body] = struct{}{}
	}
	for _, answer := range selected {
		if _, ok := remaining[answer]; !ok {
			return nil, errors.New("invalid or duplicate choice")
		}
		delete(remaining, answer)
	}
	return selected, nil
}

func resolveQuestionMaxLength(validationsByQuestionID map[int]model.Validations, questionID int) *int {
	validation, ok := validationsByQuestionID[questionID]
	if !ok {
		return nil
	}
	if n, ok := model.EffectiveMaxLength(validation); ok {
		return &n
	}
	return nil
}
