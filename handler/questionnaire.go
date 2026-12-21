package handler

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

func unwrapHTTPError(ctx *echo.Context, msg string, err error) error {
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return httpErr
	}
	ctx.Logger().ErrorContext(ctx.Request().Context(), msg, "error", err)
	return echo.NewHTTPError(http.StatusInternalServerError, msg).Wrap(err)
}

// idempotencyKey 省略された Idempotency-Key ヘッダーを空文字列 (冪等化しない) として扱う
func idempotencyKey(header *openapi.IdempotencyKeyInHeader) string {
	if header == nil {
		return ""
	}
	return *header
}

// (GET /questionnaires)
func (h Handler) GetQuestionnaires(ctx *echo.Context, params openapi.GetQuestionnairesParams) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	res, err := h.QuestionnaireQuery.GetQuestionnaires(ctx, userID, params)
	if err != nil {
		if errors.Is(err, model.ErrInvalidRegex) || errors.Is(err, model.ErrTooLargePageNum) || errors.Is(err, model.ErrInvalidSortParam) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		if errors.Is(err, model.ErrDeadlineExceeded) {
			return echo.NewHTTPError(http.StatusServiceUnavailable, err.Error())
		}
		return unwrapHTTPError(ctx, "failed to get questionnaires", err)
	}

	return ctx.JSON(200, res)
}

// (POST /questionnaires)
func (h Handler) PostQuestionnaire(ctx *echo.Context, params openapi.PostQuestionnaireParams) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	body := openapi.PostQuestionnaireJSONRequestBody{}
	if err := ctx.Bind(&body); err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to bind request body", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("failed to bind request body: %v", err))
	}

	res, err := h.QuestionnaireCommand.PostQuestionnaireWithIdempotencyKey(ctx, body, userID, idempotencyKey(params.IdempotencyKey))
	if err != nil {
		return unwrapHTTPError(ctx, "failed to post questionnaire", err)
	}

	return ctx.JSON(201, res)
}

// (GET /questionnaires/{questionnaireID})
func (h Handler) GetQuestionnaire(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath) error {
	res, err := h.QuestionnaireQuery.GetQuestionnaire(ctx, questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("questionnaire not found: %v", err))
		}
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get questionnaire", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire").Wrap(err)
	}
	return ctx.JSON(200, res)
}

// (PATCH /questionnaires/{questionnaireID})
func (h Handler) EditQuestionnaire(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath) error {
	params := openapi.EditQuestionnaireJSONRequestBody{}
	if err := ctx.Bind(&params); err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to bind request body", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("failed to bind request body: %v", err))
	}

	err := h.QuestionnaireCommand.EditQuestionnaire(ctx, questionnaireID, params)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to edit questionnaire", "error", err)
		return err
	}

	return ctx.NoContent(200)
}

// (POST /questionnaires/{questionnaireID}/close)
func (h Handler) CloseQuestionnaire(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath) error {
	err := h.QuestionnaireCommand.CloseQuestionnaire(ctx, questionnaireID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to close questionnaire", "error", err)
		return err
	}
	return ctx.NoContent(200)
}

// (DELETE /questionnaires/{questionnaireID})
func (h Handler) DeleteQuestionnaire(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath) error {
	err := h.QuestionnaireCommand.DeleteQuestionnaire(ctx, questionnaireID)
	if err != nil {
		return unwrapHTTPError(ctx, "failed to delete questionnaire", err)
	}

	return ctx.NoContent(200)
}

// (GET /questionnaires/{questionnaireID}/myRemindStatus)
func (h Handler) GetQuestionnaireMyRemindStatus(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	res := openapi.QuestionnaireIsRemindEnabled{}
	status, err := h.RemindStatus.GetQuestionnaireMyRemindStatus(ctx, questionnaireID, userID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get questionnaire my remind status", "error", err)
		return err
	}
	res.IsRemindEnabled = status

	return ctx.JSON(200, res)
}

// (PATCH /questionnaires/{questionnaireID}/myRemindStatus)
func (h Handler) EditQuestionnaireMyRemindStatus(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	params := openapi.EditQuestionnaireMyRemindStatusJSONRequestBody{}
	if err := ctx.Bind(&params); err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to bind request body", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("failed to bind request body: %v", err))
	}

	err = h.RemindStatus.EditQuestionnaireMyRemindStatus(ctx, questionnaireID, userID, params.IsRemindEnabled)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to edit questionnaire my remind status", "error", err)
		return err
	}
	return ctx.NoContent(200)
}

// (GET /questionnaires/{questionnaireID}/responses)
func (h Handler) GetQuestionnaireResponses(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath, params openapi.GetQuestionnaireResponsesParams) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	w := ctx.Response()
	bw := bufio.NewWriterSize(w, 32*1024)
	started := false

	err = h.Response.StreamQuestionnaireResponses(ctx, questionnaireID, params, userID, func(r openapi.Response) error {
		encoded, marshalErr := json.Marshal(r)
		if marshalErr != nil {
			return marshalErr
		}
		// bufio.Writer の書き込みエラーは以降の Write/Flush にも残るため、区切り文字の失敗は直後の Write で拾える
		if !started {
			started = true
			w.Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			w.WriteHeader(http.StatusOK)
			_, _ = bw.WriteString("[")
		} else {
			_, _ = bw.WriteString(",")
		}
		_, writeErr := bw.Write(encoded)
		return writeErr
	})
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get questionnaire responses", "error", err)
		if !started {
			return err
		}
		// 200 ヘッダ送信済みのため、壊れた JSON を完了扱いにせず接続を中断する
		panic(http.ErrAbortHandler)
	}

	if !started {
		return ctx.JSON(http.StatusOK, []any{})
	}
	_, _ = bw.WriteString("]")
	if err := bw.Flush(); err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to flush streaming questionnaire responses", "error", err)
		panic(http.ErrAbortHandler)
	}
	return nil
}

// (POST /questionnaires/{questionnaireID}/responses)
func (h Handler) PostQuestionnaireResponse(ctx *echo.Context, questionnaireID openapi.QuestionnaireIDInPath, params openapi.PostQuestionnaireResponseParams) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	body := openapi.PostQuestionnaireResponseJSONRequestBody{}
	if err := ctx.Bind(&body); err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to bind request body", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("failed to bind request body: %v", err))
	}

	res, err := h.Response.PostQuestionnaireResponseWithIdempotencyKey(ctx, questionnaireID, body, userID, idempotencyKey(params.IdempotencyKey))
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to post questionnaire response", "error", err)
		return err
	}

	return ctx.JSON(201, res)
}
