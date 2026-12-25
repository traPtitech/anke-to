package model

import (
	"context"
	"testing"

	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReminderTarget(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	reminderTarget := NewReminderTarget()

	newQuestionnaire := func(t *testing.T) int {
		t.Helper()
		id, err := questionnaireImpl.InsertQuestionnaire(ctx, "reminder target test", "", null.Time{}, "public", true, false, false)
		require.NoError(t, err)
		return id
	}

	t.Run("not subscribed user is not found", func(t *testing.T) {
		t.Parallel()
		questionnaireID := newQuestionnaire(t)

		got, err := reminderTarget.GetReminderTarget(ctx, questionnaireID, userOne)
		assert.ErrorIs(t, err, ErrRecordNotFound)
		assert.Nil(t, got)

		list, err := reminderTarget.GetReminderTargets(ctx, questionnaireID)
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("upsert inserts then overwrites the cancel flag per user", func(t *testing.T) {
		t.Parallel()
		questionnaireID := newQuestionnaire(t)

		require.NoError(t, reminderTarget.UpsertReminderTarget(ctx, questionnaireID, userOne, true))
		require.NoError(t, reminderTarget.UpsertReminderTarget(ctx, questionnaireID, userTwo, true))

		got, err := reminderTarget.GetReminderTarget(ctx, questionnaireID, userOne)
		require.NoError(t, err)
		assert.Equal(t, ReminderTargets{QuestionnaireID: questionnaireID, UserTraqid: userOne, IsCanceled: true}, *got)

		// 同じ(アンケート, ユーザー)への2回目は新しい行を作らず上書きする
		require.NoError(t, reminderTarget.UpsertReminderTarget(ctx, questionnaireID, userOne, false))

		got, err = reminderTarget.GetReminderTarget(ctx, questionnaireID, userOne)
		require.NoError(t, err)
		assert.False(t, got.IsCanceled)

		list, err := reminderTarget.GetReminderTargets(ctx, questionnaireID)
		require.NoError(t, err)
		assert.ElementsMatch(t, []ReminderTargets{
			{QuestionnaireID: questionnaireID, UserTraqid: userOne, IsCanceled: false},
			{QuestionnaireID: questionnaireID, UserTraqid: userTwo, IsCanceled: true},
		}, list)
	})

	t.Run("delete removes only the given questionnaire's targets", func(t *testing.T) {
		t.Parallel()
		deletedID := newQuestionnaire(t)
		keptID := newQuestionnaire(t)
		require.NoError(t, reminderTarget.UpsertReminderTarget(ctx, deletedID, userOne, true))
		require.NoError(t, reminderTarget.UpsertReminderTarget(ctx, deletedID, userTwo, false))
		require.NoError(t, reminderTarget.UpsertReminderTarget(ctx, keptID, userOne, true))

		require.NoError(t, reminderTarget.DeleteReminderTargets(ctx, deletedID))

		deleted, err := reminderTarget.GetReminderTargets(ctx, deletedID)
		require.NoError(t, err)
		assert.Empty(t, deleted)

		kept, err := reminderTarget.GetReminderTargets(ctx, keptID)
		require.NoError(t, err)
		assert.Equal(t, []ReminderTargets{{QuestionnaireID: keptID, UserTraqid: userOne, IsCanceled: true}}, kept)

		// 対象がなくても削除はエラーにならない(冪等)
		assert.NoError(t, reminderTarget.DeleteReminderTargets(ctx, deletedID))
	})
}
