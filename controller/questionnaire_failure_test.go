package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq"
)

// adminQuestionnaireCount counts questionnaires administrated by user, i.e.
// what the user would see as "their" questionnaires after a create attempt.
func adminQuestionnaireCount(t *testing.T, user string) int {
	t.Helper()
	questionnaires, err := IQuestionnaire.GetAdminQuestionnaires(context.Background(), user)
	require.NoError(t, err)
	return len(questionnaires)
}

func TestPostQuestionnaireRepositoryFailureLeavesNoTrace(t *testing.T) {
	t.Parallel()

	failingSteps := []string{
		"InsertQuestionnaire",
		"InsertTargets",
		"InsertTargetUsers",
		"InsertTargetGroups",
		"InsertAdministrators",
		"InsertAdministratorUsers",
		"InsertAdministratorGroups",
		"InsertQuestion",
		"InsertValidation",
		"InsertOption",
		"InsertScaleLabel",
	}
	for i, step := range failingSteps {
		t.Run("failure in "+step+" returns 500 without persisting, notifying or scheduling", func(t *testing.T) {
			t.Parallel()
			admin := fmt.Sprintf("fpost%d", i)
			webhook := &recordingWebhook{}
			plan := failOn(step)
			controller, _ := newFaultyControllers(plan, webhook)

			params := newSampleQuestionnaire()
			params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}
			params.IsPublished = true
			due := time.Now().Add(14 * 24 * time.Hour)
			params.ResponseDueDateTime = &due

			_, err := controller.PostQuestionnaire(newTestEchoContext(), params)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			require.True(t, plan.triggered())
			assert.Zero(t, adminQuestionnaireCount(t, admin), "the whole creation must be rolled back")
			assert.Empty(t, webhook.messages)
			assert.Nil(t, controller.peek(), "no reminder may be scheduled for an aborted creation")
		})
	}

	t.Run("failure to reload the committed questionnaire returns 500 after the creation is committed", func(t *testing.T) {
		t.Parallel()
		// The write itself succeeded; only the read-back failed. The data stays
		// (it was committed) and the publication was announced.
		admin := "fpostreload"
		webhook := &recordingWebhook{}
		controller, _ := newFaultyControllers(failOn("GetQuestionnaireInfo"), webhook)
		params := newSampleQuestionnaire()
		params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}

		_, err := controller.PostQuestionnaire(newTestEchoContext(), params)

		requireHTTPStatus(t, err, http.StatusInternalServerError)
		assert.Equal(t, 1, adminQuestionnaireCount(t, admin))
		assert.Len(t, webhook.messages, 1)
	})
}

// fakeTraQ serves only the given paths; everything else answers 500.
func fakeTraQ(t *testing.T, routes map[string]any) *traq.APIClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return traq.NewTraqAPIClientWithCacheTTL(srv.URL, 0)
}

func TestPostAndEditQuestionnaireTraQFailures(t *testing.T) {
	t.Parallel()

	group := uuid.New()
	memberID := uuid.NewString()
	user := map[string]any{
		"id": memberID, "name": "groupmember", "displayName": "", "iconFileId": uuid.NewString(),
		"bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z",
	}
	// Group membership resolves, but group names do not.
	membersOnly := map[string]any{
		"/users":                                 []any{user},
		"/groups/" + group.String() + "/members": []any{map[string]any{"id": memberID, "role": ""}},
	}

	testCases := []struct {
		description string
		routes      map[string]any
		target      []uuid.UUID
		admin       []uuid.UUID
		published   bool
	}{
		{description: "unresolvable target group", routes: nil, target: []uuid.UUID{group}},
		{description: "unresolvable admin group", routes: nil, admin: []uuid.UUID{group}},
		{description: "unresolvable target group name on publish", routes: membersOnly, target: []uuid.UUID{group}, published: true},
		{description: "unresolvable admin group name on publish", routes: membersOnly, admin: []uuid.UUID{group}, published: true},
	}
	for i, tc := range testCases {
		t.Run("post with "+tc.description+" returns 500 without persisting", func(t *testing.T) {
			t.Parallel()
			admin := fmt.Sprintf("ftraqp%d", i)
			webhook := &recordingWebhook{}
			controller, _ := newFaultyControllers(failOn(), webhook)
			controller.QuestionnaireCommand.traqClient = fakeTraQ(t, tc.routes)
			params := newSampleQuestionnaire()
			params.IsPublished = tc.published
			params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: append([]uuid.UUID{}, tc.admin...)}
			params.Target = openapi.UsersAndGroups{Users: []string{}, Groups: append([]uuid.UUID{}, tc.target...)}

			_, err := controller.PostQuestionnaire(newTestEchoContext(), params)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			assert.Zero(t, adminQuestionnaireCount(t, admin))
			assert.Empty(t, webhook.messages)
		})

		t.Run("edit with "+tc.description+" returns 500 and keeps the questionnaire", func(t *testing.T) {
			t.Parallel()
			admin := fmt.Sprintf("ftraqe%d", i)
			detail := createQuestionnaireFor(t, admin, "ftraqtarget", false)
			webhook := &recordingWebhook{}
			controller, _ := newFaultyControllers(failOn(), webhook)
			controller.QuestionnaireCommand.traqClient = fakeTraQ(t, tc.routes)
			edit := postQuestionnaireParams2EditQuestionnaireParams(detail.QuestionnaireId, detail.Questions, newSampleQuestionnaire())
			edit.Title = detail.Title + " (edited)"
			edit.IsPublished = tc.published
			edit.Admin = &openapi.UsersAndGroups{Users: []string{admin}, Groups: append([]uuid.UUID{}, tc.admin...)}
			edit.Target = &openapi.UsersAndGroups{Users: []string{}, Groups: append([]uuid.UUID{}, tc.target...)}

			err := controller.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, edit)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			after, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)
			require.NoError(t, err)
			assert.Equal(t, detail.Title, after.Title)
			assert.Empty(t, webhook.messages)
		})
	}
}

// editRequestTouchingEverything turns an unpublished sample questionnaire into a
// published one while replacing targets and admins, updating five existing
// questions, deleting the multiple-choice question and adding a new text,
// single-choice and scale question, so every repository write of
// EditQuestionnaire is exercised.
func editRequestTouchingEverything(t *testing.T, detail openapi.QuestionnaireDetail, admin string) openapi.EditQuestionnaireJSONRequestBody {
	t.Helper()
	require.Len(t, detail.Questions, 6)
	params := newSampleQuestionnaire()
	params.Title = detail.Title + " (edited)"
	params.IsPublished = true
	due := time.Now().Add(10 * 24 * time.Hour).Truncate(time.Second)
	params.ResponseDueDateTime = &due
	params.Admin = openapi.UsersAndGroups{Users: []string{admin, "fcoadmin"}, Groups: []uuid.UUID{}}
	params.Target = openapi.UsersAndGroups{Users: []string{"fnewtarget"}, Groups: []uuid.UUID{}}

	kept := []openapi.Question{detail.Questions[0], detail.Questions[1], detail.Questions[2], detail.Questions[3], detail.Questions[5]}
	for _, newQuestion := range []openapi.NewQuestion{params.Questions[0], params.Questions[3], params.Questions[5]} {
		added, err := newQuestion2Question(nil, nil, newQuestion)
		require.NoError(t, err)
		kept = append(kept, added)
	}
	return postQuestionnaireParams2EditQuestionnaireParams(detail.QuestionnaireId, kept, params)
}

func TestEditQuestionnaireRepositoryFailureRollsBackEveryChange(t *testing.T) {
	t.Parallel()

	failingSteps := []string{
		"LockQuestionnaireForUpdate",
		"UpdateQuestionnaire",
		"DeleteTargets",
		"DeleteTargetUsers",
		"DeleteTargetGroups",
		"InsertTargets",
		"InsertTargetUsers",
		"InsertTargetGroups",
		"DeleteAdministrators",
		"DeleteAdministratorUsers",
		"DeleteAdministratorGroups",
		"InsertAdministrators",
		"InsertAdministratorUsers",
		"InsertAdministratorGroups",
		"GetValidations",
		"UpdateQuestion",
		"UpdateValidation",
		"UpdateOptions",
		"UpdateScaleLabel",
		"InsertQuestion",
		"InsertValidation",
		"InsertOption",
		"InsertScaleLabel",
		"GetQuestions",
		"DeleteQuestion",
	}
	for i, step := range failingSteps {
		t.Run("failure in "+step+" returns 500 and leaves the questionnaire untouched", func(t *testing.T) {
			t.Parallel()
			admin := fmt.Sprintf("fedit%d", i)
			before := createQuestionnaireFor(t, admin, "foldtarget", false)
			webhook := &recordingWebhook{}
			plan := failOn(step)
			controller, _ := newFaultyControllers(plan, webhook)

			err := controller.EditQuestionnaire(newTestEchoContext(), before.QuestionnaireId, editRequestTouchingEverything(t, before, admin))

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			require.True(t, plan.triggered())
			after, err := q.GetQuestionnaire(newTestEchoContext(), before.QuestionnaireId)
			require.NoError(t, err)
			assert.Equal(t, before, after, "every write of the failed edit must be rolled back")
			assert.Empty(t, webhook.messages, "a rolled-back publication must not be announced")
			assert.Nil(t, controller.peek(), "a rolled-back publication must not schedule reminders")
		})
	}

	t.Run("the same edit succeeds without faults", func(t *testing.T) {
		// Guards the table above: each fault must be what breaks the edit.
		t.Parallel()
		admin := "feditok"
		before := createQuestionnaireFor(t, admin, "foldtarget", false)
		webhook := &recordingWebhook{}
		controller, _ := newFaultyControllers(failOn(), webhook)

		err := controller.EditQuestionnaire(newTestEchoContext(), before.QuestionnaireId, editRequestTouchingEverything(t, before, admin))

		require.NoError(t, err)
		after, err := q.GetQuestionnaire(newTestEchoContext(), before.QuestionnaireId)
		require.NoError(t, err)
		assert.Equal(t, before.Title+" (edited)", after.Title)
		assert.Len(t, after.Questions, 8)
		assert.ElementsMatch(t, []string{"fnewtarget"}, after.Target.Users)
		assert.ElementsMatch(t, []string{admin, "fcoadmin"}, after.Admin.Users)
		assert.Len(t, webhook.messages, 1)
		assert.NotNil(t, controller.peek())
	})

	readFailures := []struct {
		step   string
		err    error
		status int
	}{
		{step: "GetQuestionnaireInfo", err: errInjected, status: http.StatusInternalServerError},
		{step: "GetResponseIsAnonymousByQuestionnaireID", err: errInjected, status: http.StatusInternalServerError},
		{step: "LockQuestionnaireForUpdate", err: model.ErrRecordNotFound, status: http.StatusNotFound},
	}
	for i, tc := range readFailures {
		t.Run(fmt.Sprintf("%s returning %v maps to %d", tc.step, tc.err, tc.status), func(t *testing.T) {
			t.Parallel()
			admin := fmt.Sprintf("feditread%d", i)
			before := createQuestionnaireFor(t, admin, "foldtarget", false)
			controller, _ := newFaultyControllers(failOn().failWith(tc.step, tc.err), &recordingWebhook{})

			err := controller.EditQuestionnaire(newTestEchoContext(), before.QuestionnaireId, editRequestTouchingEverything(t, before, admin))

			requireHTTPStatus(t, err, tc.status)
			after, err := q.GetQuestionnaire(newTestEchoContext(), before.QuestionnaireId)
			require.NoError(t, err)
			assert.Equal(t, before, after)
		})
	}
}

func TestDeleteQuestionnaireRepositoryFailureKeepsQuestionnaireAndAnswers(t *testing.T) {
	t.Parallel()

	failingSteps := []string{
		"DeleteQuestionnaire",
		"DeleteTargets",
		"DeleteTargetUsers",
		"DeleteTargetGroups",
		"DeleteAdministrators",
		"DeleteAdministratorUsers",
		"DeleteAdministratorGroups",
		"GetQuestions",
		"DeleteOptions",
		"DeleteScaleLabel",
		"DeleteValidation",
		"DeleteQuestion",
		"DeleteRespondentsByQuestionnaireID",
		"DeleteResponsesByResponseIDs",
		"DeleteReminderTargets",
	}
	for i, step := range failingSteps {
		t.Run("failure in "+step+" returns 500 and keeps everything", func(t *testing.T) {
			t.Parallel()
			admin := fmt.Sprintf("fdel%d", i)
			respondent := fmt.Sprintf("fdelr%d", i)
			detail := createQuestionnaireFor(t, admin, respondent, true)
			response, err := q.PostQuestionnaireResponse(newTestEchoContext(), detail.QuestionnaireId, sampleAnswersFor(t, detail.QuestionnaireId, false), respondent)
			require.NoError(t, err)
			require.NoError(t, q.EditQuestionnaireMyRemindStatus(newTestEchoContext(), detail.QuestionnaireId, respondent, false))

			plan := failOn(step)
			controller, _ := newFaultyControllers(plan, &recordingWebhook{})
			require.NoError(t, controller.PushReminder(detail.QuestionnaireId, detail.ResponseDueDateTime))

			err = controller.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
			require.True(t, plan.triggered())
			after, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)
			require.NoError(t, err)
			assert.Equal(t, detail.Questions, after.Questions)
			stored, err := q.GetResponse(newTestEchoContext(), response.ResponseId)
			require.NoError(t, err)
			assert.Equal(t, response.Body, stored.Body)
			remind, err := q.GetQuestionnaireMyRemindStatus(newTestEchoContext(), detail.QuestionnaireId, respondent)
			require.NoError(t, err)
			assert.False(t, remind, "the reminder opt-out must survive a failed delete")
			active, err := controller.CheckRemindStatus(detail.QuestionnaireId)
			require.NoError(t, err)
			assert.True(t, active, "reminders must stay scheduled when the delete is rolled back")
		})
	}
}

func TestCloseQuestionnaireRepositoryFailureKeepsDeadlineAndReminders(t *testing.T) {
	t.Parallel()
	detail := createQuestionnaireFor(t, "fclose", "fclosetarget", true)
	controller, _ := newFaultyControllers(failOn("UpdateQuestionnaireLimit"), &recordingWebhook{})
	require.NoError(t, controller.PushReminder(detail.QuestionnaireId, detail.ResponseDueDateTime))

	err := controller.CloseQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)

	requireHTTPStatus(t, err, http.StatusInternalServerError)
	after, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)
	require.NoError(t, err)
	assert.Equal(t, detail.ResponseDueDateTime, after.ResponseDueDateTime)
	active, err := controller.CheckRemindStatus(detail.QuestionnaireId)
	require.NoError(t, err)
	assert.True(t, active)
}

func TestMyRemindStatusRepositoryFailures(t *testing.T) {
	t.Parallel()
	detail := createQuestionnaireFor(t, "fremind", "fremindtarget", true)

	for _, step := range []string{"GetQuestionnaireIsPublished", "GetTargets", "GetReminderTarget"} {
		t.Run("reading the status fails with 500 when "+step+" fails", func(t *testing.T) {
			t.Parallel()
			controller, _ := newFaultyControllers(failOn(step), &recordingWebhook{})
			_, err := controller.GetQuestionnaireMyRemindStatus(newTestEchoContext(), detail.QuestionnaireId, "fremindtarget")
			requireHTTPStatus(t, err, http.StatusInternalServerError)
		})
	}
	for _, step := range []string{"GetQuestionnaireIsPublished", "UpsertReminderTarget"} {
		t.Run("updating the status fails with 500 and keeps the old status when "+step+" fails", func(t *testing.T) {
			t.Parallel()
			user := "fremind" + strings.ToLower(step[:6])
			controller, _ := newFaultyControllers(failOn(step), &recordingWebhook{})
			err := controller.EditQuestionnaireMyRemindStatus(newTestEchoContext(), detail.QuestionnaireId, user, true)
			requireHTTPStatus(t, err, http.StatusInternalServerError)
			_, err = model.NewReminderTarget().GetReminderTarget(context.Background(), detail.QuestionnaireId, user)
			assert.ErrorIs(t, err, model.ErrRecordNotFound, "no override may be stored")
		})
	}
}

func TestGetQuestionnairesPropagatesRepositoryErrors(t *testing.T) {
	t.Parallel()
	// Ensure the list is not empty so the per-questionnaire lookups run.
	createQuestionnaireFor(t, "flist", "flisttarget", true)

	for _, step := range []string{"GetQuestionnaires", "GetNotAllRespondedQuestionnaireIDs", "GetRespondentInfos"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			plan := failOn(step)
			controller, _ := newFaultyControllers(plan, &recordingWebhook{})
			res, err := controller.GetQuestionnaires(newTestEchoContext(), "flist", openapi.GetQuestionnairesParams{})
			assert.ErrorIs(t, err, errInjected, "the handler maps the raw error to a status")
			assert.Empty(t, res.Questionnaires, "no partial list may be returned")
			assert.True(t, plan.triggered())
		})
	}
}

func TestGetQuestionnairePropagatesRepositoryError(t *testing.T) {
	t.Parallel()
	controller, _ := newFaultyControllers(failOn().failWith("GetQuestionnaireInfo", model.ErrRecordNotFound), &recordingWebhook{})
	_, err := controller.GetQuestionnaire(newTestEchoContext(), 1)
	assert.ErrorIs(t, err, model.ErrRecordNotFound, "the handler maps not-found to 404")
}

// insertRawQuestion bypasses controller validation to simulate rows written by
// older versions or manual DB maintenance.
func insertRawQuestion(t *testing.T, questionnaireID int, questionType string) int {
	t.Helper()
	id, err := IQuestion.InsertQuestion(context.Background(), questionnaireID, 1, 99, questionType, "raw", "", false)
	require.NoError(t, err)
	return id
}

func TestGetQuestionnaireFailsClosedOnCorruptedQuestionSettings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		description string
		corrupt     func(t *testing.T, questionnaireID int)
	}{
		{
			description: "number question with a non-numeric min bound",
			corrupt: func(t *testing.T, questionnaireID int) {
				id := insertRawQuestion(t, questionnaireID, "Number")
				require.NoError(t, IValidation.InsertValidation(context.Background(), id, model.Validations{MinBound: "abc"}))
			},
		},
		{
			description: "number question with a non-numeric max bound",
			corrupt: func(t *testing.T, questionnaireID int) {
				id := insertRawQuestion(t, questionnaireID, "Number")
				require.NoError(t, IValidation.InsertValidation(context.Background(), id, model.Validations{MaxBound: "abc"}))
			},
		},
		{
			description: "scale question without a scale label",
			corrupt: func(t *testing.T, questionnaireID int) {
				insertRawQuestion(t, questionnaireID, "LinearScale")
			},
		},
	}
	for i, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			detail := createQuestionnaireFor(t, fmt.Sprintf("fcorrupt%d", i), "fcorrupttarget", true)
			tc.corrupt(t, detail.QuestionnaireId)

			_, err := q.GetQuestionnaire(newTestEchoContext(), detail.QuestionnaireId)

			requireHTTPStatus(t, err, http.StatusInternalServerError)
		})
	}
}
