package controller

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq/mock_traq"
	"go.uber.org/mock/gomock"
	"gopkg.in/guregu/null.v4"
)

// channelWebhook hands every posted message to the test goroutine.
type channelWebhook chan string

func (w channelWebhook) PostMessage(message string) error {
	w <- message
	return nil
}

// manualClock is advanced explicitly by the test.
type manualClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *manualClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *manualClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

func postPublishedQuestionnaire(t *testing.T, admin string, targets []string, due time.Time) int {
	t.Helper()
	params := newSampleQuestionnaire()
	params.Title = "reminder-" + admin
	params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}
	params.Target = openapi.UsersAndGroups{Users: targets, Groups: []uuid.UUID{}}
	params.IsPublished = true
	params.ResponseDueDateTime = &due
	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
	return detail.QuestionnaireId
}

func TestReminderWorkerDeliversDueReminderToPendingTargets(t *testing.T) {
	t.Parallel()

	start := time.Now()
	due := start.Add(90 * time.Minute).Truncate(time.Second)
	id := postPublishedQuestionnaire(t, "frmadmin", []string{"frmpending", "frmdone"}, due)
	_, err := q.PostQuestionnaireResponse(newTestEchoContext(), id, sampleAnswersFor(t, id, false), "frmdone")
	require.NoError(t, err)

	clock := &manualClock{now: start}
	webhook := make(channelWebhook, 8)
	re := newReminderWithDeps(clock.Now, nil)
	re.webhook = webhook
	require.NoError(t, re.PushReminder(id, &due))
	// Only the "1 hour before" reminder lies in the future at scheduling time.
	require.Len(t, collectJobs(re), 1)

	clock.Set(due.Add(-59 * time.Minute))
	ctx, cancel := context.WithCancel(t.Context())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		re.ReminderWorkerWithContext(ctx)
	}()

	var message string
	select {
	case message = <-webhook:
	case <-time.After(10 * time.Second):
		t.Fatal("due reminder was not delivered")
	}
	cancel()
	<-workerDone
	re.Wg.Wait()

	assert.Contains(t, message, "残り1時間です")
	assert.Contains(t, message, "@frmpending")
	assert.NotContains(t, message, "@frmdone", "users who already answered must not be reminded")
	active, err := re.CheckRemindStatus(id)
	require.NoError(t, err)
	assert.False(t, active, "a delivered reminder is consumed")
}

func TestReminderActionExpandsAllMentionToActiveMembers(t *testing.T) {
	t.Parallel()

	// A questionnaire targeting everyone would leak into other tests' listings,
	// so it is served by a mock instead of the shared database.
	const id = 1 << 30
	allMentionQuestionnaire := func(t *testing.T) *mock_model.MockIQuestionnaire {
		mockQ := mock_model.NewMockIQuestionnaire(gomock.NewController(t))
		mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), id).Return(&model.Questionnaires{
			ID:           id,
			Title:        "all",
			IsPublished:  true,
			ResTimeLimit: null.TimeFrom(time.Now().Add(2 * time.Hour)),
			Targets:      []model.Targets{{QuestionnaireID: id, UserTraqid: "traP"}},
		}, nil, nil, nil, []string{"admin"}, nil, nil, []string{"answered"}, nil)
		return mockQ
	}
	user := func(name string, bot bool) map[string]any {
		return map[string]any{
			"id": uuid.NewString(), "name": name, "displayName": name, "iconFileId": uuid.NewString(),
			"bot": bot, "state": 1, "updatedAt": "2026-01-01T00:00:00Z",
		}
	}

	t.Run("bots, respondents and the all-mention pseudo user are not mentioned", func(t *testing.T) {
		t.Parallel()
		webhook := make(channelWebhook, 8)
		re := newReminderWithDeps(time.Now, fakeTraQ(t, map[string]any{
			"/users": []any{user("alice", false), user("answered", false), user("BOT_x", true), user("traP", false)},
		}))
		re.webhook = webhook
		re.questionnaires = allMentionQuestionnaire(t)

		require.NoError(t, re.reminderAction(id, "1時間"))

		require.Len(t, webhook, 1)
		message := <-webhook
		assert.Contains(t, message, "@alice")
		assert.NotContains(t, message, "@answered")
		assert.NotContains(t, message, "@BOT_x")
		assert.NotContains(t, message, "@traP")
	})

	t.Run("member lookup failure aborts without posting", func(t *testing.T) {
		t.Parallel()
		webhook := make(channelWebhook, 8)
		re := newReminderWithDeps(time.Now, fakeTraQ(t, nil))
		re.webhook = webhook
		re.questionnaires = allMentionQuestionnaire(t)

		err := re.reminderAction(id, "1時間")

		require.Error(t, err)
		assert.Empty(t, webhook)
	})
}

func TestExecuteReminderOnceStopsOnDependencyFailure(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 10, 12, 0, 0, 0, jst)
	published := &model.Questionnaires{
		ID:           20,
		Title:        "T",
		IsPublished:  true,
		ResTimeLimit: null.TimeFrom(now.Add(time.Hour)),
		Targets:      []model.Targets{{QuestionnaireID: 20, UserTraqid: "alice"}},
	}
	noOverrides := func(context.Context, int) ([]model.ReminderTargets, error) { return nil, nil }
	errWebhook := errors.New("webhook down")

	testCases := []struct {
		description string
		infoErr     error
		overrides   func(context.Context, int) ([]model.ReminderTargets, error)
		postErr     error
		wantErr     error
		wantPosts   int
	}{
		{description: "questionnaire lookup failure", infoErr: errInjected, overrides: noOverrides, wantErr: errInjected},
		{
			description: "reminder override lookup failure",
			overrides:   func(context.Context, int) ([]model.ReminderTargets, error) { return nil, errInjected },
			wantErr:     errInjected,
		},
		{description: "webhook failure is reported", overrides: noOverrides, postErr: errWebhook, wantErr: errWebhook, wantPosts: 1},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			mockQ := mock_model.NewMockIQuestionnaire(ctrl)
			mockWH := mock_traq.NewMockIWebhook(ctrl)
			var info *model.Questionnaires
			if tc.infoErr == nil {
				info = published
			}
			mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), 20).Return(info, nil, nil, nil, []string{"admin"}, nil, nil, nil, tc.infoErr)
			mockWH.EXPECT().PostMessage(gomock.Any()).Return(tc.postErr).Times(tc.wantPosts)

			err := ExecuteReminderOnce(t.Context(), mockQ, tc.overrides, nil, mockWH, now, 20, "1時間")

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
