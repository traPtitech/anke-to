//go:generate go tool mockgen -source=$GOFILE -destination=mock_$GOPACKAGE/mock_$GOFILE

package model

import (
	"context"
	"time"

	"github.com/guregu/null/v6"
	"github.com/traPtitech/anke-to/usecase"
)

type MyResponseQuestionnaireInfo struct {
	QuestionnaireID     int
	Title               string
	CreatedAt           time.Time
	ModifiedAt          time.Time
	ResponseDueDateTime null.Time
	IsAnonymous         bool
	IsTargetingMe       bool
}

type MyResponseGroup struct {
	QuestionnaireInfo MyResponseQuestionnaireInfo
	Responses         []RespondentDetail
}

// IRespondent RespondentのRepository
type IRespondent interface {
	InsertRespondent(ctx context.Context, userID string, questionnaireID int, submittedAt null.Time) (int, error)
	UpdateSubmittedAt(ctx context.Context, responseID int) error
	UpdateModifiedAt(ctx context.Context, responseID int) error
	DeleteRespondent(ctx context.Context, responseID int) error
	DeleteRespondentsByQuestionnaireID(ctx context.Context, questionnaireID int) ([]int, error)
	GetRespondent(ctx context.Context, responseID int) (*Respondents, error)
	LockRespondentForUpdate(ctx context.Context, responseID int) (*Respondents, error)
	GetRespondentInfos(ctx context.Context, userID string, questionnaireIDs ...int) ([]RespondentInfo, error)
	GetRespondentDetail(ctx context.Context, responseID int) (RespondentDetail, error)
	GetRespondentDetails(ctx context.Context, questionnaireID int, userID string, filter usecase.ResponseFilter) ([]RespondentDetail, error)
	StreamRespondentDetails(ctx context.Context, questionnaireID int, userID string, filter usecase.ResponseFilter, yield func(RespondentDetail, bool) error) error
	GetMyResponseGroups(ctx context.Context, userID string, questionnaireIDs []int, isDraft *bool, pageNum int) ([]MyResponseGroup, int, error)
	GetRespondentsUserIDs(ctx context.Context, questionnaireIDs []int) ([]Respondents, error)
	GetNotAllRespondedQuestionnaireIDs(ctx context.Context, questionnaireIDs []int) (map[int]bool, error)
	GetMyResponseIDs(ctx context.Context, order usecase.ResponseSort, userID string, questionnaireIDs []int, isDraft *bool) ([]int, error)
	CheckRespondent(ctx context.Context, userID string, questionnaireID int) (bool, error)
}
