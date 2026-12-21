package controller

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq"
	"github.com/traPtitech/anke-to/usecase"
)

// QuestionnaireCommand アンケートの作成・編集・締め切り・削除
type QuestionnaireCommand struct {
	questionnaires  model.IQuestionnaire
	members         *MemberStore
	questions       *QuestionStore
	responses       *ResponseStore
	transaction     model.ITransaction
	webhook         traq.IWebhook
	traqClient      *traq.APIClient
	reminder        *Reminder
	query           *QuestionnaireQuery
	idempotencyKeys IdempotencyKeyRepository
}

func NewQuestionnaireCommand(
	questionnaire model.IQuestionnaire,
	members *MemberStore,
	questions *QuestionStore,
	responses *ResponseStore,
	transaction model.ITransaction,
	webhook traq.IWebhook,
	traqClient *traq.APIClient,
	reminder *Reminder,
	query *QuestionnaireQuery,
	idempotencyKeys IdempotencyKeyRepository,
) *QuestionnaireCommand {
	return &QuestionnaireCommand{
		questionnaires:  questionnaire,
		members:         members,
		questions:       questions,
		responses:       responses,
		transaction:     transaction,
		webhook:         webhook,
		traqClient:      traqClient,
		reminder:        reminder,
		query:           query,
		idempotencyKeys: idempotencyKeys,
	}
}

func nullTimeFrom(t *time.Time) null.Time {
	if t == nil {
		return null.Time{}
	}
	return null.TimeFrom(*t)
}

// writeWithReminder はDBのコミット成功後にだけ通知予約を差し替える。
// 同じアンケートへの書き込みはDBの行ロックで直列化される。行ロックを
// 解放する直前から予約反映までの順序も維持し、古い期限での上書きを防ぐ。
// 作成時は write 内で初めてIDが決まる。
func (s *QuestionnaireCommand) writeWithReminder(ctx context.Context, id *int, published bool, limit *time.Time, write func(context.Context) error) error {
	var unlock func()
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	err := s.transaction.Do(ctx, nil, func(tx context.Context) error {
		if err := write(tx); err != nil {
			return err
		}
		lock := &s.reminder.commitLocks[uint(*id)%uint(len(s.reminder.commitLocks))]
		lock.Lock()
		unlock = lock.Unlock
		return nil
	})
	if err != nil {
		return err
	}
	if !published {
		limit = nil
	}
	s.reminder.replaceSchedule(*id, limit)
	return nil
}

// rollOutAdministrators 管理者を展開して検証する。管理者一覧はキャッシュを使わず最新を引く
func (s *QuestionnaireCommand) rollOutAdministrators(c *echo.Context, admin openapi.UsersAndGroups) (model.QuestionnaireMembers, error) {
	all, err := rollOutUsersAndGroups(traq.WithBypassCache(c.Request().Context()), s.traqClient, admin.Users, admin.Groups)
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to roll out administrators", "error", err)
		return model.QuestionnaireMembers{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to roll out administrators")
	}
	if err := usecase.ValidateAdministrators(all); err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "invalid administrators", "administrators", all)
		return model.QuestionnaireMembers{}, usecaseHTTPError(err)
	}
	return model.QuestionnaireMembers{All: all, Users: admin.Users, Groups: admin.Groups}, nil
}

func (s *QuestionnaireCommand) rollOutTargets(c *echo.Context, target openapi.UsersAndGroups) (model.QuestionnaireMembers, error) {
	all, err := rollOutUsersAndGroups(c.Request().Context(), s.traqClient, target.Users, target.Groups)
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to roll out users and groups", "error", err)
		return model.QuestionnaireMembers{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to roll out users and groups")
	}
	return model.QuestionnaireMembers{All: all, Users: target.Users, Groups: target.Groups}, nil
}

// publicationMessages 公開の通知文。宛先にはグループ名も並べる
type publicationMessages struct {
	targetGroupNames []string
	adminGroupNames  []string
}

func (s *QuestionnaireCommand) groupNames(ctx context.Context, targetGroups, adminGroups []uuid.UUID) (publicationMessages, error) {
	targetNames, err := uuid2GroupNames(ctx, s.traqClient, targetGroups)
	if err != nil {
		return publicationMessages{}, err
	}
	adminNames, err := uuid2GroupNames(ctx, s.traqClient, adminGroups)
	if err != nil {
		return publicationMessages{}, err
	}
	return publicationMessages{targetGroupNames: targetNames, adminGroupNames: adminNames}, nil
}

func (p publicationMessages) build(questionnaireID int, title, description string, due null.Time, targets, admins model.QuestionnaireMembers) []string {
	return createQuestionnaireMessage(
		questionnaireID,
		title,
		description,
		slices.Concat(admins.All, p.adminGroupNames),
		due,
		slices.Concat(targets.All, p.targetGroupNames),
	)
}

// postMessages 通知の失敗はログに残すだけで、書き込み自体は成功として扱う
func (s *QuestionnaireCommand) postMessages(c *echo.Context, questionnaireID int, messages []string) {
	for _, message := range messages {
		if err := s.webhook.PostMessage(message); err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to post questionnaire publication message", "questionnaire_id", questionnaireID, "error", err)
		}
	}
}

// PostQuestionnaire Idempotency-Key なしでアンケートを作成する
func (s *QuestionnaireCommand) PostQuestionnaire(c *echo.Context, params openapi.PostQuestionnaireJSONRequestBody) (openapi.QuestionnaireDetail, error) {
	return s.PostQuestionnaireWithIdempotencyKey(c, params, "", "")
}

// PostQuestionnaireWithIdempotencyKey アンケートを作成する。idempotencyKey が空でなければ、
// userID が同じキーで同じ内容をすでに送っていた場合は作成せずにそのアンケートを返す。
// 作成のコミット後に読み出しが失敗しても、同じキーで再送すれば重複せずに取得できる。
func (s *QuestionnaireCommand) PostQuestionnaireWithIdempotencyKey(c *echo.Context, params openapi.PostQuestionnaireJSONRequestBody, userID string, idempotencyKey string) (openapi.QuestionnaireDetail, error) {
	idem, err := newIdempotentCreation(s.idempotencyKeys, userID, idempotencyScopePostQuestionnaire, idempotencyKey, params)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	questionnaireID, err := idem.run(c.Request().Context(), func() (int, error) {
		return s.createQuestionnaire(c, params, idem)
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return openapi.QuestionnaireDetail{}, httpErr
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to create a questionnaire", "error", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to create a questionnaire")
	}
	return s.query.getCreated(c, questionnaireID)
}

// createQuestionnaire アンケートを作成してコミットし、公開時は通知を送って、作成したIDを返す
func (s *QuestionnaireCommand) createQuestionnaire(c *echo.Context, params openapi.PostQuestionnaireJSONRequestBody, idem *idempotentCreation) (int, error) {
	if err := usecase.ValidateQuestionnaireFields(params.Title, params.ResponseDueDateTime, time.Now()); err != nil {
		c.Logger().InfoContext(c.Request().Context(), "invalid questionnaire", "error", err)
		return 0, usecaseHTTPError(err)
	}
	params.Target = uniqueUsersAndGroups(params.Target)
	params.Admin = uniqueUsersAndGroups(params.Admin)

	questions, err := newQuestionSpecsFromAPI(params.Questions)
	if err != nil {
		return 0, err
	}
	targets, err := s.rollOutTargets(c, params.Target)
	if err != nil {
		return 0, err
	}
	admins, err := s.rollOutAdministrators(c, params.Admin)
	if err != nil {
		return 0, err
	}
	var names publicationMessages
	if params.IsPublished {
		if names, err = s.groupNames(c.Request().Context(), targets.Groups, admins.Groups); err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get group names", "error", err)
			return 0, echo.NewHTTPError(http.StatusInternalServerError, "failed to get group names")
		}
	}

	due := nullTimeFrom(params.ResponseDueDateTime)
	questionnaireID := 0
	err = s.writeWithReminder(c.Request().Context(), &questionnaireID, params.IsPublished, params.ResponseDueDateTime, func(ctx context.Context) error {
		if err := idem.reserve(ctx); err != nil {
			return err
		}
		var err error
		questionnaireID, err = s.questionnaires.InsertQuestionnaire(ctx, params.Title, params.Description, due, convertResponseViewableBy(params.ResponseViewableBy), params.IsPublished, params.IsAnonymous, params.IsDuplicateAnswerAllowed)
		if err != nil {
			return err
		}
		if err := idem.complete(ctx, questionnaireID); err != nil {
			return err
		}
		if err := s.members.insertTargets(ctx, questionnaireID, targets); err != nil {
			return err
		}
		if err := s.members.insertAdministrators(ctx, questionnaireID, admins); err != nil {
			return err
		}
		for i, spec := range questions {
			if _, err := s.questions.insert(ctx, questionnaireID, i+1, spec); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		// 一意制約違反 (ErrDuplicatedIdempotencyKey) は呼び出し元で作成済みのアンケートに読み替えるため、そのまま返す
		return 0, err
	}

	if params.IsPublished {
		s.postMessages(c, questionnaireID, names.build(questionnaireID, params.Title, params.Description, due, targets, admins))
	}
	return questionnaireID, nil
}

func (s *QuestionnaireCommand) EditQuestionnaire(c *echo.Context, questionnaireID int, params openapi.EditQuestionnaireJSONRequestBody) error {
	reqCtx := c.Request().Context()
	before, err := s.questionnaires.GetQuestionnaireInfo(reqCtx, questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to get questionnaire info before edit", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire info before edit")
	}
	targets, admins := before.Targets, before.Administrators

	// 仕様どおり匿名設定変更 (405) より先に管理者指定の妥当性 (400) を検証する
	if params.Admin != nil {
		if admins, err = s.rollOutAdministrators(c, uniqueUsersAndGroups(*params.Admin)); err != nil {
			return err
		}
	}

	isAnonymous, err := s.questionnaires.GetResponseIsAnonymousByQuestionnaireID(reqCtx, questionnaireID)
	if err != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to get anonymous info", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get anonymous info")
	}
	if err := usecase.CheckAnonymityChange(isAnonymous, params.IsAnonymous); err != nil {
		return usecaseHTTPError(err)
	}
	if err := usecase.ValidateQuestionnaireFields(params.Title, params.ResponseDueDateTime, time.Now()); err != nil {
		c.Logger().InfoContext(c.Request().Context(), "invalid questionnaire", "error", err)
		return usecaseHTTPError(err)
	}
	questions, err := editQuestionSpecsFromAPI(params.Questions)
	if err != nil {
		return err
	}
	if params.Target != nil {
		if targets, err = s.rollOutTargets(c, uniqueUsersAndGroups(*params.Target)); err != nil {
			return err
		}
	}

	var names publicationMessages
	namesResolved := false
	if domain.ShouldNotifyPublished(before.Questionnaire.IsPublished, params.IsPublished) {
		if names, err = s.groupNames(reqCtx, targets.Groups, admins.Groups); err != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to get group names", "error", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get group names")
		}
		namesResolved = true
	}

	due := nullTimeFrom(params.ResponseDueDateTime)
	var shouldNotifyPublish bool
	err = s.writeWithReminder(reqCtx, &questionnaireID, params.IsPublished, params.ResponseDueDateTime, func(ctx context.Context) error {
		locked, err := s.questionnaires.LockQuestionnaireForUpdate(ctx, questionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
			}
			return err
		}
		if err := usecase.CheckAnonymityChange(locked.IsAnonymous, params.IsAnonymous); err != nil {
			return usecaseHTTPError(err)
		}

		err = s.questionnaires.UpdateQuestionnaire(ctx, params.Title, params.Description, due, convertResponseViewableBy(params.ResponseViewableBy), questionnaireID, params.IsPublished, params.IsAnonymous, params.IsDuplicateAnswerAllowed)
		if err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
			return err
		}
		if params.Target != nil {
			if err := s.members.deleteTargets(ctx, questionnaireID); err != nil {
				return err
			}
			if err := s.members.insertTargets(ctx, questionnaireID, targets); err != nil {
				return err
			}
		}
		if params.Admin != nil {
			if err := s.members.deleteAdministrators(ctx, questionnaireID); err != nil {
				return err
			}
			if err := s.members.insertAdministrators(ctx, questionnaireID, admins); err != nil {
				return err
			}
		}
		if err := s.replaceQuestions(ctx, questionnaireID, questions); err != nil {
			return err
		}
		shouldNotifyPublish = domain.ShouldNotifyPublished(locked.IsPublished, params.IsPublished)
		return nil
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to update a questionnaire", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update a questionnaire")
	}

	if shouldNotifyPublish {
		// 読み込み時には未公開だったが、ロック後に公開へ変わったときはここで初めてグループ名を引く
		// 名前を引けなかったグループは宛先から外して通知する
		if !namesResolved {
			if names.targetGroupNames, err = uuid2GroupNames(reqCtx, s.traqClient, targets.Groups); err != nil {
				c.Logger().ErrorContext(c.Request().Context(), "failed to get target group names", "error", err)
			}
			if names.adminGroupNames, err = uuid2GroupNames(reqCtx, s.traqClient, admins.Groups); err != nil {
				c.Logger().ErrorContext(c.Request().Context(), "failed to get admin group names", "error", err)
			}
		}
		s.postMessages(c, questionnaireID, names.build(questionnaireID, params.Title, params.Description, due, targets, admins))
	}
	return nil
}

// replaceQuestions ID のある設問は書き換え、ない設問は追加し、送られなかった設問を消す
func (s *QuestionnaireCommand) replaceQuestions(ctx context.Context, questionnaireID int, questions []usecase.QuestionSpec) error {
	var existingIDs []int
	for _, q := range questions {
		if q.ID != nil {
			existingIDs = append(existingIDs, *q.ID)
		}
	}
	preserved, err := s.questions.preservedRegexes(ctx, existingIDs)
	if err != nil {
		return err
	}

	kept := make([]int, 0, len(questions))
	for i, spec := range questions {
		if spec.ID == nil {
			questionID, err := s.questions.insert(ctx, questionnaireID, i+1, spec)
			if err != nil {
				return err
			}
			kept = append(kept, questionID)
			continue
		}
		kept = append(kept, *spec.ID)
		if err := s.questions.update(ctx, questionnaireID, i+1, spec, preserved[*spec.ID]); err != nil {
			return err
		}
	}

	stored, err := s.questions.questions.GetQuestions(ctx, questionnaireID)
	if err != nil {
		return err
	}
	storedIDs := make([]int, len(stored))
	for i, q := range stored {
		storedIDs[i] = q.ID
	}
	for _, id := range usecase.QuestionsToDelete(storedIDs, kept) {
		if err := s.questions.questions.DeleteQuestion(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *QuestionnaireCommand) DeleteQuestionnaire(c *echo.Context, questionnaireID int) error {
	err := s.writeWithReminder(c.Request().Context(), &questionnaireID, false, nil, func(ctx context.Context) error {
		if err := s.questionnaires.DeleteQuestionnaire(ctx, questionnaireID); err != nil {
			return err
		}
		if err := s.members.deleteAll(ctx, questionnaireID); err != nil {
			return err
		}
		if err := s.questions.deleteAll(ctx, questionnaireID); err != nil {
			return err
		}
		return s.responses.deleteAll(ctx, questionnaireID)
	})
	if err != nil {
		var httpError *echo.HTTPError
		if errors.As(err, &httpError) {
			return httpError
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to delete questionnaire", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete a questionnaire")
	}
	return nil
}

func (s *QuestionnaireCommand) CloseQuestionnaire(c *echo.Context, questionnaireID int) error {
	now := null.TimeFrom(time.Now())
	err := s.writeWithReminder(c.Request().Context(), &questionnaireID, false, nil, func(ctx context.Context) error {
		return s.questionnaires.UpdateQuestionnaireLimit(ctx, questionnaireID, now)
	})
	if err != nil {
		if errors.Is(err, model.ErrNoRecordUpdated) {
			return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().ErrorContext(c.Request().Context(), "failed to close questionnaire", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to close questionnaire")
	}
	return nil
}
