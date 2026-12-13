package controller

import (
	"context"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/google/btree"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/traq"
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
	tree     *btree.BTreeG[*Job]
	index    map[int][]*Job
	mu       sync.Mutex
	Wg       sync.WaitGroup
	wakeUpCh chan struct{}
	now      func() time.Time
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

func NewReminder() *Reminder {
	return newReminderWithClock(time.Now)
}

func newReminderWithClock(now func() time.Time) *Reminder {
	if now == nil {
		now = time.Now
	}
	return &Reminder{
		tree:     btree.NewG(32, jobLess),
		index:    make(map[int][]*Job),
		mu:       sync.Mutex{},
		Wg:       sync.WaitGroup{},
		wakeUpCh: make(chan struct{}, 1),
		now:      now,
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
	if limit == nil {
		return nil
	}
	now := re.nowTime()
	for i := range reminderTimingMinutes {
		timing := reminderTimingMinutes[i]
		timingStrings := reminderTimingStrings[i]
		remindTimeStamp := reminderTimestamp(*limit, timing)
		if remindTimeStamp.After(now) {
			re.push(&Job{
				Timestamp:       remindTimeStamp,
				QuestionnaireID: questionnaireID,
				TimingIndex:     i,
				Action: func() {
					err := reminderAction(questionnaireID, timingStrings)
					if err != nil {
						log.Printf("Failed to execute reminderAction for questionnaireID %d: %v", questionnaireID, err)
					}
				},
			})
		}
	}
	return nil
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
	re.mu.Lock()
	jobs, exists := re.index[questionnaireID]
	if exists {
		for _, job := range jobs {
			re.tree.Delete(job)
		}
		delete(re.index, questionnaireID)
	}
	re.mu.Unlock()

	if exists {
		re.notifyWorker()
	}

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
	re.tree.ReplaceOrInsert(job)
	re.index[job.QuestionnaireID] = append(re.index[job.QuestionnaireID], job)
	re.mu.Unlock()

	re.notifyWorker()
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

func computeReminderRecipients(targets []model.Targets, overrides []model.ReminderTargets, submittedRespondents []string) []string {
	respondantSet := make(map[string]struct{}, len(submittedRespondents))
	for _, respondent := range submittedRespondents {
		respondantSet[respondent] = struct{}{}
	}

	reminderTargetMap := make(map[string]bool, len(targets)+len(overrides))
	for _, target := range targets {
		reminderTargetMap[target.UserTraqid] = !target.IsCanceled
	}
	// reminder_targets stores per-user subscriptions independent from questionnaire targets.
	for _, target := range overrides {
		reminderTargetMap[target.UserTraqid] = !target.IsCanceled
	}

	var reminderTargets []string
	for userID, isEnabled := range reminderTargetMap {
		if !isEnabled {
			continue
		}
		if _, ok := respondantSet[userID]; ok {
			continue
		}
		reminderTargets = append(reminderTargets, userID)
	}
	sort.Strings(reminderTargets)
	return reminderTargets
}

func reminderAction(questionnaireID int, leftTimeText string) error {
	return executeReminderAction(
		context.Background(),
		model.NewQuestionnaire(),
		model.NewReminderTarget().GetReminderTargets,
		traq.NewWebhook(),
		time.Now(),
		questionnaireID,
		leftTimeText,
	)
}

func executeReminderAction(
	ctx context.Context,
	questionnaireRepo model.IQuestionnaire,
	getReminderOverrides func(context.Context, int) ([]model.ReminderTargets, error),
	wh traq.IWebhook,
	now time.Time,
	questionnaireID int,
	leftTimeText string,
) error {
	questionnaire, _, _, _, administrators, _, _, respondants, err := questionnaireRepo.GetQuestionnaireInfo(ctx, questionnaireID)
	if err != nil {
		return err
	}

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

	reminderTargets := computeReminderRecipients(questionnaire.Targets, reminderTargetOverrides, respondants)
	if len(reminderTargets) == 0 {
		return nil
	}

	reminderMessages := createReminderMessage(questionnaireID, questionnaire.Title, questionnaire.Description, administrators, questionnaire.ResTimeLimit.Time, reminderTargets, leftTimeText)
	for _, msg := range reminderMessages {
		err = wh.PostMessage(msg)
		if err != nil {
			return err
		}
	}

	return nil
}
