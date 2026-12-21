package controller

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/openapi"
)

func TestUniqueInOrder(t *testing.T) {
	t.Parallel()

	assert.Nil(t, uniqueInOrder[string](nil))
	assert.Equal(t, []string{}, uniqueInOrder([]string{}))
	assert.Equal(t, []string{"b", "a", "c"}, uniqueInOrder([]string{"b", "a", "b", "c", "a"}))

	input := []string{"x", "x"}
	_ = uniqueInOrder(input)
	assert.Equal(t, []string{"x", "x"}, input, "入力のスライスは書き換えない")
}

// TestPostAndEditQuestionnaireDeduplicatesUsersAndGroups は管理者・対象者のユーザーやグループを
// 重複して指定しても、主キーの重複で失敗せずに1件ずつ保存されることを確認する。
func TestPostAndEditQuestionnaireDeduplicatesUsersAndGroups(t *testing.T) {
	t.Parallel()

	group := uuid.New()
	memberID := uuid.NewString()
	routes := map[string]any{
		"/users": []any{map[string]any{
			"id": memberID, "name": "fdedupemember", "displayName": "", "iconFileId": uuid.NewString(),
			"bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z",
		}},
		"/groups/" + group.String() + "/members": []any{map[string]any{"id": memberID, "role": ""}},
	}
	controller := newTestQuestionnaireWithWebhook(&recordingWebhook{})
	controller.QuestionnaireCommand.traqClient = fakeTraQ(t, routes)

	assertStoredOnce := func(t *testing.T, questionnaireID int, admin, target string) {
		t.Helper()
		detail, err := IQuestionnaire.GetQuestionnaireInfo(context.Background(), questionnaireID)
		require.NoError(t, err)
		targets, targetUsers, targetGroups := detail.Targets.All, detail.Targets.Users, detail.Targets.Groups
		admins, adminUsers, adminGroups := detail.Administrators.All, detail.Administrators.Users, detail.Administrators.Groups
		assert.Equal(t, []string{admin}, adminUsers)
		assert.Equal(t, []uuid.UUID{group}, adminGroups)
		assert.ElementsMatch(t, []string{admin, "fdedupemember"}, admins)
		assert.Equal(t, []string{target}, targetUsers)
		assert.Equal(t, []uuid.UUID{group}, targetGroups)
		assert.ElementsMatch(t, []string{target, "fdedupemember"}, targets)
	}

	params := newSampleQuestionnaire()
	params.Title = "dedupe users and groups"
	params.IsPublished = false
	params.Admin = openapi.UsersAndGroups{Users: []string{"fdedupeadmin", "fdedupeadmin"}, Groups: []uuid.UUID{group, group}}
	params.Target = openapi.UsersAndGroups{Users: []string{"fdedupetarget", "fdedupetarget"}, Groups: []uuid.UUID{group, group}}

	detail, err := controller.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
	assertStoredOnce(t, detail.QuestionnaireId, "fdedupeadmin", "fdedupetarget")

	edit := postQuestionnaireParams2EditQuestionnaireParams(detail.QuestionnaireId, detail.Questions, newSampleQuestionnaire())
	edit.Title = params.Title
	edit.IsPublished = false
	editAdmin := openapi.UsersAndGroups{Users: []string{"fdedupeadmin2", "fdedupeadmin2"}, Groups: []uuid.UUID{group, group}}
	editTarget := openapi.UsersAndGroups{Users: []string{"fdedupetarget2", "fdedupetarget2"}, Groups: []uuid.UUID{group, group}}
	edit.Admin = &editAdmin
	edit.Target = &editTarget

	require.NoError(t, controller.EditQuestionnaire(newTestEchoContext(), detail.QuestionnaireId, edit))
	assertStoredOnce(t, detail.QuestionnaireId, "fdedupeadmin2", "fdedupetarget2")
	assert.Equal(t, []string{"fdedupeadmin2", "fdedupeadmin2"}, editAdmin.Users, "呼び出し元の値は書き換えない")
}
