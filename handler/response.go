package handler

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/openapi"
)

// (GET /responses/myResponses)
func (h Handler) GetMyResponses(ctx *echo.Context, params openapi.GetMyResponsesParams) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	res, err := h.Response.GetMyResponses(ctx, params, userID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get my responses", "error", err)
		return err
	}
	return ctx.JSON(200, res)
}

// (DELETE /responses/{responseID})
func (h Handler) DeleteResponse(ctx *echo.Context, responseID openapi.ResponseIDInPath) error {
	err := h.Response.DeleteResponse(ctx, responseID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to delete response", "error", err)
		return err
	}

	return ctx.NoContent(200)
}

// (GET /responses/{responseID})
func (h Handler) GetResponse(ctx *echo.Context, responseID openapi.ResponseIDInPath) error {
	res, err := h.Response.GetResponse(ctx, responseID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get response", "error", err)
		return err
	}
	return ctx.JSON(200, res)
}

// (PATCH /responses/{responseID})
func (h Handler) EditResponse(ctx *echo.Context, responseID openapi.ResponseIDInPath) error {
	req := openapi.EditResponseJSONRequestBody{}
	if err := ctx.Bind(&req); err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to bind Responses", "error", err)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("failed to bind Responses: %v", err))
	}

	err := h.Response.EditResponse(ctx, responseID, req)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to edit response", "error", err)
		return err
	}

	return ctx.NoContent(200)
}
