package domain

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthorizeQuestionnaireAndResults(t *testing.T) {
	t.Parallel()

	assert.Equal(t, DecisionNotFound, AuthorizeQuestionnaireRead(QuestionnaireAccess{IsDeleted: true, IsPublished: true}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionForbidden, AuthorizeQuestionnaireRead(QuestionnaireAccess{IsPublished: false}, ActorRole{IsAdmin: false}))
	assert.Equal(t, DecisionAllowed, AuthorizeQuestionnaireRead(QuestionnaireAccess{IsPublished: false}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionAllowed, AuthorizeQuestionnaireRead(QuestionnaireAccess{IsPublished: true}, ActorRole{IsAdmin: false}))

	decision, err := AuthorizeResultRead(QuestionnaireAccess{IsPublished: false, ResponseViewableBy: ViewableByAnyone}, ActorRole{HasSubmittedResponse: true})
	require.NoError(t, err)
	assert.Equal(t, DecisionForbidden, decision)

	decision, err = AuthorizeResultRead(QuestionnaireAccess{IsPublished: false, ResponseViewableBy: ViewableByAdmins}, ActorRole{IsAdmin: true})
	require.NoError(t, err)
	assert.Equal(t, DecisionAllowed, decision)

	decision, err = AuthorizeResultRead(QuestionnaireAccess{IsPublished: true, ResponseViewableBy: ViewableByRespondents}, ActorRole{HasSubmittedResponse: true})
	require.NoError(t, err)
	assert.Equal(t, DecisionAllowed, decision)

	viewable, err := ParseDBResSharedTo("public")
	require.NoError(t, err)
	assert.Equal(t, ViewableByAnyone, viewable)

	_, err = ParseDBResSharedTo("unknown")
	require.ErrorIs(t, err, ErrInvalidResponseViewableBy)

	decision, err = AuthorizeResponseRead(
		QuestionnaireAccess{IsPublished: false, ResponseViewableBy: ViewableByAnyone},
		ResponseAccess{IsSubmitted: true, IsOwner: true},
		ActorRole{IsAdmin: false, HasSubmittedResponse: true},
	)
	require.NoError(t, err)
	assert.Equal(t, DecisionForbidden, decision)

	decision, err = AuthorizeResponseRead(
		QuestionnaireAccess{IsPublished: true, ResponseViewableBy: ViewableByAnyone},
		ResponseAccess{IsSubmitted: false, IsOwner: false},
		ActorRole{IsAdmin: true},
	)
	require.NoError(t, err)
	assert.Equal(t, DecisionNotFound, decision)
}

func TestAuthorizeResponseWriteAndLifecycle(t *testing.T) {
	t.Parallel()

	assert.Equal(t, DecisionNotFound, AuthorizeResponseMutation(QuestionnaireAccess{IsDeleted: true, IsPublished: true}, ResponseAccess{IsOwner: true}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionForbidden, AuthorizeResponseMutation(QuestionnaireAccess{IsPublished: false}, ResponseAccess{IsOwner: true}, ActorRole{IsAdmin: false}))
	assert.Equal(t, DecisionDisallowMutation, AuthorizeResponseMutation(QuestionnaireAccess{IsPublished: false}, ResponseAccess{IsOwner: true}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionDisallowMutation, AuthorizeResponseMutation(QuestionnaireAccess{IsPublished: true, IsDueOver: true}, ResponseAccess{IsOwner: true}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionForbidden, AuthorizeResponseMutation(QuestionnaireAccess{IsPublished: true}, ResponseAccess{IsOwner: false}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionAllowed, AuthorizeResponseMutation(QuestionnaireAccess{IsPublished: true}, ResponseAccess{IsOwner: true}, ActorRole{}))

	assert.Equal(t, DecisionForbidden, AuthorizeResponseCreate(QuestionnaireAccess{IsPublished: false}, ActorRole{IsAdmin: false}))
	assert.Equal(t, DecisionRejectUnpublishedOrOverdue, AuthorizeResponseCreate(QuestionnaireAccess{IsPublished: false}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionRejectUnpublishedOrOverdue, AuthorizeResponseCreate(QuestionnaireAccess{IsPublished: true, IsDueOver: true}, ActorRole{IsAdmin: true}))
	assert.Equal(t, DecisionDuplicateResponse, AuthorizeResponseCreate(QuestionnaireAccess{IsPublished: true, IsDuplicateAnswerAllowed: false}, ActorRole{HasActiveResponse: true}))
	assert.Equal(t, DecisionCreated, AuthorizeResponseCreate(QuestionnaireAccess{IsPublished: true, IsDuplicateAnswerAllowed: false}, ActorRole{HasActiveResponse: false}))

	assert.Equal(t, DecisionCannotRevertSubmittedToDraft, AuthorizeResponseDraftTransition(true, true))
	assert.Equal(t, DecisionAllowed, AuthorizeResponseDraftTransition(true, false))
	assert.Equal(t, DecisionDisallowMutation, AuthorizeAnonymityChange(true, false))
	assert.Equal(t, DecisionAllowed, AuthorizeAnonymityChange(false, true))

	assert.True(t, ShouldNotifyPublished(false, true))
	assert.False(t, ShouldNotifyPublished(true, true))
	assert.False(t, ShouldNotifyPublished(true, false))

	assert.True(t, IsVisibleInMyResponses(QuestionnaireAccess{IsPublished: true}, ResponseAccess{IsOwner: true}, ActorRole{}))
	assert.False(t, IsVisibleInMyResponses(QuestionnaireAccess{IsPublished: false}, ResponseAccess{IsOwner: true}, ActorRole{IsAdmin: false}))
	assert.True(t, IsVisibleInMyResponses(QuestionnaireAccess{IsPublished: false}, ResponseAccess{IsOwner: true}, ActorRole{IsAdmin: true}))
}

func TestAllMentionAndReminderPolicy(t *testing.T) {
	t.Parallel()

	assert.Equal(t, DecisionInvalidAdministrator, ValidateAdministrators(nil))
	assert.Equal(t, DecisionInvalidAdministrator, ValidateAdministrators([]string{AllMentionUser}))
	assert.Equal(t, DecisionInvalidAdministrator, ValidateAdministrators([]string{"alice", AllMentionUser}))
	assert.Equal(t, DecisionAllowed, ValidateAdministrators([]string{"alice"}))

	assert.True(t, IsTarget([]string{AllMentionUser}, "charlie"))
	assert.True(t, IsRemindEnabledForUser("charlie", []string{AllMentionUser}, nil, nil))
	assert.False(t, IsRemindEnabledForUser("charlie", []string{AllMentionUser}, nil, []string{"charlie"}))

	recs := ReminderRecipients(ReminderInput{
		IsPublished:         true,
		HasDueDate:          true,
		Targets:             []string{AllMentionUser},
		AllMembers:          []string{"alice", "bob", "charlie"},
		RemindEnabledUsers:  []string{"dave"},
		RemindDisabledUsers: []string{"bob"},
		SubmittedUsers:      []string{"alice"},
	})
	assert.Equal(t, []string{"charlie", "dave"}, recs)
	assert.True(t, ShouldNotifyReminder(recs))
	assert.False(t, ShouldNotifyReminder(ReminderRecipients(ReminderInput{IsPublished: true, HasDueDate: true, IsDueOver: true, Targets: []string{AllMentionUser}, AllMembers: []string{"charlie"}})))
	assert.False(t, ShouldNotifyReminder(ReminderRecipients(ReminderInput{IsPublished: false, HasDueDate: true, Targets: []string{AllMentionUser}, AllMembers: []string{"charlie"}})))
}

func TestDeletedQuestionnaireHidesResultsEvenFromAdmin(t *testing.T) {
	q := QuestionnaireAccess{IsDeleted: true, IsPublished: true, ResponseViewableBy: ViewableByAnyone}
	admin := ActorRole{IsAdmin: true}
	decision, err := AuthorizeResultRead(q, admin)
	require.NoError(t, err)
	assert.Equal(t, DecisionNotFound, decision)
	decision, err = AuthorizeResponseRead(q, ResponseAccess{IsOwner: true, IsSubmitted: true}, admin)
	require.NoError(t, err)
	assert.Equal(t, DecisionNotFound, decision)
	assert.Equal(t, DecisionNotFound, AuthorizeResponseCreate(q, admin))
}

func TestSubmittedResponseFollowsResultVisibility(t *testing.T) {
	q := QuestionnaireAccess{IsPublished: true, ResponseViewableBy: ViewableByRespondents}
	r := ResponseAccess{IsSubmitted: true}
	decision, err := AuthorizeResponseRead(q, r, ActorRole{})
	require.NoError(t, err)
	assert.Equal(t, DecisionForbidden, decision)
	decision, err = AuthorizeResponseRead(q, r, ActorRole{HasSubmittedResponse: true})
	require.NoError(t, err)
	assert.Equal(t, DecisionAllowed, decision)
	r.IsDeleted = true
	decision, err = AuthorizeResponseRead(q, r, ActorRole{IsAdmin: true})
	require.NoError(t, err)
	assert.Equal(t, DecisionNotFound, decision)
}

func TestInvalidVisibilityIsAnErrorRegardlessOfPublication(t *testing.T) {
	for _, published := range []bool{false, true} {
		_, err := AuthorizeResultRead(QuestionnaireAccess{IsPublished: published, ResponseViewableBy: "unknown"}, ActorRole{})
		require.ErrorIs(t, err, ErrInvalidResponseViewableBy)
	}
}

func TestUnknownDecisionNeverReturnsSuccess(t *testing.T) {
	assert.Equal(t, http.StatusInternalServerError, Decision(-1).HTTPStatus())
}
