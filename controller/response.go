package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

// Response Responseの構造体
type Response struct {
	model.IQuestionnaire
	model.IRespondent
	model.IResponse
	model.ITarget
	model.IQuestion
	model.IOption
	model.IValidation
	model.IScaleLabel
	model.ITransaction
}

func NewResponse(
	questionnaire model.IQuestionnaire,
	respondent model.IRespondent,
	response model.IResponse,
	target model.ITarget,
	question model.IQuestion,
	option model.IOption,
	validation model.IValidation,
	scaleLabel model.IScaleLabel,
	transaction model.ITransaction,
) *Response {
	return &Response{
		IQuestionnaire: questionnaire,
		IRespondent:    respondent,
		IResponse:      response,
		ITarget:        target,
		IQuestion:      question,
		IOption:        option,
		IValidation:    validation,
		IScaleLabel:    scaleLabel,
		ITransaction:   transaction,
	}
}

func (r *Response) GetMyResponses(ctx echo.Context, params openapi.GetMyResponsesParams, userID string) (openapi.ResponsesWithQuestionnaireInfo, error) {
	res := openapi.ResponsesWithQuestionnaireInfo{
		ResponseGroups: []openapi.ResponseWithQuestionnaireInfoItem{},
	}

	var pageNum int
	if params.Page == nil {
		pageNum = 1
	} else {
		pageNum = int(*params.Page)
	}
	if pageNum < 1 {
		pageNum = 1
	}
	var questionnaireIDs []int
	if params.QuestionnaireIDs == nil {
		questionnaireIDs = nil
	} else {
		questionnaireIDs = *params.QuestionnaireIDs
	}

	responseGroups, pageMax, err := r.IRespondent.GetMyResponseGroups(ctx.Request().Context(), userID, questionnaireIDs, params.IsDraft, pageNum)
	if err != nil {
		if errors.Is(err, model.ErrTooLargePageNum) {
			ctx.Logger().Infof("invalid myResponses params: %+v", err)
			return openapi.ResponsesWithQuestionnaireInfo{}, echo.NewHTTPError(http.StatusBadRequest, err)
		}
		ctx.Logger().Errorf("failed to get my response groups: %+v", err)
		return openapi.ResponsesWithQuestionnaireInfo{}, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get questionnaire responses: %w", err))
	}
	res.PageMax = pageMax

	for _, responseGroup := range responseGroups {
		var responseDueDateTime *time.Time
		if responseGroup.QuestionnaireInfo.ResponseDueDateTime.Valid {
			dueDateTime := responseGroup.QuestionnaireInfo.ResponseDueDateTime.Time
			responseDueDateTime = &dueDateTime
		}

		groupItem := openapi.ResponseWithQuestionnaireInfoItem{
			QuestionnaireInfo: openapi.QuestionnaireInfo{
				CreatedAt:           responseGroup.QuestionnaireInfo.CreatedAt,
				IsTargetingMe:       responseGroup.QuestionnaireInfo.IsTargetingMe,
				ModifiedAt:          responseGroup.QuestionnaireInfo.ModifiedAt,
				ResponseDueDateTime: responseDueDateTime,
				Title:               responseGroup.QuestionnaireInfo.Title,
			},
			Responses: []openapi.Response{},
		}

		for _, responseDetail := range responseGroup.Responses {
			respondent := userID
			response, err := respondentDetail2ResponseWithMetadata(ctx, responseDetail, &respondent, responseGroup.QuestionnaireInfo.IsAnonymous)
			if err != nil {
				ctx.Logger().Errorf("failed to convert respondent detail into response: %+v", err)
				return openapi.ResponsesWithQuestionnaireInfo{}, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to convert respondent detail into response: %w", err))
			}

			groupItem.Responses = append(groupItem.Responses, response)
		}

		res.ResponseGroups = append(res.ResponseGroups, groupItem)
	}

	return res, nil
}

func (r *Response) GetResponse(ctx echo.Context, responseID openapi.ResponseIDInPath) (openapi.Response, error) {
	responseDetail, err := r.IRespondent.GetRespondentDetail(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			ctx.Logger().Errorf("failed to find response by response ID: %+v", err)
			return openapi.Response{}, echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("failed to find response by response ID: %w", err))
		}
		ctx.Logger().Errorf("failed to get respondent detail: %+v", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get respondent detail: %w", err))
	}

	res, err := respondentDetail2Response(ctx, responseDetail)
	if err != nil {
		ctx.Logger().Errorf("failed to convert respondent detail into response: %+v", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to convert respondent detail into response: %w", err))
	}

	return res, nil
}

func (r *Response) DeleteResponse(ctx echo.Context, responseID openapi.ResponseIDInPath) error {
	resp, err := r.IRespondent.GetRespondent(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			ctx.Logger().Infof("failed to find response by response ID: %+v", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("failed to find response by response ID: %w", err))
		}
		ctx.Logger().Errorf("failed to get respondent: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get respondent: %w", err))
	}

	err = r.ITransaction.Do(ctx.Request().Context(), nil, func(c context.Context) error {
		// アンケート削除等の親->子ロック順序と揃え、同時実行時のデッドロックを防ぐ
		lockedQ, err := r.IQuestionnaire.LockQuestionnaireForUpdate(c, resp.QuestionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				ctx.Logger().Infof("questionnaire not found for response: %+v", err)
				return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("questionnaire not found: %w", err))
			}
			ctx.Logger().Errorf("failed to lock questionnaire: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to lock questionnaire: %w", err))
		}

		lockedResp, err := r.IRespondent.LockRespondentForUpdate(c, responseID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				ctx.Logger().Infof("failed to find response by response ID: %+v", err)
				return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("failed to find response by response ID: %w", err))
			}
			ctx.Logger().Errorf("failed to lock respondent: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to lock respondent: %w", err))
		}
		if lockedResp.QuestionnaireID != lockedQ.ID {
			return echo.NewHTTPError(http.StatusInternalServerError, errors.New("respondent questionnaire mismatch"))
		}
		decision := domain.AuthorizeResponseMutation(
			domain.QuestionnaireAccess{
				IsPublished: lockedQ.IsPublished,
				IsDueOver:   lockedQ.ResTimeLimit.Valid && lockedQ.ResTimeLimit.Time.Before(time.Now()),
			},
			domain.ResponseAccess{IsOwner: true},
			domain.ActorRole{IsAdmin: true},
		)
		if decision != domain.DecisionAllowed {
			if !lockedQ.IsPublished {
				return echo.NewHTTPError(decision.HTTPStatus(), "The questionnaire is not published.")
			}
			ctx.Logger().Errorf("unable delete the expired response")
			return echo.NewHTTPError(decision.HTTPStatus(), fmt.Errorf("unable delete the expired response"))
		}

		err = r.IRespondent.DeleteRespondent(c, responseID)
		if err != nil {
			ctx.Logger().Errorf("failed to delete respondent: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to delete respondent: %w", err))
		}

		err = r.IResponse.DeleteResponse(c, responseID)
		if err != nil && !errors.Is(err, model.ErrNoRecordDeleted) {
			ctx.Logger().Errorf("failed to delete response: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to delete response: %w", err))
		}

		return nil
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		ctx.Logger().Errorf("failed to delete response: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to delete response: %w", err))
	}

	return nil
}

func validateAndConvertResponseBody(
	reqCtx context.Context,
	ctx echo.Context,
	body []openapi.NewResponseBody,
	isDraft bool,
	questions []model.Questions,
	validationRepo model.IValidation,
	optionRepo model.IOption,
	scaleLabelRepo model.IScaleLabel,
) ([]*model.ResponseMeta, error) {
	questionIDs := make([]int, len(questions))
	questionTypes := make(map[int]string, len(questions))
	questionRequired := make(map[int]bool, len(questions))
	for i, question := range questions {
		questionIDs[i] = question.ID
		questionTypes[question.ID] = question.Type
		questionRequired[question.ID] = question.IsRequired
	}

	validations, err := validationRepo.GetValidations(reqCtx, questionIDs)
	if err != nil {
		ctx.Logger().Errorf("failed to get validations: %+v", err)
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	validationMap := make(map[int]model.Validations, len(validations))
	for _, validation := range validations {
		validationMap[validation.QuestionID] = validation
	}

	options, err := optionRepo.GetOptions(reqCtx, questionIDs)
	if err != nil {
		ctx.Logger().Errorf("failed to get options: %+v", err)
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	optionMap := make(map[int][]model.Options, len(options))
	for _, option := range options {
		optionMap[option.QuestionID] = append(optionMap[option.QuestionID], option)
	}

	scaleLabels, err := scaleLabelRepo.GetScaleLabels(reqCtx, questionIDs)
	if err != nil {
		ctx.Logger().Errorf("failed to get scale labels: %+v", err)
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	scaleLabelMap := make(map[int]model.ScaleLabels, len(scaleLabels))
	for _, scaleLabel := range scaleLabels {
		scaleLabelMap[scaleLabel.QuestionID] = scaleLabel
	}

	responseMetas, err := responseBody2ResponseMetas(body, questions, optionMap)
	if err != nil {
		if errors.Is(err, errUnknownStoredQuestionType) {
			return nil, echo.NewHTTPError(http.StatusInternalServerError, err)
		}
		ctx.Logger().Infof("invalid response body: %+v", err)
		return nil, echo.NewHTTPError(http.StatusBadRequest, fmt.Errorf("invalid response body: %w", err))
	}

	for _, responseMeta := range responseMetas {
		if isRequiredResponseFilled(questionTypes[responseMeta.QuestionID], responseMeta.Data) {
			questionRequired[responseMeta.QuestionID] = false
		}
		switch questionTypes[responseMeta.QuestionID] {
		case "Text", "TextArea":
			if !isDraft {
				validation := validationMap[responseMeta.QuestionID]
				if err := validationRepo.CheckTextValidation(validation, responseMeta.Data); err != nil {
					ctx.Logger().Errorf("invalid text: %+v", err)
					return nil, echo.NewHTTPError(http.StatusBadRequest, err)
				}
			}
		case "Number":
			if !isDraft {
				validation := validationMap[responseMeta.QuestionID]
				if err := validationRepo.CheckNumberValidation(validation, responseMeta.Data); err != nil {
					ctx.Logger().Errorf("invalid number: %+v", err)
					return nil, echo.NewHTTPError(http.StatusBadRequest, err)
				}
			}
		case "Checkbox", "MultipleChoice":
		case "LinearScale":
			if !isDraft {
				label, ok := scaleLabelMap[responseMeta.QuestionID]
				if !ok {
					ctx.Logger().Errorf("scale label not found for question %d", responseMeta.QuestionID)
					return nil, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("scale label not found for question %d", responseMeta.QuestionID))
				}
				if err := scaleLabelRepo.CheckScaleLabel(label, responseMeta.Data); err != nil {
					ctx.Logger().Errorf("invalid scale: %+v", err)
					return nil, echo.NewHTTPError(http.StatusBadRequest, err)
				}
			}
		default:
			ctx.Logger().Errorf("invalid question id: %+v", responseMeta.QuestionID)
			return nil, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("invalid question id: %d", responseMeta.QuestionID))
		}
	}

	if !isDraft {
		for _, question := range questions {
			if questionRequired[question.ID] {
				ctx.Logger().Errorf("required question is not answered: %+v", question.ID)
				return nil, echo.NewHTTPError(http.StatusBadRequest, "required question is not answered")
			}
		}
	}

	return responseMetas, nil
}

func (r *Response) EditResponse(ctx echo.Context, responseID openapi.ResponseIDInPath, req openapi.EditResponseJSONRequestBody) error {
	limit, err := r.IQuestionnaire.GetQuestionnaireLimitByResponseID(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			ctx.Logger().Infof("failed to find response by response ID: %+v", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("failed to find response by response ID: %w", err))
		}
		ctx.Logger().Errorf("failed to get questionnaire limit by response ID: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get questionnaire limit by response ID: %w", err))
	}

	if limit.Valid && limit.Time.Before(time.Now()) {
		ctx.Logger().Info("unable to edit the expired response")
		return echo.NewHTTPError(http.StatusMethodNotAllowed, fmt.Errorf("unable edit the expired response"))
	}

	respondentDetail, err := r.IRespondent.GetRespondentDetail(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("failed to find response by response ID: %w", err))
		}
		ctx.Logger().Errorf("failed to get respondent detail: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get respondent detail: %w", err))
	}

	privInfo, err := r.IQuestionnaire.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx.Request().Context(), "", respondentDetail.QuestionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("questionnaire not found: %w", err))
		}
		ctx.Logger().Errorf("failed to get questionnaire privilege info: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get questionnaire privilege info: %w", err))
	}
	if decision := domain.AuthorizeResponseMutation(
		domain.QuestionnaireAccess{IsPublished: privInfo.IsPublished},
		domain.ResponseAccess{IsOwner: true},
		domain.ActorRole{IsAdmin: true},
	); decision != domain.DecisionAllowed {
		return echo.NewHTTPError(decision.HTTPStatus(), "The questionnaire is not published.")
	}

	if decision := domain.AuthorizeResponseDraftTransition(respondentDetail.SubmittedAt.Valid, req.IsDraft); decision != domain.DecisionAllowed {
		ctx.Logger().Infof("unable to update the response to draft")
		return echo.NewHTTPError(decision.HTTPStatus(), "unable to update the response to draft")
	}

	err = r.ITransaction.Do(ctx.Request().Context(), nil, func(c context.Context) error {
		lockedQ, err := r.IQuestionnaire.LockQuestionnaireForUpdate(c, respondentDetail.QuestionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("questionnaire not found: %w", err))
			}
			ctx.Logger().Errorf("failed to lock questionnaire: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to lock questionnaire: %w", err))
		}

		lockedResp, err := r.IRespondent.LockRespondentForUpdate(c, responseID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, fmt.Errorf("failed to find response by response ID: %w", err))
			}
			ctx.Logger().Errorf("failed to lock respondent: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to lock respondent: %w", err))
		}
		if lockedResp.QuestionnaireID != lockedQ.ID {
			return echo.NewHTTPError(http.StatusInternalServerError, errors.New("respondent questionnaire mismatch"))
		}
		if decision := domain.AuthorizeResponseMutation(
			domain.QuestionnaireAccess{
				IsPublished: lockedQ.IsPublished,
				IsDueOver:   lockedQ.ResTimeLimit.Valid && lockedQ.ResTimeLimit.Time.Before(time.Now()),
			},
			domain.ResponseAccess{IsOwner: true},
			domain.ActorRole{IsAdmin: true},
		); decision != domain.DecisionAllowed {
			if !lockedQ.IsPublished {
				return echo.NewHTTPError(decision.HTTPStatus(), "The questionnaire is not published.")
			}
			return echo.NewHTTPError(decision.HTTPStatus(), fmt.Errorf("unable edit the expired response"))
		}
		if decision := domain.AuthorizeResponseDraftTransition(lockedResp.SubmittedAt.Valid, req.IsDraft); decision != domain.DecisionAllowed {
			return echo.NewHTTPError(decision.HTTPStatus(), "unable to update the response to draft")
		}

		questions, err := r.IQuestion.GetQuestions(c, lockedResp.QuestionnaireID)
		if err != nil {
			ctx.Logger().Errorf("failed to get questions: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get questions: %w", err))
		}

		responseMetas, err := validateAndConvertResponseBody(
			c, ctx, req.Body, req.IsDraft, questions,
			r.IValidation, r.IOption, r.IScaleLabel,
		)
		if err != nil {
			return err
		}

		err = r.IResponse.DeleteResponse(c, responseID)
		if err != nil && !errors.Is(err, model.ErrNoRecordDeleted) {
			ctx.Logger().Errorf("failed to delete response: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to delete response: %w", err))
		}
		if !lockedResp.SubmittedAt.Valid && !req.IsDraft {
			err = r.IRespondent.UpdateSubmittedAt(c, responseID)
			if err != nil {
				ctx.Logger().Errorf("failed to update submitted at: %+v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to update submitted at: %w", err))
			}
		}
		err = r.IRespondent.UpdateModifiedAt(c, responseID)
		if err != nil {
			ctx.Logger().Errorf("failed to update modified at: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to update modified at: %w", err))
		}

		if len(responseMetas) > 0 {
			err = r.IResponse.InsertResponses(c, responseID, responseMetas)
			if err != nil {
				ctx.Logger().Errorf("failed to insert responses: %+v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to insert responses: %w", err))
			}
		}

		return nil
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		ctx.Logger().Errorf("failed to update response: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to update response: %w", err))
	}

	return nil
}
