package controller

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
)

// Roll back the real SQL writes after the controller has finished its part.
type rollbackAtCommit struct {
	model.ITransaction
	reachedCommit bool
}

func (tx *rollbackAtCommit) Do(ctx context.Context, opts *sql.TxOptions, f func(context.Context) error) error {
	return tx.ITransaction.Do(ctx, opts, func(ctx context.Context) error {
		if err := f(ctx); err != nil {
			return err
		}
		tx.reachedCommit = true
		return errors.New("commit failed")
	})
}

func TestReminderLifecycle(t *testing.T) {
	ctx := echo.New().NewContext(httptest.NewRequest("POST", "/", nil), httptest.NewRecorder())
	webhook := &recordingWebhook{}
	q := newTestQuestionnaireWithWebhook(webhook)
	params := newSampleQuestionnaire()
	deadline := time.Now().AddDate(0, 0, 30).Truncate(time.Second)
	params.ResponseDueDateTime = &deadline
	params.IsPublished = true

	t.Run("aborted publication leaves no notifications or timers", func(t *testing.T) {
		tx := &rollbackAtCommit{ITransaction: ITransaction}
		repos := dbRepos()
		repos.webhook = webhook
		repos.transaction = tx
		failed := newQuestionnaireAPI(repos)
		_, err := failed.PostQuestionnaire(ctx, params)
		require.Error(t, err)
		require.True(t, tx.reachedCommit)
		require.Empty(t, webhook.messages)
		require.Nil(t, failed.peek())
	})

	detail, err := q.PostQuestionnaire(ctx, params)
	require.NoError(t, err)
	id := detail.QuestionnaireId
	t.Cleanup(func() { require.NoError(t, q.DeleteQuestionnaire(ctx, id)) })
	require.Len(t, webhook.messages, 1)
	first := q.peek()
	require.NotNil(t, first)
	t.Run("restart restores deadlines more than a week away", func(t *testing.T) {
		restarted := NewReminder(nil)
		restarted.ReminderInit()
		active, err := restarted.CheckRemindStatus(id)
		require.NoError(t, err)
		require.True(t, active)
	})
	for _, operation := range []string{"unpublish", "delete", "close"} {
		t.Run("failed "+operation+" preserves the original deadline", func(t *testing.T) {
			tx := &rollbackAtCommit{ITransaction: ITransaction}
			repos := dbRepos()
			repos.webhook = webhook
			repos.transaction = tx
			failed := newQuestionnaireAPI(repos)
			require.NoError(t, failed.PushReminder(id, &deadline))
			var err error
			switch operation {
			case "unpublish":
				edit := postQuestionnaireParams2EditQuestionnaireParams(id, detail.Questions, params)
				edit.IsPublished = false
				err = failed.EditQuestionnaire(ctx, id, edit)
			case "delete":
				err = failed.DeleteQuestionnaire(ctx, id)
			case "close":
				err = failed.CloseQuestionnaire(ctx, id)
			}
			require.Error(t, err)
			require.True(t, tx.reachedCommit)
			require.NotNil(t, failed.peek())
			require.Equal(t, first.Timestamp, failed.peek().Timestamp)
			require.Len(t, webhook.messages, 1)
		})
	}
	t.Run("committed extension replaces all previous reminders", func(t *testing.T) {
		extended := deadline.AddDate(0, 0, 14)
		edit := postQuestionnaireParams2EditQuestionnaireParams(id, detail.Questions, params)
		edit.ResponseDueDateTime = &extended
		require.NoError(t, q.EditQuestionnaire(ctx, id, edit))
		require.Nil(t, q.popDue(deadline))
		require.NotNil(t, q.popDue(extended))
		require.NoError(t, q.CloseQuestionnaire(ctx, id))
		require.Nil(t, q.popDue(extended))
	})
}

func TestRepeatedScheduleDoesNotLeavePhantomReminders(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, jst)
	r := newReminderWithClock(func() time.Time { return now })
	deadline := now.Add(2 * time.Hour)
	require.NoError(t, r.PushReminder(1, &deadline))
	require.NoError(t, r.PushReminder(1, &deadline))
	require.NotNil(t, r.popDue(deadline))
	require.Nil(t, r.popDue(deadline))
	active, err := r.CheckRemindStatus(1)
	require.NoError(t, err)
	require.False(t, active)
}
