package controller

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/usecase"
)

func responseFilterFromAPI(params openapi.GetQuestionnaireResponsesParams) usecase.ResponseFilter {
	f := usecase.ResponseFilter{IsDraft: params.IsDraft}
	if params.Sort != nil {
		f.Sort = string(*params.Sort)
	}
	if params.OnlyMyResponse != nil {
		f.OnlyMyResponse = *params.OnlyMyResponse
	}
	return usecase.NormalizeResponseFilter(f)
}

func (r *Response) StreamQuestionnaireResponses(c echo.Context, questionnaireID int, params openapi.GetQuestionnaireResponsesParams, userID string, yield func(openapi.Response) error) error {
	filter := responseFilterFromAPI(params)

	var streamYieldErr error
	err := r.respondents.StreamRespondentDetails(
		c.Request().Context(),
		questionnaireID,
		filter.Sort,
		filter.OnlyMyResponse,
		userID,
		filter.IsDraft,
		func(detail model.RespondentDetail, isAnonymous bool) error {
			traqID := detail.TraqID
			response, err := respondentDetailToAPI(detail, &traqID, isAnonymous)
			if err != nil {
				c.Logger().Errorf("failed to convert respondent detail to response: %+v", err)
				streamYieldErr = echo.NewHTTPError(http.StatusInternalServerError, "failed to convert respondent detail to response")
				return streamYieldErr
			}
			if err := yield(response); err != nil {
				streamYieldErr = err
				return err
			}
			return nil
		},
	)
	if streamYieldErr != nil {
		return streamYieldErr
	}
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "respondent not found")
		}
		c.Logger().Errorf("failed to get respondent details: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get respondent details")
	}
	return nil
}

func (r *Response) GetQuestionnaireResponses(c echo.Context, questionnaireID int, params openapi.GetQuestionnaireResponsesParams, userID string) (openapi.Responses, error) {
	res := []openapi.Response{}
	err := r.StreamQuestionnaireResponses(c, questionnaireID, params, userID, func(response openapi.Response) error {
		res = append(res, response)
		return nil
	})
	if err != nil {
		return []openapi.Response{}, err
	}
	return res, nil
}

// PostQuestionnaireResponse Idempotency-Key なしで回答を作成する
func (r *Response) PostQuestionnaireResponse(c echo.Context, questionnaireID int, params openapi.PostQuestionnaireResponseJSONRequestBody, userID string) (openapi.Response, error) {
	return r.PostQuestionnaireResponseWithIdempotencyKey(c, questionnaireID, params, userID, "")
}

// PostQuestionnaireResponseWithIdempotencyKey 回答を作成する。idempotencyKey が空でなければ、
// userID が同じキーで同じアンケートに同じ内容をすでに送っていた場合は作成せずにその回答を返す。
// 作成のコミット後に読み出しが失敗しても、同じキーで再送すれば重複せずに取得できる。
func (r *Response) PostQuestionnaireResponseWithIdempotencyKey(c echo.Context, questionnaireID int, params openapi.PostQuestionnaireResponseJSONRequestBody, userID string, idempotencyKey string) (openapi.Response, error) {
	request := struct {
		QuestionnaireID int                                              `json:"questionnaire_id"`
		Body            openapi.PostQuestionnaireResponseJSONRequestBody `json:"body"`
	}{questionnaireID, params}
	idem, err := newIdempotentCreation(r.idempotencyKeys, userID, idempotencyScopePostQuestionnaireResponse, idempotencyKey, request)
	if err != nil {
		return openapi.Response{}, err
	}
	responseID, err := idem.run(c.Request().Context(), func() (int, error) {
		return r.createQuestionnaireResponse(c, questionnaireID, params, userID, idem)
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return openapi.Response{}, httpErr
		}
		c.Logger().Errorf("failed to insert response: %+v", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to insert response: %w", err))
	}

	// GetResponse は見つからなければ 404 (同じキーでの再送時に回答が削除済み) 、その他は 500 の HTTPError を返す
	return r.GetResponse(c, responseID)
}

// authorizeResponseCreate 回答者は誰でも回答でき、未公開か期限切れなら拒否する
func authorizeResponseCreate(isPublished bool, limit null.Time, now time.Time) error {
	decision := domain.AuthorizeResponseCreate(
		domain.QuestionnaireAccess{IsPublished: isPublished, IsDueOver: limit.Valid && limit.Time.Before(now)},
		domain.ActorRole{IsAdmin: true},
	)
	if decision == domain.DecisionCreated {
		return nil
	}
	if !isPublished {
		return echo.NewHTTPError(DecisionStatus(decision), errors.New("unpublished questionnaire"))
	}
	return echo.NewHTTPError(DecisionStatus(decision), errors.New("expired questionnaire"))
}

// createQuestionnaireResponse 回答を作成してコミットし、作成した回答IDを返す
func (r *Response) createQuestionnaireResponse(c echo.Context, questionnaireID int, params openapi.PostQuestionnaireResponseJSONRequestBody, userID string, idem *idempotentCreation) (int, error) {
	reqCtx := c.Request().Context()
	privInfo, err := r.questionnaires.GetResponseReadPrivilegeInfoByQuestionnaireID(reqCtx, userID, questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().Info("questionnaire not found")
			return 0, echo.NewHTTPError(http.StatusNotFound, err)
		}
		c.Logger().Errorf("failed to get questionnaire info: %+v", err)
		return 0, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	if !privInfo.IsPublished {
		return 0, authorizeResponseCreate(false, null.Time{}, time.Now())
	}

	limit, err := r.questionnaires.GetQuestionnaireLimit(reqCtx, questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().Info("questionnaire not found")
			return 0, echo.NewHTTPError(http.StatusNotFound, err)
		}
		c.Logger().Errorf("failed to get questionnaire limit: %+v", err)
		return 0, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	if err := authorizeResponseCreate(true, limit, time.Now()); err != nil {
		c.Logger().Info("expired questionnaire")
		return 0, err
	}

	submittedAt := null.Time{}
	if !params.IsDraft {
		submittedAt = null.TimeFrom(time.Now())
	}

	var responseID int
	// 同じアンケートへの回答は親行のロックで直列化する。別のアンケートへの
	// INSERT 同士が重複確認時のギャップロックで競合しないようにする。
	err = r.transaction.Do(reqCtx, &sql.TxOptions{Isolation: sql.LevelReadCommitted}, func(ctx context.Context) error {
		if err := idem.reserve(ctx); err != nil {
			return err
		}
		locked, err := r.questionnaires.LockQuestionnaireForUpdate(ctx, questionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, err)
			}
			c.Logger().Errorf("failed to lock questionnaire: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err)
		}
		if err := authorizeResponseCreate(locked.IsPublished, locked.ResTimeLimit, time.Now()); err != nil {
			return err
		}

		// 親ロック取得後に設問と制約を読み直し、同時編集による旧条件での検証通過を防ぐ
		responseMetas, err := r.questions.buildAnswers(ctx, questionnaireID, params.Body, params.IsDraft)
		if err != nil {
			c.Logger().Infof("invalid response: %+v", err)
			return err
		}

		responseID, err = r.respondents.InsertRespondent(ctx, userID, questionnaireID, submittedAt)
		if err != nil {
			if errors.Is(err, model.ErrDuplicatedAnswered) {
				c.Logger().Infof("duplicated response rejected: %+v", err)
				return echo.NewHTTPError(http.StatusConflict, "duplicated answer is not allowed")
			}
			c.Logger().Errorf("failed to insert respondant: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err)
		}
		if err := idem.complete(ctx, responseID); err != nil {
			c.Logger().Errorf("failed to record idempotency key: %+v", err)
			return err
		}

		if len(responseMetas) > 0 {
			if err := r.responses.InsertResponses(ctx, responseID, responseMetas); err != nil {
				c.Logger().Errorf("failed to insert responses: %+v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, err)
			}
		}
		return nil
	})
	if err != nil {
		// 一意制約違反 (ErrDuplicatedIdempotencyKey) は呼び出し元で作成済みの回答に読み替えるため、そのまま返す
		return 0, err
	}
	return responseID, nil
}
