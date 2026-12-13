package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/model/mock_model"
	"github.com/traPtitech/anke-to/openapi"
	traqAPI "github.com/traPtitech/anke-to/traq"
	"github.com/traPtitech/anke-to/traq/mock_traq"
	"go.uber.org/mock/gomock"
	"gopkg.in/guregu/null.v4"
)

// nthJob returns the nth job (0-indexed) from the btree in ascending order.
func nthJob(re *Reminder, n int) *Job {
	var result *Job
	i := 0
	re.tree.Ascend(func(item *Job) bool {
		if i == n {
			result = item
			return false
		}
		i++
		return true
	})
	return result
}

func collectJobs(re *Reminder) []*Job {
	jobs := make([]*Job, 0, re.tree.Len())
	re.tree.Ascend(func(item *Job) bool {
		jobs = append(jobs, item)
		return true
	})
	return jobs
}

func TestPushReminder(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 5, 10, 12, 0, 0, 0, jst)

	t.Run("nil limit does not schedule reminders", func(t *testing.T) {
		t.Parallel()

		re := newReminderWithClock(func() time.Time { return baseNow })
		require.NoError(t, re.PushReminder(1, nil))
		assert.Zero(t, re.tree.Len())
	})

	testCases := []struct {
		description   string
		now           time.Time
		limit         time.Time
		expectedIndex []int
		firstAt       *time.Time
	}{
		{
			description:   "7 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 18, 12, 0, 0, 0, jst),
			expectedIndex: []int{0, 1, 2, 3, 4, 5, 6},
		},
		{
			description:   "6 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 16, 12, 0, 0, 0, jst),
			expectedIndex: []int{1, 2, 3, 4, 5, 6},
		},
		{
			description:   "5 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 14, 12, 0, 0, 0, jst),
			expectedIndex: []int{2, 3, 4, 5, 6},
		},
		{
			description:   "4 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 12, 12, 0, 0, 0, jst),
			expectedIndex: []int{3, 4, 5, 6},
		},
		{
			description:   "3 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 11, 1, 0, 0, 0, jst),
			expectedIndex: []int{4, 5, 6},
		},
		{
			description:   "2 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 10, 19, 0, 0, 0, jst),
			expectedIndex: []int{5, 6},
		},
		{
			description:   "1 reminder",
			now:           baseNow,
			limit:         time.Date(2026, 5, 10, 14, 0, 0, 0, jst),
			expectedIndex: []int{6},
		},
		{
			description:   "0 reminders",
			now:           baseNow,
			limit:         time.Date(2026, 5, 10, 12, 50, 0, 0, jst),
			expectedIndex: []int{},
		},
		{
			description:   "25h ahead before 18:00 JST includes same-day 18:00 1-day reminder",
			now:           time.Date(2026, 5, 10, 17, 30, 0, 0, jst),
			limit:         time.Date(2026, 5, 11, 18, 30, 0, 0, jst),
			expectedIndex: []int{3, 4, 5, 6},
			firstAt:       ptrTime(time.Date(2026, 5, 10, 18, 0, 0, 0, jst)),
		},
		{
			description:   "25h ahead after 18:00 JST skips past 18:00 1-day reminder",
			now:           time.Date(2026, 5, 10, 18, 30, 0, 0, jst),
			limit:         time.Date(2026, 5, 11, 19, 30, 0, 0, jst),
			expectedIndex: []int{4, 5, 6},
		},
		{
			description:   "exact 18:00 reminder before 18:00 JST is scheduled",
			now:           time.Date(2026, 5, 10, 17, 59, 0, 0, jst),
			limit:         time.Date(2026, 5, 11, 18, 0, 0, 0, jst),
			expectedIndex: []int{3, 4, 5, 6},
			firstAt:       ptrTime(time.Date(2026, 5, 10, 18, 0, 0, 0, jst)),
		},
		{
			description:   "exact 18:00 reminder at 18:00 JST is skipped",
			now:           time.Date(2026, 5, 10, 18, 0, 0, 0, jst),
			limit:         time.Date(2026, 5, 11, 18, 0, 0, 0, jst),
			expectedIndex: []int{4, 5, 6},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()

			re := newReminderWithClock(func() time.Time { return tc.now })
			limit := tc.limit
			require.NoError(t, re.PushReminder(1, &limit))

			jobs := collectJobs(re)
			require.Len(t, jobs, len(tc.expectedIndex))

			actualIndex := make([]int, len(jobs))
			for i, job := range jobs {
				actualIndex[i] = job.TimingIndex
				assert.Equal(t, reminderTimestamp(limit, reminderTimingMinutes[job.TimingIndex]), job.Timestamp)
				assert.True(t, job.Timestamp.After(tc.now))
			}
			assert.Equal(t, tc.expectedIndex, actualIndex)
			if tc.firstAt != nil {
				assert.Equal(t, *tc.firstAt, jobs[0].Timestamp)
			}
		})
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

func TestReminderTimestamp(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		description   string
		limit         time.Time
		timingMinutes int
		expected      time.Time
	}{
		{
			description:   "one week reminder before late night deadline is sent at 18 on nominal date",
			limit:         time.Date(2026, 5, 10, 23, 59, 0, 0, jst),
			timingMinutes: 10080,
			expected:      time.Date(2026, 5, 3, 18, 0, 0, 0, jst),
		},
		{
			description:   "one day reminder before noon deadline is sent at previous 18",
			limit:         time.Date(2026, 5, 10, 12, 0, 0, 0, jst),
			timingMinutes: 1440,
			expected:      time.Date(2026, 5, 8, 18, 0, 0, 0, jst),
		},
		{
			description:   "hour reminder keeps exact relative time",
			limit:         time.Date(2026, 5, 10, 23, 59, 0, 0, jst),
			timingMinutes: 60,
			expected:      time.Date(2026, 5, 10, 22, 59, 0, 0, jst),
		},
		{
			description:   "limit in UTC is normalized to JST before 18:00 rounding",
			limit:         time.Date(2026, 5, 10, 14, 59, 0, 0, time.UTC),
			timingMinutes: 10080,
			expected:      time.Date(2026, 5, 3, 18, 0, 0, 0, jst),
		},
		{
			description:   "exact 18:00 JST nominal timestamp stays at 18:00 on that day",
			limit:         time.Date(2026, 5, 10, 18, 0, 0, 0, jst),
			timingMinutes: 1440,
			expected:      time.Date(2026, 5, 9, 18, 0, 0, 0, jst),
		},
		{
			description:   "17:59:59 JST nominal timestamp rounds down to previous 18:00 JST",
			limit:         time.Date(2026, 5, 10, 17, 59, 59, 0, jst),
			timingMinutes: 1440,
			expected:      time.Date(2026, 5, 8, 18, 0, 0, 0, jst),
		},
		{
			description:   "18:00:01 JST nominal timestamp rounds down to same-day 18:00 JST",
			limit:         time.Date(2026, 5, 10, 18, 0, 1, 0, jst),
			timingMinutes: 1440,
			expected:      time.Date(2026, 5, 9, 18, 0, 0, 0, jst),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.description, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, testCase.expected, reminderTimestamp(testCase.limit, testCase.timingMinutes))
		})
	}
}

func TestDeleteReminder(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 5, 10, 12, 0, 0, 0, jst)

	testCases := []struct {
		description     string
		questionnaireID int
		deletedNum      int
		stillActiveIDs  []int
	}{
		{
			description:     "delete multiple reminders",
			questionnaireID: 1,
			deletedNum:      4,
			stillActiveIDs:  []int{2, 3},
		},
		{
			description:     "delete one reminder",
			questionnaireID: 2,
			deletedNum:      1,
			stillActiveIDs:  []int{1, 3},
		},
		{
			description:     "delete no reminder",
			questionnaireID: 100,
			deletedNum:      0,
			stillActiveIDs:  []int{1, 2, 3},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.description, func(t *testing.T) {
			t.Parallel()

			re := newReminderWithClock(func() time.Time { return baseNow })
			reminderLimit1 := time.Date(2026, 5, 12, 12, 0, 0, 0, jst)
			reminderLimit2 := time.Date(2026, 5, 10, 14, 0, 0, 0, jst)
			reminderLimit3 := time.Date(2026, 5, 11, 1, 0, 0, 0, jst)
			require.NoError(t, re.PushReminder(1, &reminderLimit1))
			require.NoError(t, re.PushReminder(2, &reminderLimit2))
			require.NoError(t, re.PushReminder(3, &reminderLimit3))

			jobsNum := re.tree.Len()
			require.Equal(t, 8, jobsNum)

			require.NoError(t, re.DeleteReminder(testCase.questionnaireID))
			assert.Equal(t, jobsNum-testCase.deletedNum, re.tree.Len(), "remaining reminder count")

			deletedStatus, err := re.CheckRemindStatus(testCase.questionnaireID)
			require.NoError(t, err)
			assert.False(t, deletedStatus, "deleted questionnaire should have no active reminders")

			for _, id := range testCase.stillActiveIDs {
				activeStatus, err := re.CheckRemindStatus(id)
				require.NoError(t, err)
				assert.True(t, activeStatus, "other questionnaire reminders should remain active")
			}
		})
	}
}

func TestCheckRemindStatus(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 5, 10, 12, 0, 0, 0, jst)

	testCases := []struct {
		description     string
		questionnaireID int
		expectedStatus  bool
	}{
		{
			description:     "questionnaire with multiple reminders",
			questionnaireID: 1,
			expectedStatus:  true,
		},
		{
			description:     "questionnaire with one reminder",
			questionnaireID: 2,
			expectedStatus:  true,
		},
		{
			description:     "questionnaire with no reminder",
			questionnaireID: 100,
			expectedStatus:  false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.description, func(t *testing.T) {
			t.Parallel()

			re := newReminderWithClock(func() time.Time { return baseNow })
			reminderLimit1 := time.Date(2026, 5, 12, 12, 0, 0, 0, jst)
			reminderLimit2 := time.Date(2026, 5, 10, 14, 0, 0, 0, jst)
			reminderLimit3 := time.Date(2026, 5, 11, 1, 0, 0, 0, jst)
			require.NoError(t, re.PushReminder(1, &reminderLimit1))
			require.NoError(t, re.PushReminder(2, &reminderLimit2))
			require.NoError(t, re.PushReminder(3, &reminderLimit3))

			status, err := re.CheckRemindStatus(testCase.questionnaireID)
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedStatus, status, "reminder status")
		})
	}
}

func TestReminderWorkerReschedulesEarlierJob(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		type jobExec struct {
			questionnaireID int
			executedAt      time.Time
		}

		re := NewReminder(nil)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		now := time.Now()
		laterDue := now.Add(10 * time.Minute)
		earlierDue := now.Add(1 * time.Minute)
		executedCh := make(chan jobExec, 2)

		re.push(&Job{
			Timestamp:       laterDue,
			QuestionnaireID: 1,
			Action: func() {
				executedCh <- jobExec{questionnaireID: 1, executedAt: time.Now()}
			},
		})

		workerDone := make(chan struct{})
		go func() {
			defer close(workerDone)
			re.ReminderWorkerWithContext(ctx)
		}()

		synctest.Wait()

		re.push(&Job{
			Timestamp:       earlierDue,
			QuestionnaireID: 2,
			Action: func() {
				executedCh <- jobExec{questionnaireID: 2, executedAt: time.Now()}
			},
		})

		time.Sleep(1 * time.Minute)
		synctest.Wait()

		first := <-executedCh
		assert.Equal(t, 2, first.questionnaireID, "earlier job should run before later job")
		assert.Equal(t, earlierDue, first.executedAt)
		assert.Empty(t, executedCh, "later job should not have executed yet")

		time.Sleep(9 * time.Minute)
		synctest.Wait()

		second := <-executedCh
		assert.Equal(t, 1, second.questionnaireID, "later job should run second")
		assert.Equal(t, laterDue, second.executedAt)

		cancel()
		synctest.Wait()
		<-workerDone
		re.Wg.Wait()
	})
}

func TestReminderWorkerStopsWhileWaitingOnTimer(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		re := NewReminder(nil)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		fired := make(chan struct{}, 1)
		re.push(&Job{
			Timestamp:       time.Now().Add(1 * time.Hour),
			QuestionnaireID: 1,
			Action: func() {
				fired <- struct{}{}
			},
		})

		workerDone := make(chan struct{})
		go func() {
			defer close(workerDone)
			re.ReminderWorkerWithContext(ctx)
		}()

		synctest.Wait()
		cancel()
		synctest.Wait()

		<-workerDone
		re.Wg.Wait()
		assert.Empty(t, fired, "canceled pending job must not fire")
	})
}

func TestReminderWorkerStopsOnEmptyQueueCancel(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		re := NewReminder(nil)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		workerDone := make(chan struct{})
		go func() {
			defer close(workerDone)
			re.ReminderWorkerWithContext(ctx)
		}()

		synctest.Wait()
		cancel()
		synctest.Wait()

		<-workerDone
		re.Wg.Wait()
	})
}

func TestPush(t *testing.T) {
	t.Parallel()

	re := NewReminder(nil)

	testCases := []struct {
		description string
		job         *Job
		position    int
	}{
		{
			description: "push to empty queue",
			job: &Job{
				Timestamp:       time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
				QuestionnaireID: 1,
				Action:          func() {},
			},
			position: 0,
		},
		{
			description: "push to queue with one job",
			job: &Job{
				Timestamp:       time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
				QuestionnaireID: 2,
				Action:          func() {},
			},
			position: 1,
		},
		{
			description: "push to queue and sort",
			job: &Job{
				Timestamp:       time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
				QuestionnaireID: 3,
				Action:          func() {},
			},
			position: 1,
		},
	}

	for i, testCase := range testCases {
		re.push(testCase.job)
		assert.Equal(t, i+1, re.tree.Len(), "queue length after %s", testCase.description)
		got := nthJob(re, testCase.position)
		require.NotNil(t, got)
		assert.Equal(t, testCase.job.Timestamp, got.Timestamp, testCase.description)
		assert.Equal(t, testCase.job.QuestionnaireID, got.QuestionnaireID, testCase.description)
	}
}

func TestPop(t *testing.T) {
	t.Parallel()

	re := NewReminder(nil)

	jobs := []*Job{
		{
			Timestamp:       time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
			QuestionnaireID: 1,
			Action:          func() {},
		},
		{
			Timestamp:       time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
			QuestionnaireID: 1,
			Action:          func() {},
		},
		{
			Timestamp:       time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
			QuestionnaireID: 1,
			Action:          func() {},
		},
	}

	for _, job := range jobs {
		re.push(job)
	}

	testCases := []struct {
		description string
		num         int
	}{
		{
			description: "pop queue with 3 jobs",
			num:         2,
		},
		{
			description: "pop queue with 2 jobs",
			num:         1,
		},
		{
			description: "pop queue with one job",
			num:         0,
		},
		{
			description: "pop queue with no jobs",
			num:         0,
		},
	}

	for _, testCase := range testCases {
		re.popDue(time.Date(2003, 1, 1, 0, 0, 0, 0, time.UTC))
		assert.Equal(t, testCase.num, re.tree.Len(), testCase.description)
		if testCase.num != 0 {
			earliest, ok := re.tree.Min()
			assert.True(t, ok, testCase.description)
			assert.Equal(t, jobs[3-testCase.num].Timestamp, earliest.Timestamp, testCase.description)
			assert.Equal(t, jobs[3-testCase.num].QuestionnaireID, earliest.QuestionnaireID, testCase.description)
		}
	}
}

func TestReminderActionUnpublished(t *testing.T) {
	responseDueDateTimePlus := time.Now().Add(24 * time.Hour)
	params := openapi.PostQuestionnaireJSONRequestBody{
		Admin:                    sampleAdmin,
		Description:              "リマインダーテスト用アンケート",
		IsDuplicateAnswerAllowed: false,
		IsAnonymous:              false,
		IsPublished:              false,
		Questions:                []openapi.NewQuestion{},
		ResponseDueDateTime:      &responseDueDateTimePlus,
		ResponseViewableBy:       "anyone",
		Target:                   sampleTarget,
		Title:                    "未公開リマインダーテスト",
	}

	e := echo.New()
	body, err := json.Marshal(params)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/questionnaires", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)

	detail, err := q.PostQuestionnaire(ctx, params)
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	mockWH := mock_traq.NewMockIWebhook(ctrl)
	mockWH.EXPECT().PostMessage(gomock.Any()).Times(0)

	err = executeReminderAction(
		t.Context(),
		model.NewQuestionnaire(),
		model.NewReminderTarget().GetReminderTargets,
		nil,
		mockWH,
		time.Now(),
		detail.QuestionnaireId,
		"1日",
	)
	assert.NoError(t, err, "reminderAction should return nil and send nothing for unpublished questionnaire")
}

func TestExecuteReminderActionSkippingAndRecipients(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 10, 12, 0, 0, 0, jst)
	futureLimit := null.NewTime(now.Add(24*time.Hour), true)
	pastLimit := null.NewTime(now.Add(-1*time.Minute), true)

	t.Run("skips expired or missing deadline without posting webhook", func(t *testing.T) {
		t.Parallel()

		for _, limit := range []null.Time{pastLimit, null.NewTime(time.Time{}, false)} {
			ctrl := gomock.NewController(t)
			mockQ := mock_model.NewMockIQuestionnaire(ctrl)
			mockWH := mock_traq.NewMockIWebhook(ctrl)
			mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), 10).Return(
				&model.Questionnaires{
					ID:           10,
					Title:        "T",
					IsPublished:  true,
					ResTimeLimit: limit,
					Targets:      []model.Targets{{QuestionnaireID: 10, UserTraqid: "alice"}},
				},
				[]string{"alice"}, []string{"alice"}, nil, []string{"admin"}, []string{"admin"}, nil, nil, nil,
			)
			mockWH.EXPECT().PostMessage(gomock.Any()).Times(0)

			err := executeReminderAction(
				t.Context(),
				mockQ,
				func(context.Context, int) ([]model.ReminderTargets, error) {
					t.Fatal("should not query overrides when expired/no deadline")
					return nil, nil
				},
				nil,
				mockWH,
				now,
				10,
				"1日",
			)
			require.NoError(t, err)
		}
	})

	t.Run("skips webhook when all recipients submitted or canceled", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		mockQ := mock_model.NewMockIQuestionnaire(ctrl)
		mockWH := mock_traq.NewMockIWebhook(ctrl)
		mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), 11).Return(
			&model.Questionnaires{
				ID:           11,
				Title:        "T",
				IsPublished:  true,
				ResTimeLimit: futureLimit,
				Targets: []model.Targets{
					{QuestionnaireID: 11, UserTraqid: "alice", IsCanceled: false},
					{QuestionnaireID: 11, UserTraqid: "bob", IsCanceled: false},
					{QuestionnaireID: 11, UserTraqid: "carol", IsCanceled: true},
				},
			},
			[]string{"alice", "bob", "carol"}, []string{"alice", "bob", "carol"}, nil,
			[]string{"admin"}, []string{"admin"}, nil,
			[]string{"alice"},
			nil,
		)
		mockWH.EXPECT().PostMessage(gomock.Any()).Times(0)

		err := executeReminderAction(
			t.Context(),
			mockQ,
			func(context.Context, int) ([]model.ReminderTargets, error) {
				return []model.ReminderTargets{
					{QuestionnaireID: 11, UserTraqid: "bob", IsCanceled: true},
				}, nil
			},
			nil,
			mockWH,
			now,
			11,
			"1日",
		)
		require.NoError(t, err)
	})

	t.Run("posts webhook only for unanswered non-canceled recipients including opt-in override", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		mockQ := mock_model.NewMockIQuestionnaire(ctrl)
		mockWH := mock_traq.NewMockIWebhook(ctrl)
		mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), 12).Return(
			&model.Questionnaires{
				ID:           12,
				Title:        "ActiveSurvey",
				IsPublished:  true,
				ResTimeLimit: futureLimit,
				Targets: []model.Targets{
					{QuestionnaireID: 12, UserTraqid: "alice", IsCanceled: false},
					{QuestionnaireID: 12, UserTraqid: "bob", IsCanceled: false},
					{QuestionnaireID: 12, UserTraqid: "carol", IsCanceled: true},
				},
			},
			[]string{"alice", "bob", "carol"}, []string{"alice", "bob", "carol"}, nil,
			[]string{"admin"}, []string{"admin"}, nil,
			[]string{"alice"},
			nil,
		)

		var posted string
		mockWH.EXPECT().PostMessage(gomock.Any()).DoAndReturn(func(msg string) error {
			posted = msg
			return nil
		}).Times(1)

		err := executeReminderAction(
			t.Context(),
			mockQ,
			func(context.Context, int) ([]model.ReminderTargets, error) {
				return []model.ReminderTargets{
					{QuestionnaireID: 12, UserTraqid: "carol", IsCanceled: false},
					{QuestionnaireID: 12, UserTraqid: "dave", IsCanceled: false},
				}, nil
			},
			nil,
			mockWH,
			now,
			12,
			"1日",
		)
		require.NoError(t, err)
		assert.NotContains(t, posted, "@alice")
		assert.Contains(t, posted, "@bob @carol @dave")
	})

	t.Run("expands @traP targets to unsubmitted non-canceled active members", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		mockQ := mock_model.NewMockIQuestionnaire(ctrl)
		mockWH := mock_traq.NewMockIWebhook(ctrl)
		mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), 13).Return(
			&model.Questionnaires{
				ID:           13,
				Title:        "AllMentionSurvey",
				IsPublished:  true,
				ResTimeLimit: futureLimit,
				Targets: []model.Targets{
					{QuestionnaireID: 13, UserTraqid: domain.AllMentionUser, IsCanceled: false},
				},
			},
			[]string{domain.AllMentionUser}, []string{domain.AllMentionUser}, nil,
			[]string{"admin"}, []string{"admin"}, nil,
			[]string{"alice"},
			nil,
		)

		var posted string
		mockWH.EXPECT().PostMessage(gomock.Any()).DoAndReturn(func(msg string) error {
			posted = msg
			return nil
		}).Times(1)

		err := executeReminderAction(
			t.Context(),
			mockQ,
			func(context.Context, int) ([]model.ReminderTargets, error) {
				return []model.ReminderTargets{
					{QuestionnaireID: 13, UserTraqid: "bob", IsCanceled: true},
				}, nil
			},
			func(context.Context) ([]string, error) {
				return []string{"alice", "bob", "carol", "dave"}, nil
			},
			mockWH,
			now,
			13,
			"1日",
		)
		require.NoError(t, err)
		assert.NotContains(t, posted, "@traP")
		assert.NotContains(t, posted, "@alice")
		assert.NotContains(t, posted, "@bob")
		assert.Contains(t, posted, "@carol @dave")
	})

	t.Run("skips webhook on @traP target when all members submitted or canceled", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		mockQ := mock_model.NewMockIQuestionnaire(ctrl)
		mockWH := mock_traq.NewMockIWebhook(ctrl)
		mockQ.EXPECT().GetQuestionnaireInfo(gomock.Any(), 14).Return(
			&model.Questionnaires{
				ID:           14,
				Title:        "AllMentionEmptySurvey",
				IsPublished:  true,
				ResTimeLimit: futureLimit,
				Targets: []model.Targets{
					{QuestionnaireID: 14, UserTraqid: domain.AllMentionUser, IsCanceled: false},
				},
			},
			[]string{domain.AllMentionUser}, []string{domain.AllMentionUser}, nil,
			[]string{"admin"}, []string{"admin"}, nil,
			[]string{"alice"},
			nil,
		)
		mockWH.EXPECT().PostMessage(gomock.Any()).Times(0)

		err := executeReminderAction(
			t.Context(),
			mockQ,
			func(context.Context, int) ([]model.ReminderTargets, error) {
				return []model.ReminderTargets{
					{QuestionnaireID: 14, UserTraqid: "bob", IsCanceled: true},
				}, nil
			},
			func(context.Context) ([]string, error) {
				return []string{"alice", "bob"}, nil
			},
			mockWH,
			now,
			14,
			"1日",
		)
		require.NoError(t, err)
	})

	t.Run("fetchActiveNonBotMembers excludes bots, empty names, and @traP", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": uuid.NewString(), "name": "alice", "displayName": "Alice", "iconFileId": uuid.NewString(), "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"},
				{"id": uuid.NewString(), "name": "BOT_Webhook", "displayName": "Bot", "iconFileId": uuid.NewString(), "bot": true, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"},
				{"id": uuid.NewString(), "name": domain.AllMentionUser, "displayName": "traP", "iconFileId": uuid.NewString(), "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"},
				{"id": uuid.NewString(), "name": "", "displayName": "Empty", "iconFileId": uuid.NewString(), "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"},
				{"id": uuid.NewString(), "name": "bob", "displayName": "Bob", "iconFileId": uuid.NewString(), "bot": false, "state": 1, "updatedAt": "2026-01-01T00:00:00Z"},
			})
		}))
		defer srv.Close()

		client := traqAPI.NewTraqAPIClientWithCacheTTL(srv.URL, 0)
		members, err := fetchActiveNonBotMembers(t.Context(), client)
		require.NoError(t, err)
		assert.Equal(t, []string{"alice", "bob"}, members)
	})
}
