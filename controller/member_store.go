package controller

import (
	"context"
	"fmt"

	"github.com/traPtitech/anke-to/model"
)

// ReminderTargetRepository is the subset of model.ReminderTarget the controller
// uses; it is injected so that failure paths can be tested.
type ReminderTargetRepository interface {
	GetReminderTarget(ctx context.Context, questionnaireID int, userID string) (*model.ReminderTargets, error)
	UpsertReminderTarget(ctx context.Context, questionnaireID int, userID string, isCanceled bool) error
	DeleteReminderTargets(ctx context.Context, questionnaireID int) error
}

// MemberStore アンケートの対象者と管理者、対象者ごとのリマインダー設定を読み書きする
type MemberStore struct {
	targets      model.ITarget
	targetUsers  model.ITargetUser
	targetGroups model.ITargetGroup
	admins       model.IAdministrator
	adminUsers   model.IAdministratorUser
	adminGroups  model.IAdministratorGroup
	reminders    ReminderTargetRepository
}

func NewMemberStore(
	target model.ITarget,
	targetUser model.ITargetUser,
	targetGroup model.ITargetGroup,
	administrator model.IAdministrator,
	administratorUser model.IAdministratorUser,
	administratorGroup model.IAdministratorGroup,
	reminderTarget ReminderTargetRepository,
) *MemberStore {
	return &MemberStore{
		targets:      target,
		targetUsers:  targetUser,
		targetGroups: targetGroup,
		admins:       administrator,
		adminUsers:   administratorUser,
		adminGroups:  administratorGroup,
		reminders:    reminderTarget,
	}
}

func (s *MemberStore) insertTargets(ctx context.Context, questionnaireID int, m model.QuestionnaireMembers) error {
	if err := s.targets.InsertTargets(ctx, questionnaireID, m.All); err != nil {
		return fmt.Errorf("failed to insert targets: %w", err)
	}
	if err := s.targetUsers.InsertTargetUsers(ctx, questionnaireID, m.Users); err != nil {
		return fmt.Errorf("failed to insert target users: %w", err)
	}
	if err := s.targetGroups.InsertTargetGroups(ctx, questionnaireID, m.Groups); err != nil {
		return fmt.Errorf("failed to insert target groups: %w", err)
	}
	return nil
}

func (s *MemberStore) deleteTargets(ctx context.Context, questionnaireID int) error {
	if err := s.targets.DeleteTargets(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete targets: %w", err)
	}
	if err := s.targetUsers.DeleteTargetUsers(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete target users: %w", err)
	}
	if err := s.targetGroups.DeleteTargetGroups(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete target groups: %w", err)
	}
	return nil
}

func (s *MemberStore) insertAdministrators(ctx context.Context, questionnaireID int, m model.QuestionnaireMembers) error {
	if err := s.admins.InsertAdministrators(ctx, questionnaireID, m.All); err != nil {
		return fmt.Errorf("failed to insert administrators: %w", err)
	}
	if err := s.adminUsers.InsertAdministratorUsers(ctx, questionnaireID, m.Users); err != nil {
		return fmt.Errorf("failed to insert administrator users: %w", err)
	}
	if err := s.adminGroups.InsertAdministratorGroups(ctx, questionnaireID, m.Groups); err != nil {
		return fmt.Errorf("failed to insert administrator groups: %w", err)
	}
	return nil
}

func (s *MemberStore) deleteAdministrators(ctx context.Context, questionnaireID int) error {
	if err := s.admins.DeleteAdministrators(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete administrators: %w", err)
	}
	if err := s.adminUsers.DeleteAdministratorUsers(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete administrator users: %w", err)
	}
	if err := s.adminGroups.DeleteAdministratorGroups(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete administrator groups: %w", err)
	}
	return nil
}

// deleteAll アンケートの対象者・管理者・リマインダー設定をすべて消す
func (s *MemberStore) deleteAll(ctx context.Context, questionnaireID int) error {
	if err := s.deleteTargets(ctx, questionnaireID); err != nil {
		return err
	}
	if err := s.deleteAdministrators(ctx, questionnaireID); err != nil {
		return err
	}
	if err := s.reminders.DeleteReminderTargets(ctx, questionnaireID); err != nil {
		return fmt.Errorf("failed to delete reminder targets: %w", err)
	}
	return nil
}
