package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
	"gopkg.in/guregu/null.v4"
)

// errInjected is returned by repository methods selected in a faultPlan.
var errInjected = errors.New("injected repository fault")

// faultPlan makes the named repository methods fail while every other call
// reaches the real database. This lets failure-path tests observe the real
// transaction boundary (what was rolled back, what was committed) instead of
// re-describing the controller's call sequence with strict mocks.
type faultPlan struct {
	mu     sync.Mutex
	failOn map[string]error
	calls  map[string]int
}

func failOn(methods ...string) *faultPlan {
	p := &faultPlan{failOn: map[string]error{}, calls: map[string]int{}}
	for _, m := range methods {
		p.failOn[m] = errInjected
	}
	return p
}

// failWith makes method return err instead of errInjected.
func (p *faultPlan) failWith(method string, err error) *faultPlan {
	p.failOn[method] = err
	return p
}

func (p *faultPlan) check(method string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls[method]++
	return p.failOn[method]
}

// triggered reports whether every planned fault was actually hit, so a test
// cannot pass merely because the code path stopped reaching the fault.
func (p *faultPlan) triggered() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for m := range p.failOn {
		if p.calls[m] == 0 {
			return false
		}
	}
	return true
}

type faultyQuestionnaireRepo struct {
	model.IQuestionnaire
	p *faultPlan
}

func (r faultyQuestionnaireRepo) InsertQuestionnaire(ctx context.Context, title string, description string, resTimeLimit null.Time, resSharedTo string, isPublished bool, isAnonymous bool, isDuplicateAnswerAllowed bool) (int, error) {
	if err := r.p.check("InsertQuestionnaire"); err != nil {
		return 0, err
	}
	return r.IQuestionnaire.InsertQuestionnaire(ctx, title, description, resTimeLimit, resSharedTo, isPublished, isAnonymous, isDuplicateAnswerAllowed)
}

func (r faultyQuestionnaireRepo) UpdateQuestionnaire(ctx context.Context, title string, description string, resTimeLimit null.Time, resSharedTo string, questionnaireID int, isPublished bool, isAnonymous bool, isDuplicateAnswerAllowed bool) error {
	if err := r.p.check("UpdateQuestionnaire"); err != nil {
		return err
	}
	return r.IQuestionnaire.UpdateQuestionnaire(ctx, title, description, resTimeLimit, resSharedTo, questionnaireID, isPublished, isAnonymous, isDuplicateAnswerAllowed)
}

func (r faultyQuestionnaireRepo) LockQuestionnaireForUpdate(ctx context.Context, questionnaireID int) (*model.Questionnaires, error) {
	if err := r.p.check("LockQuestionnaireForUpdate"); err != nil {
		return nil, err
	}
	return r.IQuestionnaire.LockQuestionnaireForUpdate(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) LockQuestionnaireForResponse(ctx context.Context, questionnaireID int) (*model.Questionnaires, error) {
	if err := r.p.check("LockQuestionnaireForResponse"); err != nil {
		return nil, err
	}
	return r.IQuestionnaire.LockQuestionnaireForResponse(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) DeleteQuestionnaire(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteQuestionnaire"); err != nil {
		return err
	}
	return r.IQuestionnaire.DeleteQuestionnaire(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) GetQuestionnaires(ctx context.Context, userID string, sort string, search string, pageNum int, onlyTargetingMe bool, onlyAdministratedByMe bool, notOverDue bool, hasMyResponse *bool, hasMyDraft *bool, isDraft *bool, countOnly bool) ([]model.QuestionnaireInfo, int, int, error) {
	if err := r.p.check("GetQuestionnaires"); err != nil {
		return nil, 0, 0, err
	}
	return r.IQuestionnaire.GetQuestionnaires(ctx, userID, sort, search, pageNum, onlyTargetingMe, onlyAdministratedByMe, notOverDue, hasMyResponse, hasMyDraft, isDraft, countOnly)
}

func (r faultyQuestionnaireRepo) GetQuestionnaireInfo(ctx context.Context, questionnaireID int) (*model.Questionnaires, []string, []string, []uuid.UUID, []string, []string, []uuid.UUID, []string, error) {
	if err := r.p.check("GetQuestionnaireInfo"); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, err
	}
	return r.IQuestionnaire.GetQuestionnaireInfo(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) GetQuestionnaireLimit(ctx context.Context, questionnaireID int) (null.Time, error) {
	if err := r.p.check("GetQuestionnaireLimit"); err != nil {
		return null.Time{}, err
	}
	return r.IQuestionnaire.GetQuestionnaireLimit(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) GetQuestionnaireLimitByResponseID(ctx context.Context, responseID int) (null.Time, error) {
	if err := r.p.check("GetQuestionnaireLimitByResponseID"); err != nil {
		return null.Time{}, err
	}
	return r.IQuestionnaire.GetQuestionnaireLimitByResponseID(ctx, responseID)
}

func (r faultyQuestionnaireRepo) GetResponseReadPrivilegeInfoByQuestionnaireID(ctx context.Context, userID string, questionnaireID int) (*model.ResponseReadPrivilegeInfo, error) {
	if err := r.p.check("GetResponseReadPrivilegeInfoByQuestionnaireID"); err != nil {
		return nil, err
	}
	return r.IQuestionnaire.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx, userID, questionnaireID)
}

func (r faultyQuestionnaireRepo) GetResponseIsAnonymousByQuestionnaireID(ctx context.Context, questionnaireID int) (bool, error) {
	if err := r.p.check("GetResponseIsAnonymousByQuestionnaireID"); err != nil {
		return false, err
	}
	return r.IQuestionnaire.GetResponseIsAnonymousByQuestionnaireID(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) GetQuestionnaireIsPublished(ctx context.Context, questionnaireID int) (bool, error) {
	if err := r.p.check("GetQuestionnaireIsPublished"); err != nil {
		return false, err
	}
	return r.IQuestionnaire.GetQuestionnaireIsPublished(ctx, questionnaireID)
}

func (r faultyQuestionnaireRepo) UpdateQuestionnaireLimit(ctx context.Context, questionnaireID int, resTimeLimit null.Time) error {
	if err := r.p.check("UpdateQuestionnaireLimit"); err != nil {
		return err
	}
	return r.IQuestionnaire.UpdateQuestionnaireLimit(ctx, questionnaireID, resTimeLimit)
}

type faultyTargetRepo struct {
	model.ITarget
	p *faultPlan
}

func (r faultyTargetRepo) InsertTargets(ctx context.Context, questionnaireID int, targets []string) error {
	if err := r.p.check("InsertTargets"); err != nil {
		return err
	}
	return r.ITarget.InsertTargets(ctx, questionnaireID, targets)
}

func (r faultyTargetRepo) DeleteTargets(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteTargets"); err != nil {
		return err
	}
	return r.ITarget.DeleteTargets(ctx, questionnaireID)
}

func (r faultyTargetRepo) GetTargets(ctx context.Context, questionnaireIDs []int) ([]model.Targets, error) {
	if err := r.p.check("GetTargets"); err != nil {
		return nil, err
	}
	return r.ITarget.GetTargets(ctx, questionnaireIDs)
}

type faultyTargetUserRepo struct {
	model.ITargetUser
	p *faultPlan
}

func (r faultyTargetUserRepo) InsertTargetUsers(ctx context.Context, questionnaireID int, traqID []string) error {
	if err := r.p.check("InsertTargetUsers"); err != nil {
		return err
	}
	return r.ITargetUser.InsertTargetUsers(ctx, questionnaireID, traqID)
}

func (r faultyTargetUserRepo) DeleteTargetUsers(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteTargetUsers"); err != nil {
		return err
	}
	return r.ITargetUser.DeleteTargetUsers(ctx, questionnaireID)
}

type faultyTargetGroupRepo struct {
	model.ITargetGroup
	p *faultPlan
}

func (r faultyTargetGroupRepo) InsertTargetGroups(ctx context.Context, questionnaireID int, groupID []uuid.UUID) error {
	if err := r.p.check("InsertTargetGroups"); err != nil {
		return err
	}
	return r.ITargetGroup.InsertTargetGroups(ctx, questionnaireID, groupID)
}

func (r faultyTargetGroupRepo) DeleteTargetGroups(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteTargetGroups"); err != nil {
		return err
	}
	return r.ITargetGroup.DeleteTargetGroups(ctx, questionnaireID)
}

type faultyAdministratorRepo struct {
	model.IAdministrator
	p *faultPlan
}

func (r faultyAdministratorRepo) InsertAdministrators(ctx context.Context, questionnaireID int, administrators []string) error {
	if err := r.p.check("InsertAdministrators"); err != nil {
		return err
	}
	return r.IAdministrator.InsertAdministrators(ctx, questionnaireID, administrators)
}

func (r faultyAdministratorRepo) DeleteAdministrators(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteAdministrators"); err != nil {
		return err
	}
	return r.IAdministrator.DeleteAdministrators(ctx, questionnaireID)
}

type faultyAdministratorUserRepo struct {
	model.IAdministratorUser
	p *faultPlan
}

func (r faultyAdministratorUserRepo) InsertAdministratorUsers(ctx context.Context, questionnaireID int, traqID []string) error {
	if err := r.p.check("InsertAdministratorUsers"); err != nil {
		return err
	}
	return r.IAdministratorUser.InsertAdministratorUsers(ctx, questionnaireID, traqID)
}

func (r faultyAdministratorUserRepo) DeleteAdministratorUsers(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteAdministratorUsers"); err != nil {
		return err
	}
	return r.IAdministratorUser.DeleteAdministratorUsers(ctx, questionnaireID)
}

type faultyAdministratorGroupRepo struct {
	model.IAdministratorGroup
	p *faultPlan
}

func (r faultyAdministratorGroupRepo) InsertAdministratorGroups(ctx context.Context, questionnaireID int, groupID []uuid.UUID) error {
	if err := r.p.check("InsertAdministratorGroups"); err != nil {
		return err
	}
	return r.IAdministratorGroup.InsertAdministratorGroups(ctx, questionnaireID, groupID)
}

func (r faultyAdministratorGroupRepo) DeleteAdministratorGroups(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteAdministratorGroups"); err != nil {
		return err
	}
	return r.IAdministratorGroup.DeleteAdministratorGroups(ctx, questionnaireID)
}

type faultyQuestionRepo struct {
	model.IQuestion
	p *faultPlan
}

func (r faultyQuestionRepo) InsertQuestion(ctx context.Context, questionnaireID int, pageNum int, questionNum int, questionType string, title string, description string, isRequired bool) (int, error) {
	if err := r.p.check("InsertQuestion"); err != nil {
		return 0, err
	}
	return r.IQuestion.InsertQuestion(ctx, questionnaireID, pageNum, questionNum, questionType, title, description, isRequired)
}

func (r faultyQuestionRepo) UpdateQuestion(ctx context.Context, questionnaireID int, pageNum int, questionNum int, questionType string, title string, description string, isRequired bool, questionID int) error {
	if err := r.p.check("UpdateQuestion"); err != nil {
		return err
	}
	return r.IQuestion.UpdateQuestion(ctx, questionnaireID, pageNum, questionNum, questionType, title, description, isRequired, questionID)
}

func (r faultyQuestionRepo) DeleteQuestion(ctx context.Context, questionID int) error {
	if err := r.p.check("DeleteQuestion"); err != nil {
		return err
	}
	return r.IQuestion.DeleteQuestion(ctx, questionID)
}

func (r faultyQuestionRepo) GetQuestions(ctx context.Context, questionnaireID int) ([]model.Questions, error) {
	if err := r.p.check("GetQuestions"); err != nil {
		return nil, err
	}
	return r.IQuestion.GetQuestions(ctx, questionnaireID)
}

type faultyOptionRepo struct {
	model.IOption
	p *faultPlan
}

func (r faultyOptionRepo) InsertOption(ctx context.Context, lastID int, num int, body string) error {
	if err := r.p.check("InsertOption"); err != nil {
		return err
	}
	return r.IOption.InsertOption(ctx, lastID, num, body)
}

func (r faultyOptionRepo) UpdateOptions(ctx context.Context, options []string, questionID int) error {
	if err := r.p.check("UpdateOptions"); err != nil {
		return err
	}
	return r.IOption.UpdateOptions(ctx, options, questionID)
}

func (r faultyOptionRepo) DeleteOptions(ctx context.Context, questionID int) error {
	if err := r.p.check("DeleteOptions"); err != nil {
		return err
	}
	return r.IOption.DeleteOptions(ctx, questionID)
}

func (r faultyOptionRepo) GetOptions(ctx context.Context, questionIDs []int) ([]model.Options, error) {
	if err := r.p.check("GetOptions"); err != nil {
		return nil, err
	}
	return r.IOption.GetOptions(ctx, questionIDs)
}

type faultyScaleLabelRepo struct {
	model.IScaleLabel
	p *faultPlan
}

func (r faultyScaleLabelRepo) InsertScaleLabel(ctx context.Context, lastID int, label model.ScaleLabels) error {
	if err := r.p.check("InsertScaleLabel"); err != nil {
		return err
	}
	return r.IScaleLabel.InsertScaleLabel(ctx, lastID, label)
}

func (r faultyScaleLabelRepo) UpdateScaleLabel(ctx context.Context, questionID int, label model.ScaleLabels) error {
	if err := r.p.check("UpdateScaleLabel"); err != nil {
		return err
	}
	return r.IScaleLabel.UpdateScaleLabel(ctx, questionID, label)
}

func (r faultyScaleLabelRepo) DeleteScaleLabel(ctx context.Context, questionID int) error {
	if err := r.p.check("DeleteScaleLabel"); err != nil {
		return err
	}
	return r.IScaleLabel.DeleteScaleLabel(ctx, questionID)
}

func (r faultyScaleLabelRepo) GetScaleLabels(ctx context.Context, questionIDs []int) ([]model.ScaleLabels, error) {
	if err := r.p.check("GetScaleLabels"); err != nil {
		return nil, err
	}
	return r.IScaleLabel.GetScaleLabels(ctx, questionIDs)
}

type faultyValidationRepo struct {
	model.IValidation
	p *faultPlan
}

func (r faultyValidationRepo) InsertValidation(ctx context.Context, lastID int, validation model.Validations) error {
	if err := r.p.check("InsertValidation"); err != nil {
		return err
	}
	return r.IValidation.InsertValidation(ctx, lastID, validation)
}

func (r faultyValidationRepo) UpdateValidation(ctx context.Context, questionID int, validation model.Validations) error {
	if err := r.p.check("UpdateValidation"); err != nil {
		return err
	}
	return r.IValidation.UpdateValidation(ctx, questionID, validation)
}

func (r faultyValidationRepo) DeleteValidation(ctx context.Context, questionID int) error {
	if err := r.p.check("DeleteValidation"); err != nil {
		return err
	}
	return r.IValidation.DeleteValidation(ctx, questionID)
}

func (r faultyValidationRepo) GetValidations(ctx context.Context, questionIDs []int) ([]model.Validations, error) {
	if err := r.p.check("GetValidations"); err != nil {
		return nil, err
	}
	return r.IValidation.GetValidations(ctx, questionIDs)
}

type faultyRespondentRepo struct {
	model.IRespondent
	p *faultPlan
}

func (r faultyRespondentRepo) InsertRespondent(ctx context.Context, userID string, questionnaireID int, submittedAt null.Time) (int, error) {
	if err := r.p.check("InsertRespondent"); err != nil {
		return 0, err
	}
	return r.IRespondent.InsertRespondent(ctx, userID, questionnaireID, submittedAt)
}

func (r faultyRespondentRepo) UpdateSubmittedAt(ctx context.Context, responseID int) error {
	if err := r.p.check("UpdateSubmittedAt"); err != nil {
		return err
	}
	return r.IRespondent.UpdateSubmittedAt(ctx, responseID)
}

func (r faultyRespondentRepo) UpdateModifiedAt(ctx context.Context, responseID int) error {
	if err := r.p.check("UpdateModifiedAt"); err != nil {
		return err
	}
	return r.IRespondent.UpdateModifiedAt(ctx, responseID)
}

func (r faultyRespondentRepo) DeleteRespondent(ctx context.Context, responseID int) error {
	if err := r.p.check("DeleteRespondent"); err != nil {
		return err
	}
	return r.IRespondent.DeleteRespondent(ctx, responseID)
}

func (r faultyRespondentRepo) DeleteRespondentsByQuestionnaireID(ctx context.Context, questionnaireID int) ([]int, error) {
	if err := r.p.check("DeleteRespondentsByQuestionnaireID"); err != nil {
		return nil, err
	}
	return r.IRespondent.DeleteRespondentsByQuestionnaireID(ctx, questionnaireID)
}

func (r faultyRespondentRepo) GetRespondent(ctx context.Context, responseID int) (*model.Respondents, error) {
	if err := r.p.check("GetRespondent"); err != nil {
		return nil, err
	}
	return r.IRespondent.GetRespondent(ctx, responseID)
}

func (r faultyRespondentRepo) LockRespondentForUpdate(ctx context.Context, responseID int) (*model.Respondents, error) {
	if err := r.p.check("LockRespondentForUpdate"); err != nil {
		return nil, err
	}
	return r.IRespondent.LockRespondentForUpdate(ctx, responseID)
}

func (r faultyRespondentRepo) GetRespondentInfos(ctx context.Context, userID string, questionnaireIDs ...int) ([]model.RespondentInfo, error) {
	if err := r.p.check("GetRespondentInfos"); err != nil {
		return nil, err
	}
	return r.IRespondent.GetRespondentInfos(ctx, userID, questionnaireIDs...)
}

func (r faultyRespondentRepo) GetRespondentDetail(ctx context.Context, responseID int) (model.RespondentDetail, error) {
	if err := r.p.check("GetRespondentDetail"); err != nil {
		return model.RespondentDetail{}, err
	}
	return r.IRespondent.GetRespondentDetail(ctx, responseID)
}

func (r faultyRespondentRepo) StreamRespondentDetails(ctx context.Context, questionnaireID int, sort string, onlyMyResponse bool, userID string, isDraft *bool, yield func(model.RespondentDetail, bool) error) error {
	if err := r.p.check("StreamRespondentDetails"); err != nil {
		return err
	}
	return r.IRespondent.StreamRespondentDetails(ctx, questionnaireID, sort, onlyMyResponse, userID, isDraft, yield)
}

func (r faultyRespondentRepo) GetMyResponseGroups(ctx context.Context, userID string, questionnaireIDs []int, isDraft *bool, pageNum int) ([]model.MyResponseGroup, int, error) {
	if err := r.p.check("GetMyResponseGroups"); err != nil {
		return nil, 0, err
	}
	return r.IRespondent.GetMyResponseGroups(ctx, userID, questionnaireIDs, isDraft, pageNum)
}

func (r faultyRespondentRepo) GetNotAllRespondedQuestionnaireIDs(ctx context.Context, questionnaireIDs []int) (map[int]bool, error) {
	if err := r.p.check("GetNotAllRespondedQuestionnaireIDs"); err != nil {
		return nil, err
	}
	return r.IRespondent.GetNotAllRespondedQuestionnaireIDs(ctx, questionnaireIDs)
}

type faultyResponseRepo struct {
	model.IResponse
	p *faultPlan
}

func (r faultyResponseRepo) InsertResponses(ctx context.Context, responseID int, responseMetas []*model.ResponseMeta) error {
	if err := r.p.check("InsertResponses"); err != nil {
		return err
	}
	return r.IResponse.InsertResponses(ctx, responseID, responseMetas)
}

func (r faultyResponseRepo) DeleteResponse(ctx context.Context, responseID int) error {
	if err := r.p.check("DeleteResponse"); err != nil {
		return err
	}
	return r.IResponse.DeleteResponse(ctx, responseID)
}

func (r faultyResponseRepo) DeleteResponsesByResponseIDs(ctx context.Context, responseIDs []int) error {
	if err := r.p.check("DeleteResponsesByResponseIDs"); err != nil {
		return err
	}
	return r.IResponse.DeleteResponsesByResponseIDs(ctx, responseIDs)
}

type faultyReminderTargetRepo struct {
	reminderTargetRepository
	p *faultPlan
}

func (r faultyReminderTargetRepo) GetReminderTarget(ctx context.Context, questionnaireID int, userID string) (*model.ReminderTargets, error) {
	if err := r.p.check("GetReminderTarget"); err != nil {
		return nil, err
	}
	return r.reminderTargetRepository.GetReminderTarget(ctx, questionnaireID, userID)
}

func (r faultyReminderTargetRepo) UpsertReminderTarget(ctx context.Context, questionnaireID int, userID string, isCanceled bool) error {
	if err := r.p.check("UpsertReminderTarget"); err != nil {
		return err
	}
	return r.reminderTargetRepository.UpsertReminderTarget(ctx, questionnaireID, userID, isCanceled)
}

func (r faultyReminderTargetRepo) DeleteReminderTargets(ctx context.Context, questionnaireID int) error {
	if err := r.p.check("DeleteReminderTargets"); err != nil {
		return err
	}
	return r.reminderTargetRepository.DeleteReminderTargets(ctx, questionnaireID)
}

type faultyIdempotencyKeyRepo struct {
	idempotencyKeyRepository
	p *faultPlan
}

func (r faultyIdempotencyKeyRepo) InsertIdempotencyKey(ctx context.Context, userID string, scope string, key string, requestHash string) (int, error) {
	if err := r.p.check("InsertIdempotencyKey"); err != nil {
		return 0, err
	}
	return r.idempotencyKeyRepository.InsertIdempotencyKey(ctx, userID, scope, key, requestHash)
}

func (r faultyIdempotencyKeyRepo) SetIdempotencyKeyResource(ctx context.Context, id int, resourceID int) error {
	if err := r.p.check("SetIdempotencyKeyResource"); err != nil {
		return err
	}
	return r.idempotencyKeyRepository.SetIdempotencyKeyResource(ctx, id, resourceID)
}

func (r faultyIdempotencyKeyRepo) GetIdempotencyKey(ctx context.Context, userID string, scope string, key string) (*model.IdempotencyKeys, error) {
	if err := r.p.check("GetIdempotencyKey"); err != nil {
		return nil, err
	}
	return r.idempotencyKeyRepository.GetIdempotencyKey(ctx, userID, scope, key)
}

// newFaultyControllers wires real repositories wrapped by p into fresh
// controllers. The webhook records notifications so tests can verify that a
// failed write never announces anything.
func newFaultyControllers(p *faultPlan, webhook *recordingWebhook) (*Questionnaire, *Response) {
	questionnaireRepo := faultyQuestionnaireRepo{IQuestionnaire: IQuestionnaire, p: p}
	respondentRepo := faultyRespondentRepo{IRespondent: IRespondent, p: p}
	responseRepo := faultyResponseRepo{IResponse: IResponse, p: p}
	targetRepo := faultyTargetRepo{ITarget: ITarget, p: p}
	questionRepo := faultyQuestionRepo{IQuestion: IQuestion, p: p}
	optionRepo := faultyOptionRepo{IOption: IOption, p: p}
	validationRepo := faultyValidationRepo{IValidation: IValidation, p: p}
	scaleLabelRepo := faultyScaleLabelRepo{IScaleLabel: IScaleLabel, p: p}

	response := NewResponse(questionnaireRepo, respondentRepo, responseRepo, targetRepo, questionRepo, optionRepo, validationRepo, scaleLabelRepo, ITransaction)
	questionnaire := NewQuestionnaire(
		questionnaireRepo,
		targetRepo,
		faultyTargetGroupRepo{ITargetGroup: ITargetGroup, p: p},
		faultyTargetUserRepo{ITargetUser: ITargetUser, p: p},
		faultyAdministratorRepo{IAdministrator: IAdministrator, p: p},
		faultyAdministratorGroupRepo{IAdministratorGroup: IAdministratorGroup, p: p},
		faultyAdministratorUserRepo{IAdministratorUser: IAdministratorUser, p: p},
		questionRepo,
		optionRepo,
		scaleLabelRepo,
		validationRepo,
		ITransaction,
		respondentRepo,
		webhook,
		nil,
		response,
		NewReminder(nil),
	)
	questionnaire.reminderTargets = faultyReminderTargetRepo{reminderTargetRepository: model.NewReminderTarget(), p: p}
	questionnaire.idempotencyKeys = faultyIdempotencyKeyRepo{idempotencyKeyRepository: model.NewIdempotencyKey(), p: p}
	return questionnaire, response
}

func newTestEchoContext() echo.Context {
	return echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
}

// requireHTTPStatus asserts that err is an *echo.HTTPError carrying code.
func requireHTTPStatus(t *testing.T, err error, code int) {
	t.Helper()
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	require.Equal(t, code, httpErr.Code, "unexpected status: %v", httpErr.Message)
}

// createQuestionnaireFor creates the full sample questionnaire (one question of
// every type) administrated by admin and targeting target, using the
// fault-free controller.
func createQuestionnaireFor(t *testing.T, admin, target string, published bool) openapi.QuestionnaireDetail {
	t.Helper()
	params := newSampleQuestionnaire()
	params.Title = "fault-" + admin
	params.Admin = openapi.UsersAndGroups{Users: []string{admin}, Groups: []uuid.UUID{}}
	params.Target = openapi.UsersAndGroups{Users: []string{target}, Groups: []uuid.UUID{}}
	params.IsPublished = published
	due := time.Now().Add(30 * 24 * time.Hour).Truncate(time.Second)
	params.ResponseDueDateTime = &due
	detail, err := q.PostQuestionnaire(newTestEchoContext(), params)
	require.NoError(t, err)
	t.Cleanup(func() { _ = q.DeleteQuestionnaire(newTestEchoContext(), detail.QuestionnaireId) })
	return detail
}

// sampleAnswersFor answers every question of the sample questionnaire. It
// builds fresh values instead of touching the shared sampleResponse* fixtures,
// which other tests mutate under AddQuestionID2SampleResponseMutex.
func sampleAnswersFor(t *testing.T, questionnaireID int, isDraft bool) openapi.NewResponse {
	t.Helper()
	questions, err := IQuestion.GetQuestions(context.Background(), questionnaireID)
	require.NoError(t, err)
	require.Len(t, questions, 6)
	bodies := make([]openapi.NewResponseBody, 6)
	require.NoError(t, bodies[0].FromResponseBodyText(openapi.ResponseBodyText{Answer: "テキスト", QuestionType: "Text"}))
	require.NoError(t, bodies[1].FromResponseBodyTextLong(openapi.ResponseBodyTextLong{Answer: "ロングテキスト", QuestionType: "TextLong"}))
	require.NoError(t, bodies[2].FromResponseBodyNumber(openapi.ResponseBodyNumber{Answer: 1.5, QuestionType: "Number"}))
	require.NoError(t, bodies[3].FromResponseBodySingleChoice(openapi.ResponseBodySingleChoice{Answer: "選択肢B", QuestionType: "SingleChoice"}))
	require.NoError(t, bodies[4].FromResponseBodyMultipleChoice(openapi.ResponseBodyMultipleChoice{Answer: []string{"選択肢B", "選択肢C"}, QuestionType: "MultipleChoice"}))
	require.NoError(t, bodies[5].FromResponseBodyScale(openapi.ResponseBodyScale{Answer: 1, QuestionType: "Scale"}))
	for i := range bodies {
		bodies[i].QuestionId = questions[i].ID
	}
	return openapi.NewResponse{Body: bodies, IsDraft: isDraft}
}
