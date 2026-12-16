package controller

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/usecase"
)

// DecisionStatus 認可の判断を HTTP のステータスコードにする
func DecisionStatus(d domain.Decision) int {
	switch d {
	case domain.DecisionAllowed:
		return http.StatusOK
	case domain.DecisionCreated:
		return http.StatusCreated
	case domain.DecisionNotFound:
		return http.StatusNotFound
	case domain.DecisionForbidden:
		return http.StatusForbidden
	case domain.DecisionRejectUnpublishedOrOverdue:
		return http.StatusUnprocessableEntity
	case domain.DecisionDisallowMutation:
		return http.StatusMethodNotAllowed
	case domain.DecisionDuplicateResponse:
		return http.StatusConflict
	case domain.DecisionCannotRevertSubmittedToDraft, domain.DecisionInvalidAdministrator:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

var badRequestErrors = []error{
	usecase.ErrInvalidTitle,
	usecase.ErrDueDateInPast,
	usecase.ErrNoAdministrators,
	usecase.ErrInvalidAdministrator,
	usecase.ErrInvalidQuestionType,
	usecase.ErrInvalidMaxLength,
	usecase.ErrInvalidNumberRange,
	usecase.ErrInvalidScale,
	usecase.ErrInvalidAnswer,
	usecase.ErrRequiredUnanswered,
}

// usecaseHTTPError usecase の判断による拒否を HTTP のエラーにする。それ以外の失敗は 500 にする
func usecaseHTTPError(err error) *echo.HTTPError {
	if errors.Is(err, usecase.ErrAnonymityRevert) {
		return echo.NewHTTPError(DecisionStatus(domain.DecisionDisallowMutation), err.Error())
	}
	for _, target := range badRequestErrors {
		if errors.Is(err, target) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
	}
	return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
}
