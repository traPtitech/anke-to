package controller

import (
	"context"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/google/btree"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/traq"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var jst = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		panic(err)
	}
	return loc
}()

type Job struct {
	Timestamp       time.Time
	QuestionnaireID int
	TimingIndex     int
	Action          func()
}

type Reminder struct {
	tree        *btree.BTreeG[*Job]
	index       map[int][]*Job
	mu          sync.Mutex
	commitLocks [64]sync.Mutex
	Wg          sync.WaitGroup
	wakeUpCh    chan struct{}
	now         func() time.Time
	traqClient  *traq.APIClient
	// webhook delivers reminder messages; nil means the real traQ webhook.
	webhook traq.IWebhook
	// questionnaires is read when a reminder fires; nil means the DB repository.
	questionnaires model.IQuestionnaire
}

func jobLess(a, b *Job) bool {
	if !a.Timestamp.Equal(b.Timestamp) {
		return a.Timestamp.Before(b.Timestamp)
	}
	if a.QuestionnaireID != b.QuestionnaireID {
		return a.QuestionnaireID < b.QuestionnaireID
	}
	return a.TimingIndex < b.TimingIndex
}

func NewReminder(traqClient *traq.APIClient) *Reminder {
	return newReminderWithDeps(time.Now, traqClient)
}

func newReminderWithClock(now func() time.Time) *Reminder {
	return newReminderWithDeps(now, nil)
}

func newReminderWithDeps(now func() time.Time, traqClient *traq.APIClient) *Reminder {
	if now == nil {
		now = time.Now
	}
	return &Reminder{
		tree:       btree.NewG(32, jobLess),
		index:      make(map[int][]*Job),
		mu:         sync.Mutex{},
		Wg:         sync.WaitGroup{},
		wakeUpCh:   make(chan struct{}, 1),
		now:        now,
		traqClient: traqClient,
	}
}

func (re *Reminder) nowTime() time.Time {
	if re.now != nil {
		return re.now()
	}
	return time.Now()
}

var (
	reminderTimingMinutes = []int{10080, 7200, 4320, 1440, 720, 360, 60}
	reminderTimingStrings = []string{"1週間", "5日", "3日", "1日", "12時間", "6時間", "1時間"}
)

func (re *Reminder) ReminderInit() {
	questionnaires, err := model.NewQuestionnaire().GetQuestionnairesInfoForReminder(context.Background())
	if err != nil {
		panic(err)
	}
	for _, questionnaire := range questionnaires {
		err := re.PushReminder(questionnaire.ID, &questionnaire.ResTimeLimit.Time)
		if err != nil {
			panic(err)
		}
	}
}

func (re *Reminder) ReminderWorker() {
	re.ReminderWorkerWithContext(context.Background())
}

func (re *Reminder) ReminderWorkerWithContext(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		job := re.peek()
		if job == nil {
			select {
			case <-ctx.Done():
				return
			case <-re.wakeUpCh:
				continue
			}
		}

		wait := job.Timestamp.Sub(re.nowTime())
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				return
			case <-timer.C:
			case <-re.wakeUpCh:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				continue
			}
		}

		job = re.popDue(re.nowTime())
		if job == nil {
			continue
		}

		re.Wg.Add(1)
		go func(j *Job) {
			defer re.Wg.Done()
			j.Action()
		}(job)
	}
}

func (re *Reminder) PushReminder(questionnaireID int, limit *time.Time) error {
	re.replaceSchedule(questionnaireID, limit)
	return nil
}

func (re *Reminder) replaceSchedule(questionnaireID int, limit *time.Time) {
	re.mu.Lock()
	defer re.mu.Unlock()
	for _, job := range re.index[questionnaireID] {
		re.tree.Delete(job)
	}
	delete(re.index, questionnaireID)
	defer re.notifyWorker()
	if limit == nil {
		return
	}
	now := re.nowTime()
	for i := range reminderTimingMinutes {
		timing := reminderTimingMinutes[i]
		timingStrings := reminderTimingStrings[i]
		remindTimeStamp := reminderTimestamp(*limit, timing)
		if remindTimeStamp.After(now) {
			re.pushLocked(&Job{
				Timestamp:       remindTimeStamp,
				QuestionnaireID: questionnaireID,
				TimingIndex:     i,
				Action: func() {
					err := re.reminderAction(questionnaireID, timingStrings)
					if err != nil {
						log.Printf("Failed to execute reminderAction for questionnaireID %d: %v", questionnaireID, err)
					}
				},
			})
		}
	}
}

func reminderTimestamp(limit time.Time, timingMinutes int) time.Time {
	limit = limit.In(jst)
	remindTimeStamp := limit.Add(-time.Duration(timingMinutes) * time.Minute)
	if timingMinutes < 24*60 {
		return remindTimeStamp
	}

	remindDateAt18 := time.Date(
		remindTimeStamp.Year(),
		remindTimeStamp.Month(),
		remindTimeStamp.Day(),
		18,
		0,
		0,
		0,
		jst,
	)
	if !remindDateAt18.After(remindTimeStamp) {
		return remindDateAt18
	}
	return remindDateAt18.AddDate(0, 0, -1)
}

func (re *Reminder) DeleteReminder(questionnaireID int) error {
	re.replaceSchedule(questionnaireID, nil)
	return nil
}

func (re *Reminder) CheckRemindStatus(questionnaireID int) (bool, error) {
	re.mu.Lock()
	defer re.mu.Unlock()
	jobs, exists := re.index[questionnaireID]
	return exists && len(jobs) > 0, nil
}

func (re *Reminder) push(job *Job) {
	re.mu.Lock()
	re.pushLocked(job)
	re.mu.Unlock()
	re.notifyWorker()
}

func (re *Reminder) pushLocked(job *Job) {
	re.tree.ReplaceOrInsert(job)
	re.index[job.QuestionnaireID] = append(re.index[job.QuestionnaireID], job)
}

func (re *Reminder) peek() *Job {
	re.mu.Lock()
	defer re.mu.Unlock()
	earliest, ok := re.tree.Min()
	if !ok {
		return nil
	}
	return earliest
}

func (re *Reminder) popDue(now time.Time) *Job {
	re.mu.Lock()
	defer re.mu.Unlock()
	earliest, ok := re.tree.Min()
	if !ok {
		return nil
	}
	if earliest.Timestamp.After(now) {
		return nil
	}
	re.tree.DeleteMin()
	jobs := re.index[earliest.QuestionnaireID]
	for i, j := range jobs {
		if j == earliest {
			re.index[earliest.QuestionnaireID] = append(jobs[:i], jobs[i+1:]...)
			break
		}
	}
	if len(re.index[earliest.QuestionnaireID]) == 0 {
		delete(re.index, earliest.QuestionnaireID)
	}
	return earliest
}

func (re *Reminder) notifyWorker() {
	select {
	case re.wakeUpCh <- struct{}{}:
	default:
	}
}

func classifyReminderOverrides(targets []model.Targets, overrides []model.ReminderTargets) (targetUsers, enabledUsers, disabledUsers []string) {
	overrideByUser := make(map[string]bool, len(overrides))
	for _, target := range overrides {
		overrideByUser[target.UserTraqid] = true
		if target.IsCanceled {
			disabledUsers = append(disabledUsers, target.UserTraqid)
		} else {
			enabledUsers = append(enabledUsers, target.UserTraqid)
		}
	}
	for _, target := range targets {
		if overrideByUser[target.UserTraqid] {
			continue
		}
		if target.IsCanceled {
			disabledUsers = append(disabledUsers, target.UserTraqid)
		} else {
			targetUsers = append(targetUsers, target.UserTraqid)
		}
	}
	return targetUsers, enabledUsers, disabledUsers
}

func fetchActiveNonBotMembers(ctx context.Context, client *traq.APIClient) ([]string, error) {
	if client == nil {
		client = traq.NewTraqAPIClient()
	}
	users, err := client.GetUsers(ctx)
	if err != nil {
		return nil, err
	}
	members := make([]string, 0, len(users))
	for _, u := range users {
		if u.Bot || u.Name == "" || u.Name == domain.AllMentionUser {
			continue
		}
		members = append(members, u.Name)
	}
	return members, nil
}

func computeReminderRecipients(targets []model.Targets, overrides []model.ReminderTargets, allMembers, submittedRespondents []string) []string {
	targetIDs, explicitEnabled, explicitDisabled := classifyReminderOverrides(targets, overrides)
	return domain.ReminderRecipients(domain.ReminderInput{
		IsPublished:         true,
		HasDueDate:          true,
		Targets:             targetIDs,
		AllMembers:          allMembers,
		RemindEnabledUsers:  explicitEnabled,
		RemindDisabledUsers: explicitDisabled,
		SubmittedUsers:      submittedRespondents,
	})
}

func (re *Reminder) reminderAction(questionnaireID int, leftTimeText string) error {
	var traqClient *traq.APIClient
	var webhook traq.IWebhook = traq.NewWebhook()
	var questionnaires model.IQuestionnaire = model.NewQuestionnaire()
	now := time.Now()
	if re != nil {
		traqClient = re.traqClient
		if re.webhook != nil {
			webhook = re.webhook
		}
		if re.questionnaires != nil {
			questionnaires = re.questionnaires
		}
		now = re.nowTime()
	}
	// リマインダーはリクエストの外で動くので、送信ごとに独立したトレースにする
	ctx, span := otel.Tracer("github.com/traPtitech/anke-to/controller").Start(context.Background(), "reminder.send",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.Int("anke_to.questionnaire.id", questionnaireID),
			attribute.String("anke_to.reminder.left_time", leftTimeText),
		),
	)
	defer span.End()
	err := executeReminderAction(
		ctx,
		questionnaires,
		model.NewReminderTarget().GetReminderTargets,
		func(ctx context.Context) ([]string, error) {
			return fetchActiveNonBotMembers(ctx, traqClient)
		},
		webhook,
		now,
		questionnaireID,
		leftTimeText,
	)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}

func ExecuteReminderOnce(
	ctx context.Context,
	questionnaireRepo model.IQuestionnaire,
	getReminderOverrides func(context.Context, int) ([]model.ReminderTargets, error),
	getAllMembers func(context.Context) ([]string, error),
	wh traq.IWebhook,
	now time.Time,
	questionnaireID int,
	leftTimeText string,
) error {
	return executeReminderAction(ctx, questionnaireRepo, getReminderOverrides, getAllMembers, wh, now, questionnaireID, leftTimeText)
}

func executeReminderAction(
	ctx context.Context,
	questionnaireRepo model.IQuestionnaire,
	getReminderOverrides func(context.Context, int) ([]model.ReminderTargets, error),
	getAllMembers func(context.Context) ([]string, error),
	wh traq.IWebhook,
	now time.Time,
	questionnaireID int,
	leftTimeText string,
) error {
	detail, err := questionnaireRepo.GetQuestionnaireInfo(ctx, questionnaireID)
	if err != nil {
		return err
	}
	questionnaire := detail.Questionnaire

	if !questionnaire.IsPublished {
		return nil
	}
	if !questionnaire.ResTimeLimit.Valid || !questionnaire.ResTimeLimit.Time.After(now) {
		return nil
	}

	reminderTargetOverrides, err := getReminderOverrides(ctx, questionnaireID)
	if err != nil {
		return err
	}

	targetUsers, _, _ := classifyReminderOverrides(questionnaire.Targets, reminderTargetOverrides)
	var allMembers []string
	if slices.Contains(targetUsers, domain.AllMentionUser) && getAllMembers != nil {
		allMembers, err = getAllMembers(ctx)
		if err != nil {
			return err
		}
	}

	reminderTargets := computeReminderRecipients(questionnaire.Targets, reminderTargetOverrides, allMembers, detail.Respondents)
	if !domain.ShouldNotifyReminder(reminderTargets) {
		return nil
	}

	reminderMessages := createReminderMessage(questionnaireID, questionnaire.Title, questionnaire.Description, detail.Administrators.All, questionnaire.ResTimeLimit.Time, reminderTargets, leftTimeText)
	for _, msg := range reminderMessages {
		err = wh.PostMessage(msg)
		if err != nil {
			return err
		}
	}

	return nil
}
