package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

// Response 回答の作成・閲覧・編集・削除
type Response struct {
	questionnaires  model.IQuestionnaire
	respondents     model.IRespondent
	responses       model.IResponse
	questions       *QuestionStore
	transaction     model.ITransaction
	idempotencyKeys IdempotencyKeyRepository
}

func NewResponse(
	questionnaire model.IQuestionnaire,
	respondent model.IRespondent,
	response model.IResponse,
	questions *QuestionStore,
	transaction model.ITransaction,
	idempotencyKeys IdempotencyKeyRepository,
) *Response {
	return &Response{
		questionnaires:  questionnaire,
		respondents:     respondent,
		responses:       response,
		questions:       questions,
		transaction:     transaction,
		idempotencyKeys: idempotencyKeys,
	}
}

func (r *Response) GetMyResponses(ctx *echo.Context, params openapi.GetMyResponsesParams, userID string) (openapi.ResponsesWithQuestionnaireInfo, error) {
	res := openapi.ResponsesWithQuestionnaireInfo{
		ResponseGroups: []openapi.ResponseWithQuestionnaireInfoItem{},
	}

	pageNum := 0
	if params.Page != nil {
		pageNum = int(*params.Page)
	}
	pageNum = usecase.NormalizePage(pageNum)
	var questionnaireIDs []int
	if params.QuestionnaireIDs == nil {
		questionnaireIDs = nil
	} else {
		questionnaireIDs = *params.QuestionnaireIDs
	}

	responseGroups, pageMax, err := r.respondents.GetMyResponseGroups(ctx.Request().Context(), userID, questionnaireIDs, params.IsDraft, pageNum)
	if err != nil {
		if errors.Is(err, model.ErrTooLargePageNum) {
			ctx.Logger().InfoContext(ctx.Request().Context(), "invalid myResponses params", "error", err)
			return openapi.ResponsesWithQuestionnaireInfo{}, echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get my response groups", "error", err)
		return openapi.ResponsesWithQuestionnaireInfo{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire responses").Wrap(err)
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
			response, err := respondentDetailToAPI(responseDetail, &respondent, responseGroup.QuestionnaireInfo.IsAnonymous)
			if err != nil {
				ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to convert respondent detail into response", "error", err)
				return openapi.ResponsesWithQuestionnaireInfo{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to convert respondent detail into response").Wrap(err)
			}

			groupItem.Responses = append(groupItem.Responses, response)
		}

		res.ResponseGroups = append(res.ResponseGroups, groupItem)
	}

	return res, nil
}

func (r *Response) GetResponse(ctx *echo.Context, responseID openapi.ResponseIDInPath) (openapi.Response, error) {
	responseDetail, err := r.respondents.GetRespondentDetail(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to find response by response ID", "error", err)
			return openapi.Response{}, echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("failed to find response by response ID: %v", err))
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get respondent detail", "error", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to get respondent detail").Wrap(err)
	}

	isAnonymous, err := r.questionnaires.GetResponseIsAnonymousByQuestionnaireID(ctx.Request().Context(), responseDetail.QuestionnaireID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get response is anonymous", "error", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to get response is anonymous").Wrap(err)
	}
	res, err := respondentDetailToAPI(responseDetail, &responseDetail.TraqID, isAnonymous)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to convert respondent detail into response", "error", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to convert respondent detail into response").Wrap(err)
	}

	res.Revision = &responseDetail.Revision
	return res, nil
}

func (r *Response) DeleteResponse(ctx *echo.Context, responseID openapi.ResponseIDInPath) error {
	resp, err := r.respondents.GetRespondent(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			ctx.Logger().InfoContext(ctx.Request().Context(), "failed to find response by response ID", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("failed to find response by response ID: %v", err))
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get respondent", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get respondent").Wrap(err)
	}

	err = r.transaction.Do(ctx.Request().Context(), nil, func(c context.Context) error {
		// アンケート削除等の親->子ロック順序と揃え、同時実行時のデッドロックを防ぐ
		lockedQ, err := r.questionnaires.LockQuestionnaireForUpdate(c, resp.QuestionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				ctx.Logger().InfoContext(ctx.Request().Context(), "questionnaire not found for response", "error", err)
				return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("questionnaire not found: %v", err))
			}
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to lock questionnaire", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to lock questionnaire").Wrap(err)
		}

		lockedResp, err := r.respondents.LockRespondentForUpdate(c, responseID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				ctx.Logger().InfoContext(ctx.Request().Context(), "failed to find response by response ID", "error", err)
				return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("failed to find response by response ID: %v", err))
			}
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to lock respondent", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to lock respondent").Wrap(err)
		}
		if lockedResp.QuestionnaireID != lockedQ.ID {
			return echo.NewHTTPError(http.StatusInternalServerError, "respondent questionnaire mismatch")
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
				return echo.NewHTTPError(DecisionStatus(decision), "The questionnaire is not published.")
			}
			ctx.Logger().ErrorContext(ctx.Request().Context(), "unable delete the expired response")
			return echo.NewHTTPError(DecisionStatus(decision), "unable delete the expired response")
		}

		err = r.respondents.DeleteRespondent(c, responseID)
		if err != nil {
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to delete respondent", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete respondent").Wrap(err)
		}

		err = r.responses.DeleteResponse(c, responseID)
		if err != nil && !errors.Is(err, model.ErrNoRecordDeleted) {
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to delete response", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete response").Wrap(err)
		}

		return nil
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to delete response", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete response").Wrap(err)
	}

	return nil
}

func (r *Response) EditResponse(ctx *echo.Context, responseID openapi.ResponseIDInPath, req openapi.EditResponseJSONRequestBody) error {
	limit, err := r.questionnaires.GetQuestionnaireLimitByResponseID(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			ctx.Logger().InfoContext(ctx.Request().Context(), "failed to find response by response ID", "error", err)
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("failed to find response by response ID: %v", err))
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get questionnaire limit by response ID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire limit by response ID").Wrap(err)
	}

	if limit.Valid && limit.Time.Before(time.Now()) {
		ctx.Logger().InfoContext(ctx.Request().Context(), "unable to edit the expired response")
		return echo.NewHTTPError(http.StatusMethodNotAllowed, "unable edit the expired response")
	}

	respondentDetail, err := r.respondents.GetRespondentDetail(ctx.Request().Context(), responseID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("failed to find response by response ID: %v", err))
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get respondent detail", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get respondent detail").Wrap(err)
	}

	privInfo, err := r.questionnaires.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx.Request().Context(), "", respondentDetail.QuestionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("questionnaire not found: %v", err))
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get questionnaire privilege info", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire privilege info").Wrap(err)
	}
	if decision := domain.AuthorizeResponseMutation(
		domain.QuestionnaireAccess{IsPublished: privInfo.IsPublished},
		domain.ResponseAccess{IsOwner: true},
		domain.ActorRole{IsAdmin: true},
	); decision != domain.DecisionAllowed {
		return echo.NewHTTPError(DecisionStatus(decision), "The questionnaire is not published.")
	}

	if req.Revision != nil && *req.Revision != respondentDetail.Revision {
		return echo.NewHTTPError(http.StatusConflict, "response has been updated")
	}
	if decision := domain.AuthorizeResponseDraftTransition(respondentDetail.SubmittedAt.Valid, req.IsDraft); decision != domain.DecisionAllowed {
		ctx.Logger().InfoContext(ctx.Request().Context(), "unable to update the response to draft")
		return echo.NewHTTPError(DecisionStatus(decision), "unable to update the response to draft")
	}

	err = r.transaction.Do(ctx.Request().Context(), nil, func(c context.Context) error {
		lockedQ, err := r.questionnaires.LockQuestionnaireForUpdate(c, respondentDetail.QuestionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("questionnaire not found: %v", err))
			}
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to lock questionnaire", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to lock questionnaire").Wrap(err)
		}

		lockedResp, err := r.respondents.LockRespondentForUpdate(c, responseID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("failed to find response by response ID: %v", err))
			}
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to lock respondent", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to lock respondent").Wrap(err)
		}
		if lockedResp.QuestionnaireID != lockedQ.ID {
			return echo.NewHTTPError(http.StatusInternalServerError, "respondent questionnaire mismatch")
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
				return echo.NewHTTPError(DecisionStatus(decision), "The questionnaire is not published.")
			}
			return echo.NewHTTPError(DecisionStatus(decision), "unable edit the expired response")
		}
		if req.Revision != nil && *req.Revision != lockedResp.Revision {
			return echo.NewHTTPError(http.StatusConflict, "response has been updated")
		}
		if decision := domain.AuthorizeResponseDraftTransition(lockedResp.SubmittedAt.Valid, req.IsDraft); decision != domain.DecisionAllowed {
			return echo.NewHTTPError(DecisionStatus(decision), "unable to update the response to draft")
		}

		responseMetas, err := r.questions.buildAnswers(c, lockedResp.QuestionnaireID, req.Body, req.IsDraft)
		if err != nil {
			ctx.Logger().InfoContext(ctx.Request().Context(), "invalid response", "error", err)
			return err
		}

		err = r.responses.DeleteResponse(c, responseID)
		if err != nil && !errors.Is(err, model.ErrNoRecordDeleted) {
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to delete response", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete response").Wrap(err)
		}
		if !lockedResp.SubmittedAt.Valid && !req.IsDraft {
			err = r.respondents.UpdateSubmittedAt(c, responseID)
			if err != nil {
				ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to update submitted at", "error", err)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to update submitted at").Wrap(err)
			}
		}
		err = r.respondents.UpdateModifiedAt(c, responseID)
		if err != nil {
			ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to update modified at", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to update modified at").Wrap(err)
		}

		if len(responseMetas) > 0 {
			err = r.responses.InsertResponses(c, responseID, responseMetas)
			if err != nil {
				ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to insert responses", "error", err)
				return echo.NewHTTPError(http.StatusInternalServerError, "failed to insert responses").Wrap(err)
			}
		}

		return nil
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to update response", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update response").Wrap(err)
	}

	return nil
}
