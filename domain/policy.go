package domain

import (
	"errors"
	"net/http"
	"slices"
	"sort"
)

const AllMentionUser = "traP"

type ResponseViewableBy string

const (
	ViewableByAdmins      ResponseViewableBy = "admins"
	ViewableByRespondents ResponseViewableBy = "respondents"
	ViewableByAnyone      ResponseViewableBy = "anyone"
)

var ErrInvalidResponseViewableBy = errors.New("invalid response viewable scope")

type Decision int

const (
	DecisionAllowed Decision = iota
	DecisionCreated
	DecisionNotFound
	DecisionForbidden
	DecisionRejectUnpublishedOrOverdue
	DecisionDisallowMutation
	DecisionDuplicateResponse
	DecisionCannotRevertSubmittedToDraft
	DecisionInvalidAdministrator
)

func (d Decision) HTTPStatus() int {
	switch d {
	case DecisionAllowed:
		return http.StatusOK
	case DecisionCreated:
		return http.StatusCreated
	case DecisionNotFound:
		return http.StatusNotFound
	case DecisionForbidden:
		return http.StatusForbidden
	case DecisionRejectUnpublishedOrOverdue:
		return http.StatusUnprocessableEntity
	case DecisionDisallowMutation:
		return http.StatusMethodNotAllowed
	case DecisionDuplicateResponse:
		return http.StatusConflict
	case DecisionCannotRevertSubmittedToDraft, DecisionInvalidAdministrator:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

type QuestionnaireAccess struct {
	IsDeleted                bool
	IsPublished              bool
	IsDueOver                bool
	IsDuplicateAnswerAllowed bool
	ResponseViewableBy       ResponseViewableBy
}

type ResponseAccess struct {
	IsDeleted   bool
	IsSubmitted bool
	IsOwner     bool
}

type ActorRole struct {
	UserID               string
	IsAdmin              bool
	HasSubmittedResponse bool
	HasActiveResponse    bool
}

type ReminderInput struct {
	QuestionnaireDeleted bool
	IsPublished          bool
	HasDueDate           bool
	IsDueOver            bool
	Targets              []string
	AllMembers           []string
	RemindEnabledUsers   []string
	RemindDisabledUsers  []string
	SubmittedUsers       []string
}

// DB の res_shared_to 列には "administrators" / "respondents" / "public" が格納されるため、
// ドメイン語彙の ResponseViewableBy へ境界で変換する。
func ParseDBResSharedTo(raw string) (ResponseViewableBy, error) {
	switch raw {
	case "administrators":
		return ViewableByAdmins, nil
	case "respondents":
		return ViewableByRespondents, nil
	case "public":
		return ViewableByAnyone, nil
	default:
		return "", ErrInvalidResponseViewableBy
	}
}

// "traP" は対象者専用の全員メンション識別子であり管理者権限の付与対象ではないため拒否する。
func ValidateAdministrators(admins []string) Decision {
	if len(admins) == 0 || slices.Contains(admins, AllMentionUser) {
		return DecisionInvalidAdministrator
	}
	return DecisionAllowed
}

func IsTarget(targets []string, user string) bool {
	return slices.Contains(targets, user) || slices.Contains(targets, AllMentionUser)
}

func IsRemindEnabledForUser(user string, targets, remindEnabledUsers, remindDisabledUsers []string) bool {
	if slices.Contains(remindDisabledUsers, user) {
		return false
	}
	if slices.Contains(remindEnabledUsers, user) {
		return true
	}
	return IsTarget(targets, user)
}

func AuthorizeQuestionnaireRead(q QuestionnaireAccess, actor ActorRole) Decision {
	if q.IsDeleted {
		return DecisionNotFound
	}
	if !q.IsPublished && !actor.IsAdmin {
		return DecisionForbidden
	}
	return DecisionAllowed
}

func AuthorizeResultRead(q QuestionnaireAccess, actor ActorRole) (Decision, error) {
	if q.IsDeleted {
		return DecisionNotFound, nil
	}
	if !q.IsPublished && !actor.IsAdmin {
		switch q.ResponseViewableBy {
		case ViewableByAdmins, ViewableByRespondents, ViewableByAnyone:
			return DecisionForbidden, nil
		default:
			return 0, ErrInvalidResponseViewableBy
		}
	}

	switch q.ResponseViewableBy {
	case ViewableByAdmins:
		if actor.IsAdmin {
			return DecisionAllowed, nil
		}
		return DecisionForbidden, nil
	case ViewableByRespondents:
		if actor.IsAdmin || actor.HasSubmittedResponse {
			return DecisionAllowed, nil
		}
		return DecisionForbidden, nil
	case ViewableByAnyone:
		return DecisionAllowed, nil
	default:
		return 0, ErrInvalidResponseViewableBy
	}
}

func AuthorizeResponseRead(q QuestionnaireAccess, r ResponseAccess, actor ActorRole) (Decision, error) {
	if r.IsDeleted || q.IsDeleted {
		return DecisionNotFound, nil
	}
	if r.IsOwner {
		if !q.IsPublished && !actor.IsAdmin {
			return DecisionForbidden, nil
		}
		return DecisionAllowed, nil
	}
	// 他者の下書きは存在自体を秘匿するため 403 ではなく 404 を返す
	if !r.IsSubmitted {
		return DecisionNotFound, nil
	}
	return AuthorizeResultRead(q, actor)
}

func AuthorizeResponseCreate(q QuestionnaireAccess, actor ActorRole) Decision {
	if q.IsDeleted {
		return DecisionNotFound
	}
	if !q.IsPublished && !actor.IsAdmin {
		return DecisionForbidden
	}
	if !q.IsPublished || q.IsDueOver {
		return DecisionRejectUnpublishedOrOverdue
	}
	if !q.IsDuplicateAnswerAllowed && actor.HasActiveResponse {
		return DecisionDuplicateResponse
	}
	return DecisionCreated
}

func AuthorizeResponseMutation(q QuestionnaireAccess, r ResponseAccess, actor ActorRole) Decision {
	if r.IsDeleted || q.IsDeleted {
		return DecisionNotFound
	}
	if !q.IsPublished && !actor.IsAdmin {
		return DecisionForbidden
	}
	if !r.IsOwner {
		return DecisionForbidden
	}
	if !q.IsPublished || q.IsDueOver {
		return DecisionDisallowMutation
	}
	return DecisionAllowed
}

func AuthorizeResponseDraftTransition(currentlySubmitted, nextIsDraft bool) Decision {
	if currentlySubmitted && nextIsDraft {
		return DecisionCannotRevertSubmittedToDraft
	}
	return DecisionAllowed
}

func AuthorizeAnonymityChange(currentlyAnonymous, nextIsAnonymous bool) Decision {
	if currentlyAnonymous && !nextIsAnonymous {
		return DecisionDisallowMutation
	}
	return DecisionAllowed
}

func ShouldNotifyPublished(wasPublished, isPublished bool) bool {
	return !wasPublished && isPublished
}

func IsVisibleInMyResponses(q QuestionnaireAccess, r ResponseAccess, actor ActorRole) bool {
	return !q.IsDeleted && !r.IsDeleted && r.IsOwner && (q.IsPublished || actor.IsAdmin)
}

func ReminderRecipients(in ReminderInput) []string {
	if in.QuestionnaireDeleted || !in.IsPublished || !in.HasDueDate || in.IsDueOver {
		return nil
	}

	disabled := make(map[string]struct{}, len(in.RemindDisabledUsers))
	for _, u := range in.RemindDisabledUsers {
		disabled[u] = struct{}{}
	}
	submitted := make(map[string]struct{}, len(in.SubmittedUsers))
	for _, u := range in.SubmittedUsers {
		submitted[u] = struct{}{}
	}

	selected := make(map[string]struct{}, len(in.Targets)+len(in.RemindEnabledUsers)+len(in.AllMembers))
	hasAllMention := false
	for _, u := range in.Targets {
		if u == AllMentionUser {
			hasAllMention = true
			continue
		}
		selected[u] = struct{}{}
	}
	if hasAllMention {
		for _, u := range in.AllMembers {
			if u != "" && u != AllMentionUser {
				selected[u] = struct{}{}
			}
		}
	}
	for _, u := range in.RemindEnabledUsers {
		if u != "" && u != AllMentionUser {
			selected[u] = struct{}{}
		}
	}

	var recipients []string
	for u := range selected {
		if _, isDisabled := disabled[u]; isDisabled {
			continue
		}
		if _, hasSubmitted := submitted[u]; hasSubmitted {
			continue
		}
		recipients = append(recipients, u)
	}
	sort.Strings(recipients)
	return recipients
}

func ShouldNotifyReminder(recipients []string) bool {
	return len(recipients) > 0
}
