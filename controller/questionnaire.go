package controller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/domain"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq"
	"gopkg.in/guregu/null.v4"
)

// Questionnaire Questionnaireの構造体
type Questionnaire struct {
	model.IQuestionnaire
	model.ITarget
	model.ITargetGroup
	model.ITargetUser
	model.IAdministrator
	model.IAdministratorGroup
	model.IAdministratorUser
	model.IQuestion
	model.IOption
	model.IScaleLabel
	model.IValidation
	model.ITransaction
	model.IRespondent
	traq.IWebhook
	TraqClient *traq.APIClient
	*Response
	*Reminder
	reminderTargets reminderTargetRepository
	idempotencyKeys idempotencyKeyRepository
}

// reminderTargetRepository is the subset of model.ReminderTarget the controller
// uses; it is injected so that failure paths can be tested.
type reminderTargetRepository interface {
	GetReminderTarget(ctx context.Context, questionnaireID int, userID string) (*model.ReminderTargets, error)
	UpsertReminderTarget(ctx context.Context, questionnaireID int, userID string, isCanceled bool) error
	DeleteReminderTargets(ctx context.Context, questionnaireID int) error
}

// reminderTargetRepo falls back to the DB-backed repository so that
// Questionnaire values built as struct literals keep working.
func (q *Questionnaire) reminderTargetRepo() reminderTargetRepository {
	if q.reminderTargets == nil {
		return model.NewReminderTarget()
	}
	return q.reminderTargets
}

// targetRepo NewQuestionnaire を通さずに作られた値 (ハンドラのテストなど) でも対象者を DB から読めるようにする
func (q *Questionnaire) targetRepo() model.ITarget {
	if q.ITarget == nil {
		return model.NewTarget()
	}
	return q.ITarget
}

func NewQuestionnaire(
	questionnaire model.IQuestionnaire,
	target model.ITarget,
	targetGroup model.ITargetGroup,
	targetUser model.ITargetUser,
	administrator model.IAdministrator,
	administratorGroup model.IAdministratorGroup,
	administratorUser model.IAdministratorUser,
	question model.IQuestion,
	option model.IOption,
	scaleLabel model.IScaleLabel,
	validation model.IValidation,
	transaction model.ITransaction,
	respondent model.IRespondent,
	webhook traq.IWebhook,
	traqClient *traq.APIClient,
	response *Response,
	reminder *Reminder,
) *Questionnaire {
	return &Questionnaire{
		IQuestionnaire:      questionnaire,
		ITarget:             target,
		ITargetGroup:        targetGroup,
		ITargetUser:         targetUser,
		IAdministrator:      administrator,
		IAdministratorGroup: administratorGroup,
		IAdministratorUser:  administratorUser,
		IQuestion:           question,
		IOption:             option,
		IScaleLabel:         scaleLabel,
		IValidation:         validation,
		ITransaction:        transaction,
		IRespondent:         respondent,
		IWebhook:            webhook,
		TraqClient:          traqClient,
		Response:            response,
		Reminder:            reminder,
		reminderTargets:     model.NewReminderTarget(),
		idempotencyKeys:     model.NewIdempotencyKey(),
	}
}

const (
	MaxTitleLength = 1024
)

func maxLengthToNullInt(maxLength *int) null.Int {
	if maxLength == nil {
		return null.NewInt(0, false)
	}
	return null.NewInt(int64(*maxLength), true)
}

func validateMaxLength(maxLength *int) error {
	if maxLength != nil && (*maxLength <= 0 || *maxLength > math.MaxInt32) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid max_length")
	}
	return nil
}

func formatNumberBound(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}

func (q *Questionnaire) GetQuestionnaires(ctx echo.Context, userID string, params openapi.GetQuestionnairesParams) (openapi.QuestionnaireList, error) {
	res := openapi.QuestionnaireList{
		Questionnaires: []openapi.QuestionnaireSummary{},
	}
	var sort string
	if params.Sort == nil {
		sort = ""
	} else {
		sort = string(*params.Sort)
	}
	var search string
	if params.Search == nil {
		search = ""
	} else {
		search = string(*params.Search)
	}
	var pageNum int
	if params.Page == nil {
		pageNum = 1
	} else {
		pageNum = int(*params.Page)
	}
	if pageNum < 1 {
		pageNum = 1
	}

	var onlyTargetingMe, onlyAdministratedByMe, notOverDue bool
	if params.OnlyTargetingMe == nil {
		onlyTargetingMe = false
	} else {
		onlyTargetingMe = *params.OnlyTargetingMe
	}
	if params.OnlyAdministratedByMe == nil {
		onlyAdministratedByMe = false
	} else {
		onlyAdministratedByMe = *params.OnlyAdministratedByMe
	}
	if params.NotOverDue == nil {
		notOverDue = false
	} else {
		notOverDue = *params.NotOverDue
	}

	var hasMyResponse, hasMyDraft, isDraft *bool
	hasMyResponse = params.HasMyResponse
	hasMyDraft = params.HasMyDraft
	isDraft = params.IsDraft
	// When fetching draft (unpublished) questionnaires, restrict to ones the user administrates
	if isDraft != nil && *isDraft {
		onlyAdministratedByMe = true
	}

	if !onlyAdministratedByMe && isDraft == nil {
		// When not specifically fetching drafts and onlyAdministratedByMe is false, exclude them from the list
		v := false
		isDraft = &v
	}

	countOnly := params.CountOnly != nil && *params.CountOnly

	questionnaireList, totalRecords, pageMax, err := q.IQuestionnaire.GetQuestionnaires(ctx.Request().Context(), userID, sort, search, pageNum, onlyTargetingMe, onlyAdministratedByMe, notOverDue, hasMyResponse, hasMyDraft, isDraft, countOnly)
	if err != nil {
		return res, err
	}
	res.PageMax = pageMax
	res.TotalRecords = totalRecords
	if countOnly || len(questionnaireList) == 0 {
		return res, nil
	}

	questionnaireIDs := make([]int, 0, len(questionnaireList))
	for _, questionnaire := range questionnaireList {
		questionnaireIDs = append(questionnaireIDs, questionnaire.ID)
	}

	notAllResponded, err := q.IRespondent.GetNotAllRespondedQuestionnaireIDs(ctx.Request().Context(), questionnaireIDs)
	if err != nil {
		return res, err
	}
	myRespondents, err := q.GetRespondentInfos(ctx.Request().Context(), userID, questionnaireIDs...)
	if err != nil {
		return res, err
	}

	myRespondentsByQuestionnaireID := make(map[int][]model.RespondentInfo, len(questionnaireList))
	for _, respondent := range myRespondents {
		myRespondentsByQuestionnaireID[respondent.QuestionnaireID] = append(myRespondentsByQuestionnaireID[respondent.QuestionnaireID], respondent)
	}

	for _, questionnaire := range questionnaireList {
		allRespondend := !notAllResponded[questionnaire.ID]
		hasMyDraftForQuestionnaire := false
		hasMyResponseForQuestionnaire := false
		respondendDateTimeByMe := null.Time{}

		for _, respondent := range myRespondentsByQuestionnaireID[questionnaire.ID] {
			if !respondent.SubmittedAt.Valid {
				hasMyDraftForQuestionnaire = true
				continue
			}
			if !respondendDateTimeByMe.Valid {
				respondendDateTimeByMe = respondent.SubmittedAt
			}
			hasMyResponseForQuestionnaire = true
		}

		res.Questionnaires = append(res.Questionnaires, *questionnaireInfo2questionnaireSummary(questionnaire, allRespondend, hasMyDraftForQuestionnaire, hasMyResponseForQuestionnaire, respondendDateTimeByMe))
	}
	return res, nil
}

type questionSettingsInput interface {
	MarshalJSON() ([]byte, error)
	AsQuestionSettingsSingleChoice() (openapi.QuestionSettingsSingleChoice, error)
	AsQuestionSettingsMultipleChoice() (openapi.QuestionSettingsMultipleChoice, error)
	AsQuestionSettingsScale() (openapi.QuestionSettingsScale, error)
	AsQuestionSettingsText() (openapi.QuestionSettingsText, error)
	AsQuestionSettingsTextLong() (openapi.QuestionSettingsTextLong, error)
	AsQuestionSettingsNumber() (openapi.QuestionSettingsNumber, error)
}

type parsedQuestion struct {
	questionID   *int
	title        string
	description  string
	isRequired   bool
	questionType string
	options      []string
	scaleLabel   *model.ScaleLabels
	validation   *model.Validations
}

func parseQuestionInput(c echo.Context, questionID *int, title, description string, isRequired bool, input questionSettingsInput, validator model.IValidation) (parsedQuestion, error) {
	b, err := input.MarshalJSON()
	if err != nil {
		c.Logger().Errorf("failed to marshal question: %+v", err)
		return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to parse question")
	}
	var questionParsed map[string]interface{}
	if err := json.Unmarshal(b, &questionParsed); err != nil {
		c.Logger().Errorf("failed to unmarshal question: %+v", err)
		return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to parse question")
	}
	questionTypeRaw, ok := questionParsed["question_type"]
	if !ok {
		c.Logger().Errorf("question type is required")
		return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "question type is required")
	}
	rawType, ok := questionTypeRaw.(string)
	if !ok {
		c.Logger().Errorf("question type must be string")
		return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "question type must be string")
	}

	pq := parsedQuestion{
		questionID:  questionID,
		title:       title,
		description: description,
		isRequired:  isRequired,
	}

	switch rawType {
	case "Text":
		pq.questionType = "Text"
		s, err := input.AsQuestionSettingsText()
		if err != nil {
			c.Logger().Errorf("failed to get question settings: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
		}
		if err := validateMaxLength(s.MaxLength); err != nil {
			c.Logger().Errorf("invalid max_length: %v", *s.MaxLength)
			return parsedQuestion{}, err
		}
		pq.validation = &model.Validations{MaxLength: maxLengthToNullInt(s.MaxLength)}
	case "TextLong":
		pq.questionType = "TextArea"
		s, err := input.AsQuestionSettingsTextLong()
		if err != nil {
			c.Logger().Errorf("failed to get question settings: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
		}
		if err := validateMaxLength(s.MaxLength); err != nil {
			c.Logger().Errorf("invalid max_length: %v", *s.MaxLength)
			return parsedQuestion{}, err
		}
		pq.validation = &model.Validations{MaxLength: maxLengthToNullInt(s.MaxLength)}
	case "Number":
		pq.questionType = "Number"
		s, err := input.AsQuestionSettingsNumber()
		if err != nil {
			c.Logger().Errorf("failed to get question settings: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
		}
		minValueStr := formatNumberBound(s.MinValue)
		maxValueStr := formatNumberBound(s.MaxValue)
		if err := validator.CheckNumberValid(minValueStr, maxValueStr); err != nil {
			c.Logger().Errorf("invalid number: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "invalid number")
		}
		pq.validation = &model.Validations{
			MinBound: minValueStr,
			MaxBound: maxValueStr,
		}
	case "SingleChoice":
		pq.questionType = "MultipleChoice"
		s, err := input.AsQuestionSettingsSingleChoice()
		if err != nil {
			c.Logger().Errorf("failed to get question settings: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
		}
		pq.options = s.Options
	case "MultipleChoice":
		pq.questionType = "Checkbox"
		s, err := input.AsQuestionSettingsMultipleChoice()
		if err != nil {
			c.Logger().Errorf("failed to get question settings: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
		}
		pq.options = s.Options
	case "Scale":
		pq.questionType = "LinearScale"
		s, err := input.AsQuestionSettingsScale()
		if err != nil {
			c.Logger().Errorf("failed to get question settings: %+v", err)
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "failed to get question settings")
		}
		if s.MaxValue < s.MinValue {
			c.Logger().Errorf("invalid scale")
			return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "invalid scale")
		}
		minLabel := ""
		maxLabel := ""
		if s.MinLabel != nil {
			minLabel = *s.MinLabel
		}
		if s.MaxLabel != nil {
			maxLabel = *s.MaxLabel
		}
		pq.scaleLabel = &model.ScaleLabels{
			ScaleLabelLeft:  minLabel,
			ScaleLabelRight: maxLabel,
			ScaleMax:        s.MaxValue,
			ScaleMin:        s.MinValue,
		}
	default:
		c.Logger().Errorf("invalid question type")
		return parsedQuestion{}, echo.NewHTTPError(http.StatusBadRequest, "invalid question type")
	}

	return pq, nil
}

func parseNewQuestions(c echo.Context, questions []openapi.NewQuestion, validator model.IValidation) ([]parsedQuestion, error) {
	parsed := make([]parsedQuestion, 0, len(questions))
	for _, question := range questions {
		pq, err := parseQuestionInput(c, nil, question.Title, question.Description, question.IsRequired, question, validator)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, pq)
	}
	return parsed, nil
}

func parseEditQuestions(c echo.Context, questions []openapi.Question, validator model.IValidation) ([]parsedQuestion, error) {
	parsed := make([]parsedQuestion, 0, len(questions))
	for _, question := range questions {
		pq, err := parseQuestionInput(c, question.QuestionId, question.Title, question.Description, question.IsRequired, question, validator)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, pq)
	}
	return parsed, nil
}

func (q *Questionnaire) insertParsedQuestionSettings(ctx context.Context, c echo.Context, questionID int, pq parsedQuestion) error {
	switch pq.questionType {
	case "MultipleChoice", "Checkbox":
		for i, v := range pq.options {
			if err := q.IOption.InsertOption(ctx, questionID, i+1, v); err != nil {
				c.Logger().Errorf("failed to insert option: %+v", err)
				return errors.New("failed to insert option")
			}
		}
	case "LinearScale":
		if pq.scaleLabel != nil {
			if err := q.IScaleLabel.InsertScaleLabel(ctx, questionID, *pq.scaleLabel); err != nil {
				c.Logger().Errorf("failed to insert scale label: %+v", err)
				return errors.New("failed to insert scale label")
			}
		}
	case "Text", "TextArea", "Number":
		if pq.validation != nil {
			if err := q.IValidation.InsertValidation(ctx, questionID, *pq.validation); err != nil {
				c.Logger().Errorf("failed to insert validation: %+v", err)
				return errors.New("failed to insert validation")
			}
		}
	}
	return nil
}

func (q *Questionnaire) updateParsedQuestionSettings(ctx context.Context, c echo.Context, questionID int, pq parsedQuestion, preservedRegex string) error {
	switch pq.questionType {
	case "MultipleChoice", "Checkbox":
		if err := q.IOption.UpdateOptions(ctx, pq.options, questionID); err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
			c.Logger().Errorf("failed to update options: %+v", err)
			return errors.New("failed to update options")
		}
	case "LinearScale":
		if pq.scaleLabel != nil {
			if err := q.IScaleLabel.UpdateScaleLabel(ctx, questionID, *pq.scaleLabel); err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
				c.Logger().Errorf("failed to update scale label: %+v", err)
				return errors.New("failed to update scale label")
			}
		}
	case "Text", "TextArea", "Number":
		if pq.validation != nil {
			validation := *pq.validation
			validation.RegexPattern = preservedRegex
			if err := q.IValidation.UpdateValidation(ctx, questionID, validation); err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
				c.Logger().Errorf("failed to update validation: %+v", err)
				return errors.New("failed to update validation")
			}
		}
	}
	return nil
}

func isRequiredResponseFilled(questionType, data string) bool {
	switch questionType {
	case "Text", "TextArea":
		return strings.TrimSpace(data) != ""
	default:
		return data != ""
	}
}

// writeWithReminder はDBのコミット成功後にだけ通知予約を差し替える。
// 同じアンケートへの書き込みはDBの行ロックで直列化される。行ロックを
// 解放する直前から予約反映までの順序も維持し、古い期限での上書きを防ぐ。
// 作成時は write 内で初めてIDが決まる。
func (q *Questionnaire) writeWithReminder(ctx context.Context, id *int, published bool, limit *time.Time, write func(context.Context) error) error {
	var unlock func()
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	err := q.ITransaction.Do(ctx, nil, func(tx context.Context) error {
		if err := write(tx); err != nil {
			return err
		}
		lock := &q.commitLocks[uint(*id)%uint(len(q.commitLocks))]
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
	q.replaceSchedule(*id, limit)
	return nil
}

// PostQuestionnaire Idempotency-Key なしでアンケートを作成する
func (q *Questionnaire) PostQuestionnaire(c echo.Context, params openapi.PostQuestionnaireJSONRequestBody) (openapi.QuestionnaireDetail, error) {
	return q.PostQuestionnaireWithIdempotencyKey(c, params, "", "")
}

// PostQuestionnaireWithIdempotencyKey アンケートを作成する。idempotencyKey が空でなければ、
// userID が同じキーで同じ内容をすでに送っていた場合は作成せずにそのアンケートを返す。
// 作成のコミット後に読み出しが失敗しても、同じキーで再送すれば重複せずに取得できる。
func (q *Questionnaire) PostQuestionnaireWithIdempotencyKey(c echo.Context, params openapi.PostQuestionnaireJSONRequestBody, userID string, idempotencyKey string) (openapi.QuestionnaireDetail, error) {
	idem, err := newIdempotentCreation(q.idempotencyKeys, userID, idempotencyScopePostQuestionnaire, idempotencyKey, params)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	questionnaireID, err := idem.run(c.Request().Context(), func() (int, error) {
		return q.createQuestionnaire(c, params, idem)
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return openapi.QuestionnaireDetail{}, httpErr
		}
		c.Logger().Errorf("failed to create a questionnaire: %+v", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to create a questionnaire")
	}

	questionnaireInfo, targets, targetUsers, targetGroups, admins, adminUsers, adminGroups, respondents, err := q.GetQuestionnaireInfo(c.Request().Context(), questionnaireID)
	if errors.Is(err, model.ErrRecordNotFound) {
		// 同じキーでの再送時に、作成済みのアンケートがすでに削除されていた
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
	}
	if err != nil {
		c.Logger().Errorf("failed to get questionnaire info: %+v", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire info")
	}

	questionnaireDetail, err := questionnaire2QuestionnaireDetail(c.Request().Context(), *questionnaireInfo, admins, adminUsers, adminGroups, targets, targetUsers, targetGroups, respondents)
	if err != nil {
		c.Logger().Errorf("failed to convert questionnaire to questionnaire detail: %+v", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to convert questionnaire to questionnaire detail")
	}
	return questionnaireDetail, nil
}

// createQuestionnaire アンケートを作成してコミットし、公開時は通知を送って、作成したIDを返す
func (q *Questionnaire) createQuestionnaire(c echo.Context, params openapi.PostQuestionnaireJSONRequestBody, idem *idempotentCreation) (int, error) {
	responseDueDateTime := null.Time{}
	if params.ResponseDueDateTime != nil {
		responseDueDateTime.Valid = true
		responseDueDateTime.Time = *params.ResponseDueDateTime
	}
	if responseDueDateTime.Valid && responseDueDateTime.Time.Before(time.Now()) {
		c.Logger().Infof("invalid resTimeLimit: %+v", responseDueDateTime)
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid resTimeLimit")
	}

	questionnaireID := 0
	var err error

	if len(params.Title) == 0 || len(params.Title) > MaxTitleLength {
		c.Logger().Infof("invalid title: %+v", params.Title)
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid title")
	}

	params.Target = uniqueUsersAndGroups(params.Target)
	params.Admin = uniqueUsersAndGroups(params.Admin)

	parsedQuestions, err := parseNewQuestions(c, params.Questions, q.IValidation)
	if err != nil {
		return 0, err
	}

	reqCtx := c.Request().Context()
	allTargetUsers, err := rollOutUsersAndGroups(reqCtx, q.TraqClient, params.Target.Users, params.Target.Groups)
	if err != nil {
		c.Logger().Errorf("failed to roll out users and groups: %+v", err)
		return 0, echo.NewHTTPError(http.StatusInternalServerError, "failed to roll out users and groups")
	}
	allAdminUsers, err := rollOutUsersAndGroups(traq.WithBypassCache(reqCtx), q.TraqClient, params.Admin.Users, params.Admin.Groups)
	if err != nil {
		c.Logger().Errorf("failed to roll out administrators: %+v", err)
		return 0, echo.NewHTTPError(http.StatusInternalServerError, "failed to roll out administrators")
	}
	if len(allAdminUsers) == 0 {
		c.Logger().Errorf("no administrators")
		return 0, echo.NewHTTPError(http.StatusBadRequest, "no administrators")
	}
	if decision := domain.ValidateAdministrators(allAdminUsers); decision != domain.DecisionAllowed {
		c.Logger().Errorf("invalid administrators: %v", allAdminUsers)
		return 0, echo.NewHTTPError(decision.HTTPStatus(), "invalid administrator: traP cannot be an administrator")
	}
	var targetGroupNames, adminGroupNames []string
	if params.IsPublished {
		targetGroupNames, err = uuid2GroupNames(reqCtx, q.TraqClient, params.Target.Groups)
		if err != nil {
			c.Logger().Errorf("failed to get group names: %+v", err)
			return 0, echo.NewHTTPError(http.StatusInternalServerError, "failed to get group names")
		}
		adminGroupNames, err = uuid2GroupNames(reqCtx, q.TraqClient, params.Admin.Groups)
		if err != nil {
			c.Logger().Errorf("failed to get group names: %+v", err)
			return 0, echo.NewHTTPError(http.StatusInternalServerError, "failed to get group names")
		}
	}

	var notificationMessages []string
	err = q.writeWithReminder(c.Request().Context(), &questionnaireID, params.IsPublished, params.ResponseDueDateTime, func(ctx context.Context) error {
		if err := idem.reserve(ctx); err != nil {
			return err
		}
		questionnaireID, err = q.InsertQuestionnaire(ctx, params.Title, params.Description, responseDueDateTime, convertResponseViewableBy(params.ResponseViewableBy), params.IsPublished, params.IsAnonymous, params.IsDuplicateAnswerAllowed)
		if err != nil {
			c.Logger().Errorf("failed to insert questionnaire: %+v", err)
			return err
		}
		if err := idem.complete(ctx, questionnaireID); err != nil {
			c.Logger().Errorf("failed to record idempotency key: %+v", err)
			return err
		}
		err = q.InsertTargets(ctx, questionnaireID, allTargetUsers)
		if err != nil {
			c.Logger().Errorf("failed to insert targets: %+v", err)
			return err
		}
		err = q.InsertTargetUsers(ctx, questionnaireID, params.Target.Users)
		if err != nil {
			c.Logger().Errorf("failed to insert target groups: %+v", err)
			return err
		}
		err = q.InsertTargetGroups(ctx, questionnaireID, params.Target.Groups)
		if err != nil {
			c.Logger().Errorf("failed to insert target groups: %+v", err)
			return err
		}
		err = q.InsertAdministrators(ctx, questionnaireID, allAdminUsers)
		if err != nil {
			c.Logger().Errorf("failed to insert administrators: %+v", err)
			return err
		}
		err = q.InsertAdministratorUsers(ctx, questionnaireID, params.Admin.Users)
		if err != nil {
			c.Logger().Errorf("failed to insert administrator users: %+v", err)
			return err
		}
		err = q.InsertAdministratorGroups(ctx, questionnaireID, params.Admin.Groups)
		if err != nil {
			c.Logger().Errorf("failed to insert administrator groups: %+v", err)
			return err
		}
		for questionNum, pq := range parsedQuestions {
			questionID, err := q.InsertQuestion(ctx, questionnaireID, 1, questionNum+1, pq.questionType, pq.title, pq.description, pq.isRequired)
			if err != nil {
				c.Logger().Errorf("failed to insert question: %+v", err)
				return err
			}
			if err := q.insertParsedQuestionSettings(ctx, c, questionID, pq); err != nil {
				return err
			}
		}

		if params.IsPublished {
			notificationMessages = createQuestionnaireMessage(
				questionnaireID,
				params.Title,
				params.Description,
				slices.Concat(allAdminUsers, adminGroupNames),
				responseDueDateTime,
				slices.Concat(allTargetUsers, targetGroupNames),
			)
		}

		return nil
	})
	if err != nil {
		// 一意制約違反 (ErrDuplicatedIdempotencyKey) は呼び出し元で作成済みのアンケートに読み替えるため、そのまま返す
		return 0, err
	}

	// Send traQ notifications after the DB transaction commits.
	// Failures are only logged; the questionnaire creation itself is treated as successful.
	for _, message := range notificationMessages {
		if err := q.PostMessage(message); err != nil {
			c.Logger().Errorf("failed to post questionnaire creation message (questionnaireID: %d): %+v", questionnaireID, err)
		}
	}

	return questionnaireID, nil
}

func (q *Questionnaire) GetQuestionnaire(ctx echo.Context, questionnaireID int) (openapi.QuestionnaireDetail, error) {
	questionnaireInfo, targets, targetUsers, targetGroups, admins, adminUsers, adminGroups, respondents, err := q.GetQuestionnaireInfo(ctx.Request().Context(), questionnaireID)
	if err != nil {
		return openapi.QuestionnaireDetail{}, err
	}
	questionnaireDetail, err := questionnaire2QuestionnaireDetail(ctx.Request().Context(), *questionnaireInfo, admins, adminUsers, adminGroups, targets, targetUsers, targetGroups, respondents)
	if err != nil {
		ctx.Logger().Errorf("failed to convert questionnaire to questionnaire detail: %+v", err)
		return openapi.QuestionnaireDetail{}, echo.NewHTTPError(http.StatusInternalServerError, "failed to convert questionnaire to questionnaire detail")
	}
	return questionnaireDetail, nil
}

func (q *Questionnaire) EditQuestionnaire(c echo.Context, questionnaireID int, params openapi.EditQuestionnaireJSONRequestBody) error {
	reqCtx := c.Request().Context()
	// 呼び出し元の値を書き換えないよう、重複を除いたコピーを指す
	if params.Admin != nil {
		admin := uniqueUsersAndGroups(*params.Admin)
		params.Admin = &admin
	}
	if params.Target != nil {
		target := uniqueUsersAndGroups(*params.Target)
		params.Target = &target
	}
	questionnaireBeforeEdit, targetsBeforeEdit, _, targetGroupsBeforeEdit, adminsBeforeEdit, _, adminGroupsBeforeEdit, _, err := q.GetQuestionnaireInfo(reqCtx, questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().Errorf("failed to get questionnaire info before edit: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get questionnaire info before edit")
	}

	allTargetUsers := targetsBeforeEdit
	targetGroupIDs := targetGroupsBeforeEdit
	allAdminUsers := adminsBeforeEdit
	adminGroupIDs := adminGroupsBeforeEdit

	// 仕様どおり匿名設定変更 (405) より先に管理者指定の妥当性 (400) を検証する
	if params.Admin != nil {
		allAdminUsers, err = rollOutUsersAndGroups(traq.WithBypassCache(reqCtx), q.TraqClient, params.Admin.Users, params.Admin.Groups)
		if err != nil {
			c.Logger().Errorf("failed to roll out administrators: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to roll out administrators")
		}
		if len(allAdminUsers) == 0 {
			c.Logger().Errorf("no administrators")
			return echo.NewHTTPError(http.StatusBadRequest, "no administrators")
		}
		if decision := domain.ValidateAdministrators(allAdminUsers); decision != domain.DecisionAllowed {
			c.Logger().Errorf("invalid administrators: %v", allAdminUsers)
			return echo.NewHTTPError(decision.HTTPStatus(), "invalid administrator: traP cannot be an administrator")
		}
		adminGroupIDs = params.Admin.Groups
	}

	// unable to change the questionnaire from anonymous to non-anonymous
	isAnonymous, err := q.GetResponseIsAnonymousByQuestionnaireID(reqCtx, questionnaireID)
	if err != nil {
		c.Logger().Errorf("failed to get anonymous info: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get anonymous info")
	}
	if decision := domain.AuthorizeAnonymityChange(isAnonymous, params.IsAnonymous); decision != domain.DecisionAllowed {
		c.Logger().Info("unable to change the questionnaire from anonymous to non-anonymous")
		return echo.NewHTTPError(decision.HTTPStatus(), "unable to change the questionnaire from anonymous to non-anonymous")
	}

	responseDueDateTime := null.Time{}
	if params.ResponseDueDateTime != nil {
		responseDueDateTime.Valid = true
		responseDueDateTime.Time = *params.ResponseDueDateTime
	}
	if responseDueDateTime.Valid && responseDueDateTime.Time.Before(time.Now()) {
		c.Logger().Infof("invalid resTimeLimit: %+v", responseDueDateTime)
		return echo.NewHTTPError(http.StatusBadRequest, "invalid resTimeLimit")
	}

	if len(params.Title) == 0 || len(params.Title) > MaxTitleLength {
		c.Logger().Infof("invalid title: %+v", params.Title)
		return echo.NewHTTPError(http.StatusBadRequest, "invalid title")
	}

	parsedQuestions, err := parseEditQuestions(c, params.Questions, q.IValidation)
	if err != nil {
		return err
	}

	if params.Target != nil {
		allTargetUsers, err = rollOutUsersAndGroups(reqCtx, q.TraqClient, params.Target.Users, params.Target.Groups)
		if err != nil {
			c.Logger().Errorf("failed to roll out users and groups: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to roll out users and groups")
		}
		targetGroupIDs = params.Target.Groups
	}

	var targetGroupNames, adminGroupNames []string
	var groupNamesResolved bool
	if !questionnaireBeforeEdit.IsPublished && params.IsPublished {
		targetGroupNames, err = uuid2GroupNames(reqCtx, q.TraqClient, targetGroupIDs)
		if err != nil {
			c.Logger().Errorf("failed to get target group names: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get target group names")
		}
		adminGroupNames, err = uuid2GroupNames(reqCtx, q.TraqClient, adminGroupIDs)
		if err != nil {
			c.Logger().Errorf("failed to get admin group names: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get admin group names")
		}
		groupNamesResolved = true
	}

	var shouldNotifyPublish bool
	err = q.writeWithReminder(c.Request().Context(), &questionnaireID, params.IsPublished, params.ResponseDueDateTime, func(ctx context.Context) error {
		lockedQuestionnaire, err := q.LockQuestionnaireForUpdate(ctx, questionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
			}
			c.Logger().Errorf("failed to lock questionnaire: %+v", err)
			return err
		}
		if decision := domain.AuthorizeAnonymityChange(lockedQuestionnaire.IsAnonymous, params.IsAnonymous); decision != domain.DecisionAllowed {
			c.Logger().Info("unable to change the questionnaire from anonymous to non-anonymous")
			return echo.NewHTTPError(decision.HTTPStatus(), "unable to change the questionnaire from anonymous to non-anonymous")
		}

		err = q.UpdateQuestionnaire(ctx, params.Title, params.Description, responseDueDateTime, convertResponseViewableBy(params.ResponseViewableBy), questionnaireID, params.IsPublished, params.IsAnonymous, params.IsDuplicateAnswerAllowed)
		if err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
			c.Logger().Errorf("failed to update questionnaire: %+v", err)
			return err
		}
		if params.Target != nil {
			err = q.DeleteTargets(ctx, questionnaireID)
			if err != nil {
				c.Logger().Errorf("failed to delete targets: %+v", err)
				return err
			}
			err = q.DeleteTargetUsers(ctx, questionnaireID)
			if err != nil {
				c.Logger().Errorf("failed to delete target users: %+v", err)
				return err
			}
			err = q.DeleteTargetGroups(ctx, questionnaireID)
			if err != nil {
				c.Logger().Errorf("failed to delete target groups: %+v", err)
				return err
			}
			err = q.InsertTargets(ctx, questionnaireID, allTargetUsers)
			if err != nil {
				c.Logger().Errorf("failed to insert targets: %+v", err)
				return err
			}
			err = q.InsertTargetUsers(ctx, questionnaireID, params.Target.Users)
			if err != nil {
				c.Logger().Errorf("failed to insert target users: %+v", err)
				return err
			}
			err = q.InsertTargetGroups(ctx, questionnaireID, params.Target.Groups)
			if err != nil {
				c.Logger().Errorf("failed to insert target groups: %+v", err)
				return err
			}
		}
		if params.Admin != nil {
			err = q.DeleteAdministrators(ctx, questionnaireID)
			if err != nil {
				c.Logger().Errorf("failed to delete administrators: %+v", err)
				return err
			}
			err = q.DeleteAdministratorUsers(ctx, questionnaireID)
			if err != nil {
				c.Logger().Errorf("failed to delete administrator users: %+v", err)
				return err
			}
			err = q.DeleteAdministratorGroups(ctx, questionnaireID)
			if err != nil {
				c.Logger().Errorf("failed to delete administrator groups: %+v", err)
				return err
			}
			err = q.InsertAdministrators(ctx, questionnaireID, allAdminUsers)
			if err != nil {
				c.Logger().Errorf("failed to insert administrators: %+v", err)
				return err
			}
			err = q.InsertAdministratorUsers(ctx, questionnaireID, params.Admin.Users)
			if err != nil {
				c.Logger().Errorf("failed to insert administrator users: %+v", err)
				return err
			}
			err = q.InsertAdministratorGroups(ctx, questionnaireID, params.Admin.Groups)
			if err != nil {
				c.Logger().Errorf("failed to insert administrator groups: %+v", err)
				return err
			}
		}

		existingQuestionIDs := make([]int, 0, len(params.Questions))
		for _, question := range params.Questions {
			if question.QuestionId != nil {
				existingQuestionIDs = append(existingQuestionIDs, *question.QuestionId)
			}
		}
		preservedRegexByQID := make(map[int]string, len(existingQuestionIDs))
		if len(existingQuestionIDs) > 0 {
			existingValidations, err := q.IValidation.GetValidations(ctx, existingQuestionIDs)
			if err != nil {
				c.Logger().Errorf("failed to get existing validations: %+v", err)
				return err
			}
			for _, v := range existingValidations {
				if v.RegexPattern == "" {
					continue
				}
				if _, isLegacy := model.ParseLegacyMaxLengthRegex(v.RegexPattern); !isLegacy {
					preservedRegexByQID[v.QuestionID] = v.RegexPattern
				}
			}
		}

		var ifQuestionExist = make(map[int]bool)
		for questionNum, pq := range parsedQuestions {
			if pq.questionID == nil {
				questionID, err := q.InsertQuestion(ctx, questionnaireID, 1, questionNum+1, pq.questionType, pq.title, pq.description, pq.isRequired)
				if err != nil {
					c.Logger().Errorf("failed to insert question: %+v", err)
					return err
				}
				ifQuestionExist[questionID] = true
				if err := q.insertParsedQuestionSettings(ctx, c, questionID, pq); err != nil {
					return err
				}
			} else {
				questionID := *pq.questionID
				ifQuestionExist[questionID] = true
				err = q.UpdateQuestion(ctx, questionnaireID, 1, questionNum+1, pq.questionType, pq.title, pq.description, pq.isRequired, questionID)
				if err != nil && !errors.Is(err, model.ErrNoRecordUpdated) {
					c.Logger().Errorf("failed to update question: %+v", err)
					return err
				}
				if err := q.updateParsedQuestionSettings(ctx, c, questionID, pq, preservedRegexByQID[questionID]); err != nil {
					return err
				}
			}
		}
		questions, err := q.IQuestion.GetQuestions(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to get questions: %+v", err)
			return err
		}
		for _, question := range questions {
			if !ifQuestionExist[question.ID] {
				err = q.DeleteQuestion(ctx, question.ID)
				if err != nil {
					c.Logger().Errorf("failed to delete question: %+v", err)
					return err
				}
			}
		}

		shouldNotifyPublish = domain.ShouldNotifyPublished(lockedQuestionnaire.IsPublished, params.IsPublished)

		return nil
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		c.Logger().Errorf("failed to update a questionnaire: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update a questionnaire")
	}

	if shouldNotifyPublish {
		if !groupNamesResolved {
			if names, err := uuid2GroupNames(reqCtx, q.TraqClient, targetGroupIDs); err != nil {
				c.Logger().Errorf("failed to get target group names: %+v", err)
			} else {
				targetGroupNames = names
			}
			if names, err := uuid2GroupNames(reqCtx, q.TraqClient, adminGroupIDs); err != nil {
				c.Logger().Errorf("failed to get admin group names: %+v", err)
			} else {
				adminGroupNames = names
			}
		}
		notificationMessages := createQuestionnaireMessage(
			questionnaireID,
			params.Title,
			params.Description,
			slices.Concat(allAdminUsers, adminGroupNames),
			responseDueDateTime,
			slices.Concat(allTargetUsers, targetGroupNames),
		)
		for _, message := range notificationMessages {
			if err := q.PostMessage(message); err != nil {
				c.Logger().Errorf("failed to post questionnaire publication message (questionnaireID: %d): %+v", questionnaireID, err)
			}
		}
	}

	return nil
}

func (q *Questionnaire) DeleteQuestionnaire(c echo.Context, questionnaireID int) error {
	err := q.writeWithReminder(c.Request().Context(), &questionnaireID, false, nil, func(ctx context.Context) error {
		err := q.IQuestionnaire.DeleteQuestionnaire(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete questionnaire: %+v", err)
			return err
		}

		err = q.DeleteTargets(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete targets: %+v", err)
			return err
		}

		err = q.DeleteTargetUsers(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete target users: %+v", err)
			return err
		}

		err = q.DeleteTargetGroups(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete target groups: %+v", err)
			return err
		}

		err = q.DeleteAdministrators(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete administrators: %+v", err)
			return err
		}

		err = q.DeleteAdministratorUsers(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete administrator users: %+v", err)
			return err
		}
		err = q.DeleteAdministratorGroups(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete administrator groups: %+v", err)
			return err
		}

		questions, err := q.GetQuestions(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to get questions: %+v", err)
			return err
		}
		for _, question := range questions {
			err = q.DeleteOptions(ctx, question.ID)
			if err != nil {
				c.Logger().Errorf("failed to delete options: %+v", err)
				return err
			}

			if question.Type == "LinearScale" {
				err = q.DeleteScaleLabel(ctx, question.ID)
				if err != nil {
					c.Logger().Errorf("failed to delete scale label: %+v", err)
					return err
				}
			}

			if question.Type == "Text" || question.Type == "TextArea" || question.Type == "Number" {
				err = q.DeleteValidation(ctx, question.ID)
				if err != nil {
					c.Logger().Errorf("failed to delete validation: %+v", err)
					return err
				}
			}

			err = q.DeleteQuestion(ctx, question.ID)
			if err != nil {
				c.Logger().Errorf("failed to delete question: %+v", err)
				return err
			}
		}

		responseIDs, err := q.IRespondent.DeleteRespondentsByQuestionnaireID(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete respondents: %+v", err)
			return err
		}
		if err = q.IResponse.DeleteResponsesByResponseIDs(ctx, responseIDs); err != nil {
			c.Logger().Errorf("failed to delete responses: %+v", err)
			return err
		}

		err = q.reminderTargetRepo().DeleteReminderTargets(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to delete reminder targets: %+v", err)
			return err
		}

		return nil
	})
	if err != nil {
		var httpError *echo.HTTPError
		if errors.As(err, &httpError) {
			return httpError
		}

		c.Logger().Errorf("failed to delete questionnaire: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete a questionnaire")
	}
	return nil
}

func (q *Questionnaire) CloseQuestionnaire(c echo.Context, questionnaireID int) error {
	now := null.TimeFrom(time.Now())
	err := q.writeWithReminder(c.Request().Context(), &questionnaireID, false, nil, func(ctx context.Context) error {
		err := q.UpdateQuestionnaireLimit(ctx, questionnaireID, now)
		if err != nil {
			c.Logger().Errorf("failed to update questionnaire limit: %+v", err)
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, model.ErrNoRecordUpdated) {
			return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().Errorf("failed to close questionnaire: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to close questionnaire")
	}
	return nil
}

func (q *Questionnaire) GetQuestionnaireMyRemindStatus(c echo.Context, questionnaireID int, userID string) (bool, error) {
	// 存在確認と対象者だけ分かればよいので、回答者一覧まで取る GetQuestionnaireInfo は使わない
	_, err := q.GetQuestionnaireIsPublished(c.Request().Context(), questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return false, echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().Errorf("failed to get questionnaire info: %+v", err)
		return false, echo.NewHTTPError(http.StatusInternalServerError, "failed to check remind status")
	}

	targets, err := q.targetRepo().GetTargets(c.Request().Context(), []int{questionnaireID})
	if err != nil {
		c.Logger().Errorf("failed to get targets: %+v", err)
		return false, echo.NewHTTPError(http.StatusInternalServerError, "failed to check remind status")
	}

	var overrides []model.ReminderTargets
	reminderTarget, err := q.reminderTargetRepo().GetReminderTarget(c.Request().Context(), questionnaireID, userID)
	if err == nil {
		overrides = []model.ReminderTargets{*reminderTarget}
	} else if !errors.Is(err, model.ErrRecordNotFound) {
		c.Logger().Errorf("failed to get reminder target status: %+v", err)
		return false, echo.NewHTTPError(http.StatusInternalServerError, "failed to check remind status")
	}

	targetUsers, enabledUsers, disabledUsers := classifyReminderOverrides(targets, overrides)
	return domain.IsRemindEnabledForUser(userID, targetUsers, enabledUsers, disabledUsers), nil
}

func (q *Questionnaire) EditQuestionnaireMyRemindStatus(c echo.Context, questionnaireID int, userID string, isRemindEnabled bool) error {
	// 存在確認だけできればよい
	_, err := q.GetQuestionnaireIsPublished(c.Request().Context(), questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "questionnaire not found")
		}
		c.Logger().Errorf("failed to get questionnaire info: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update remind status")
	}

	err = q.reminderTargetRepo().UpsertReminderTarget(c.Request().Context(), questionnaireID, userID, !isRemindEnabled)
	if err != nil {
		c.Logger().Errorf("failed to update remind status: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update remind status")
	}

	return nil
}

func parseQuestionnaireResponsesParams(params openapi.GetQuestionnaireResponsesParams) (string, bool, *bool) {
	var sort string
	if params.Sort != nil {
		sort = string(*params.Sort)
	}
	var onlyMyResponse bool
	if params.OnlyMyResponse != nil {
		onlyMyResponse = *params.OnlyMyResponse
	}
	if params.IsDraft != nil && *params.IsDraft {
		onlyMyResponse = true
	}
	isDraft := params.IsDraft
	if !onlyMyResponse && isDraft == nil {
		submittedOnly := false
		isDraft = &submittedOnly
	}
	return sort, onlyMyResponse, isDraft
}

func (q *Questionnaire) StreamQuestionnaireResponses(c echo.Context, questionnaireID int, params openapi.GetQuestionnaireResponsesParams, userID string, yield func(openapi.Response) error) error {
	sort, onlyMyResponse, isDraft := parseQuestionnaireResponsesParams(params)

	var streamYieldErr error
	err := q.IRespondent.StreamRespondentDetails(
		c.Request().Context(),
		questionnaireID,
		sort,
		onlyMyResponse,
		userID,
		isDraft,
		func(detail model.RespondentDetail, isAnonymous bool) error {
			traqID := detail.TraqID
			response, err := respondentDetail2ResponseWithMetadata(c, detail, &traqID, isAnonymous)
			if err != nil {
				c.Logger().Errorf("failed to convert respondent detail to response: %+v", err)
				streamYieldErr = echo.NewHTTPError(http.StatusInternalServerError, "failed to convert respondent detail to response")
				return streamYieldErr
			}
			if err := yield(response); err != nil {
				streamYieldErr = err
				return err
			}
			return nil
		},
	)
	if streamYieldErr != nil {
		return streamYieldErr
	}
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "respondent not found")
		}
		c.Logger().Errorf("failed to get respondent details: %+v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get respondent details")
	}

	return nil
}

func (q *Questionnaire) GetQuestionnaireResponses(c echo.Context, questionnaireID int, params openapi.GetQuestionnaireResponsesParams, userID string) (openapi.Responses, error) {
	res := []openapi.Response{}
	err := q.StreamQuestionnaireResponses(c, questionnaireID, params, userID, func(r openapi.Response) error {
		res = append(res, r)
		return nil
	})
	if err != nil {
		return []openapi.Response{}, err
	}

	return res, nil
}

// PostQuestionnaireResponse Idempotency-Key なしで回答を作成する
func (q *Questionnaire) PostQuestionnaireResponse(c echo.Context, questionnaireID int, params openapi.PostQuestionnaireResponseJSONRequestBody, userID string) (openapi.Response, error) {
	return q.PostQuestionnaireResponseWithIdempotencyKey(c, questionnaireID, params, userID, "")
}

// PostQuestionnaireResponseWithIdempotencyKey 回答を作成する。idempotencyKey が空でなければ、
// userID が同じキーで同じアンケートに同じ内容をすでに送っていた場合は作成せずにその回答を返す。
// 作成のコミット後に読み出しが失敗しても、同じキーで再送すれば重複せずに取得できる。
func (q *Questionnaire) PostQuestionnaireResponseWithIdempotencyKey(c echo.Context, questionnaireID int, params openapi.PostQuestionnaireResponseJSONRequestBody, userID string, idempotencyKey string) (openapi.Response, error) {
	request := struct {
		QuestionnaireID int                                              `json:"questionnaire_id"`
		Body            openapi.PostQuestionnaireResponseJSONRequestBody `json:"body"`
	}{questionnaireID, params}
	idem, err := newIdempotentCreation(q.idempotencyKeys, userID, idempotencyScopePostQuestionnaireResponse, idempotencyKey, request)
	if err != nil {
		return openapi.Response{}, err
	}
	responseID, err := idem.run(c.Request().Context(), func() (int, error) {
		return q.createQuestionnaireResponse(c, questionnaireID, params, userID, idem)
	})
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return openapi.Response{}, httpErr
		}
		c.Logger().Errorf("failed to insert response: %+v", err)
		return openapi.Response{}, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to insert response: %w", err))
	}

	// GetResponse は見つからなければ 404 (同じキーでの再送時に回答が削除済み) 、その他は 500 の HTTPError を返す
	return q.GetResponse(c, responseID)
}

// createQuestionnaireResponse 回答を作成してコミットし、作成した回答IDを返す
func (q *Questionnaire) createQuestionnaireResponse(c echo.Context, questionnaireID int, params openapi.PostQuestionnaireResponseJSONRequestBody, userID string, idem *idempotentCreation) (int, error) {
	privInfo, err := q.GetResponseReadPrivilegeInfoByQuestionnaireID(c.Request().Context(), userID, questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().Info("questionnaire not found")
			return 0, echo.NewHTTPError(http.StatusNotFound, err)
		}
		c.Logger().Errorf("failed to get questionnaire info: %+v", err)
		return 0, echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	if decision := domain.AuthorizeResponseCreate(
		domain.QuestionnaireAccess{IsPublished: privInfo.IsPublished},
		domain.ActorRole{UserID: userID, IsAdmin: true},
	); decision != domain.DecisionCreated {
		return 0, echo.NewHTTPError(decision.HTTPStatus(), errors.New("unpublished questionnaire"))
	}

	limit, err := q.GetQuestionnaireLimit(c.Request().Context(), questionnaireID)
	if err != nil {
		if errors.Is(err, model.ErrRecordNotFound) {
			c.Logger().Info("questionnaire not found")
			return 0, echo.NewHTTPError(http.StatusNotFound, err)
		}
		c.Logger().Errorf("failed to get questionnaire limit: %+v", err)
		return 0, echo.NewHTTPError(http.StatusInternalServerError, err)
	}

	if decision := domain.AuthorizeResponseCreate(
		domain.QuestionnaireAccess{
			IsPublished: true,
			IsDueOver:   limit.Valid && limit.Time.Before(time.Now()),
		},
		domain.ActorRole{UserID: userID, IsAdmin: true},
	); decision != domain.DecisionCreated {
		c.Logger().Info("expired questionnaire")
		return 0, echo.NewHTTPError(decision.HTTPStatus(), errors.New("expired questionnaire"))
	}

	var submittedAt time.Time
	if params.IsDraft {
		submittedAt = time.Time{}
	} else {
		submittedAt = time.Now()
	}

	var responseID int
	err = q.ITransaction.Do(c.Request().Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted}, func(ctx context.Context) error {
		if err := idem.reserve(ctx); err != nil {
			return err
		}
		lockedQ, err := q.LockQuestionnaireForResponse(ctx, questionnaireID)
		if err != nil {
			if errors.Is(err, model.ErrRecordNotFound) {
				return echo.NewHTTPError(http.StatusNotFound, err)
			}
			c.Logger().Errorf("failed to lock questionnaire: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err)
		}
		if decision := domain.AuthorizeResponseCreate(
			domain.QuestionnaireAccess{
				IsPublished: lockedQ.IsPublished,
				IsDueOver:   lockedQ.ResTimeLimit.Valid && lockedQ.ResTimeLimit.Time.Before(time.Now()),
			},
			domain.ActorRole{UserID: userID, IsAdmin: true},
		); decision != domain.DecisionCreated {
			if !lockedQ.IsPublished {
				return echo.NewHTTPError(decision.HTTPStatus(), errors.New("unpublished questionnaire"))
			}
			return echo.NewHTTPError(decision.HTTPStatus(), errors.New("expired questionnaire"))
		}

		// 親ロック取得後に設問と制約を読み直し、同時編集による旧条件での検証通過を防ぐ
		questions, err := q.IQuestion.GetQuestions(ctx, questionnaireID)
		if err != nil {
			c.Logger().Errorf("failed to get questions: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err)
		}

		responseMetas, err := validateAndConvertResponseBody(
			ctx, c, params.Body, params.IsDraft, questions,
			q.IValidation, q.IOption, q.IScaleLabel,
		)
		if err != nil {
			return err
		}

		responseID, err = q.InsertRespondent(ctx, userID, questionnaireID, null.NewTime(submittedAt, !params.IsDraft))
		if err != nil {
			if errors.Is(err, model.ErrDuplicatedAnswered) {
				c.Logger().Infof("duplicated response rejected: %+v", err)
				return echo.NewHTTPError(http.StatusConflict, "duplicated answer is not allowed")
			}
			c.Logger().Errorf("failed to insert respondant: %+v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err)
		}
		if err := idem.complete(ctx, responseID); err != nil {
			c.Logger().Errorf("failed to record idempotency key: %+v", err)
			return err
		}

		if len(responseMetas) > 0 {
			err = q.InsertResponses(ctx, responseID, responseMetas)
			if err != nil {
				c.Logger().Errorf("failed to insert responses: %+v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, err)
			}
		}

		return nil
	})
	if err != nil {
		// 一意制約違反 (ErrDuplicatedIdempotencyKey) は呼び出し元で作成済みの回答に読み替えるため、そのまま返す
		return 0, err
	}

	return responseID, nil
}

func createQuestionnaireMessage(questionnaireID int, title string, description string, administrators []string, resTimeLimit null.Time, targets []string) []string {
	var resTimeLimitText string
	if resTimeLimit.Valid {
		resTimeLimitText = resTimeLimit.Time.Local().Format("2006/01/02 15:04")
	} else {
		resTimeLimitText = "なし"
	}

	prefix := fmt.Sprintf(
		"### アンケート『[%s](https://anke-to.trap.jp/questionnaires/%d)』が作成されました\n#### 管理者\n%s\n#### 説明\n%s\n#### 回答期限\n%s",
		title,
		questionnaireID,
		strings.Join(administrators, ","),
		description,
		resTimeLimitText,
	)
	suffix := fmt.Sprintf("\n#### 回答リンク\nhttps://anke-to.trap.jp/responses/new/%d", questionnaireID)

	return createMessagesFromTargets(prefix, suffix, targets, traq.MessageLimit)
}

func createReminderMessage(questionnaireID int, title string, description string, administrators []string, resTimeLimit time.Time, targets []string, leftTimeText string) []string {
	resTimeLimitText := resTimeLimit.Local().Format("2006/01/02 15:04")

	prefix := fmt.Sprintf(
		"### アンケート『[%s](https://anke-to.trap.jp/questionnaires/%d)』の回答期限が迫っています!\n==残り%sです!==\n#### 管理者\n%s\n#### 説明\n%s\n#### 回答期限\n%s",
		title,
		questionnaireID,
		leftTimeText,
		strings.Join(administrators, ","),
		description,
		resTimeLimitText,
	)
	suffix := fmt.Sprintf("\n#### 回答リンク\nhttps://anke-to.trap.jp/responses/new/%d", questionnaireID)

	return createMessagesFromTargets(prefix, suffix, targets, traq.MessageLimit)
}

// createMessagesFromTargets は対象者リストをlimit文字以内に収まるよう分割し、
// それぞれに完全なヘッダーとフッターを付けた複数のメッセージを返す。
func createMessagesFromTargets(prefix, suffix string, targets []string, limit int) []string {
	const targetsHeader = "\n#### 対象者\n"

	if len(targets) == 0 {
		return []string{prefix + targetsHeader + "なし" + suffix}
	}

	allTargetsText := "@" + strings.Join(targets, " @")
	full := prefix + targetsHeader + allTargetsText + suffix
	if len([]rune(full)) <= limit {
		return []string{full}
	}

	available := limit - len([]rune(prefix)) - len([]rune(targetsHeader)) - len([]rune(suffix))

	var messages []string
	var group []string
	groupLen := 0

	for _, target := range targets {
		mention := "@" + target
		addLen := len([]rune(mention))
		if groupLen > 0 {
			addLen++ // スペース区切り分
		}

		if groupLen+addLen > available && len(group) > 0 {
			messages = append(messages, prefix+targetsHeader+"@"+strings.Join(group, " @")+suffix)
			group = []string{target}
			groupLen = len([]rune(mention))
		} else {
			group = append(group, target)
			groupLen += addLen
		}
	}

	if len(group) > 0 {
		messages = append(messages, prefix+targetsHeader+"@"+strings.Join(group, " @")+suffix)
	}

	return messages
}
