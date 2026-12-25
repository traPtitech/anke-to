//go:generate go tool mockgen -source=$GOFILE -destination=mock_$GOPACKAGE/mock_$GOFILE

package model

import (
	"context"

	"github.com/guregu/null/v6"
	"github.com/traPtitech/anke-to/usecase"
)

// IQuestionnaire QuestionnaireのRepository
type IQuestionnaire interface {
	InsertQuestionnaire(ctx context.Context, title string, description string, resTimeLimit null.Time, resSharedTo string, isPublished bool, isAnonymous bool, isDuplicateAnswerAllowed bool) (int, error)
	UpdateQuestionnaire(ctx context.Context, title string, description string, resTimeLimit null.Time, resSharedTo string, questionnaireID int, isPublished bool, isAnonymous bool, isDuplicateAnswerAllowed bool) error
	LockQuestionnaireForUpdate(ctx context.Context, questionnaireID int) (*Questionnaires, error)
	DeleteQuestionnaire(ctx context.Context, questionnaireID int) error
	GetQuestionnaires(ctx context.Context, cond usecase.QuestionnaireSearch) (QuestionnairePage, error)
	GetAdminQuestionnaires(ctx context.Context, userID string) ([]Questionnaires, error)
	GetQuestionnaireInfo(ctx context.Context, questionnaireID int) (*QuestionnaireDetail, error)
	GetTargettedQuestionnaires(ctx context.Context, userID string, answered string, order usecase.QuestionnaireSort) ([]TargettedQuestionnaire, error)
	GetQuestionnaireLimit(ctx context.Context, questionnaireID int) (null.Time, error)
	GetQuestionnaireLimitByResponseID(ctx context.Context, responseID int) (null.Time, error)
	GetResponseReadPrivilegeInfoByResponseID(ctx context.Context, userID string, responseID int) (*ResponseReadPrivilegeInfo, error)
	GetResponseReadPrivilegeInfoByQuestionnaireID(ctx context.Context, userID string, questionnaireID int) (*ResponseReadPrivilegeInfo, error)
	GetResponseIsAnonymousByQuestionnaireID(ctx context.Context, questionnaireID int) (bool, error)
	GetQuestionnaireIsPublished(ctx context.Context, questionnaireID int) (bool, error)
	GetQuestionnairesInfoForReminder(ctx context.Context) ([]Questionnaires, error)
	UpdateQuestionnaireLimit(ctx context.Context, questionnaireID int, resTimeLimit null.Time) error
}
