package controller

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
)

// RemindStatus 自分宛てのリマインダーを受け取るかどうかの設定
type RemindStatus struct {
	questionnaires  model.IQuestionnaire
	targets         model.ITarget
	reminderTargets ReminderTargetRepository
}

func NewRemindStatus(questionnaire model.IQuestionnaire, target model.ITarget, reminderTarget ReminderTargetRepository) *RemindStatus {
	return &RemindStatus{questionnaires: questionnaire, targets: target, reminderTargets: reminderTarget}
}

func (s *RemindStatus) GetQuestionnaireMyRemindStatus(c *echo.Context, questionnaireID int, userID string) (bool, error) {
	ctx := c.Request().Context()
	// 存在確認と対象者だけ分かればよいので、回答者一覧まで取る GetQuestionnaireInfo は使わない
	if _, err := s.questionnaires.GetQuestionnaireIsPublished(ctx, questionnaireID); err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return false, echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to get questionnaire info", "error", err)
		return false, echo.NewHTTPError(http.StatusInternalServerError, "failed to check remind status")
	}

	targets, err := s.targets.GetTargets(ctx, []int{questionnaireID})
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to get targets", "error", err)
		return false, echo.NewHTTPError(http.StatusInternalServerError, "failed to check remind status")
	}

	var overrides []model.ReminderTargets
	reminderTarget, err := s.reminderTargets.GetReminderTarget(ctx, questionnaireID, userID)
	if err == nil {
		overrides = []model.ReminderTargets{*reminderTarget}
	} else if !errors.Is(err, model.ErrRecordNotFound) {
		c.Logger().ErrorContext(c.Request().Context(), "failed to get reminder target status", "error", err)
		return false, echo.NewHTTPError(http.StatusInternalServerError, "failed to check remind status")
	}

	targetUsers, enabledUsers, disabledUsers := classifyReminderOverrides(targets, overrides)
	return domain.IsRemindEnabledForUser(userID, targetUsers, enabledUsers, disabledUsers), nil
}

func (s *RemindStatus) EditQuestionnaireMyRemindStatus(c *echo.Context, questionnaireID int, userID string, isRemindEnabled bool) error {
	ctx := c.Request().Context()
	// 存在確認だけできればよい
	if _, err := s.questionnaires.GetQuestionnaireIsPublished(ctx, questionnaireID); err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to get questionnaire info", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update remind status")
	}

	if err := s.reminderTargets.UpsertReminderTarget(ctx, questionnaireID, userID, !isRemindEnabled); err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to update remind status", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update remind status")
	}
	return nil
}
