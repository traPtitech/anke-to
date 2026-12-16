package controller

import (
	"os"
	"testing"

	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/traq"
)

var (
	IQuestionnaire *model.Questionnaire
	IRespondent    *model.Respondent
	IResponse      *model.Response
	ITarget        *model.Target
	IQuestion      *model.Question
	IValidation    *model.Validation
	IScaleLabel    *model.ScaleLabel

	ITargetGroup        *model.TargetGroup
	ITargetUser         *model.TargetUser
	IAdministrator      *model.Administrator
	IAdministratorGroup *model.AdministratorGroup
	IAdministratorUser  *model.AdministratorUser
	IOption             *model.Option
	ITransaction        *model.Transaction
	IWebhook            *traq.Webhook

	re *Reminder
	r  *Response
	q  *questionnaireAPI
)

// questionnaireAPI テストからアンケートの各ユースケースをまとめて呼ぶための組
type questionnaireAPI struct {
	*QuestionnaireQuery
	*QuestionnaireCommand
	*RemindStatus
	*Response
	*Reminder
}

func (a *questionnaireAPI) setIdempotencyKeys(repo IdempotencyKeyRepository) {
	a.QuestionnaireCommand.idempotencyKeys = repo
	a.Response.idempotencyKeys = repo
}

// testRepos 組み立てに使うリポジトリ。nil のものは使わない前提
type testRepos struct {
	questionnaire   model.IQuestionnaire
	respondent      model.IRespondent
	response        model.IResponse
	target          model.ITarget
	targetGroup     model.ITargetGroup
	targetUser      model.ITargetUser
	admin           model.IAdministrator
	adminGroup      model.IAdministratorGroup
	adminUser       model.IAdministratorUser
	question        model.IQuestion
	option          model.IOption
	scaleLabel      model.IScaleLabel
	validation      model.IValidation
	transaction     model.ITransaction
	webhook         traq.IWebhook
	reminder        *Reminder
	reminderTargets ReminderTargetRepository
	idempotencyKeys IdempotencyKeyRepository
}

// dbRepos テスト用 DB に読み書きするリポジトリ
func dbRepos() testRepos {
	return testRepos{
		questionnaire: IQuestionnaire,
		respondent:    IRespondent,
		response:      IResponse,
		target:        ITarget,
		targetGroup:   ITargetGroup,
		targetUser:    ITargetUser,
		admin:         IAdministrator,
		adminGroup:    IAdministratorGroup,
		adminUser:     IAdministratorUser,
		question:      IQuestion,
		option:        IOption,
		scaleLabel:    IScaleLabel,
		validation:    IValidation,
		transaction:   ITransaction,
		webhook:       IWebhook,
	}
}

func newQuestionnaireAPI(repos testRepos) *questionnaireAPI {
	reminder := repos.reminder
	if reminder == nil {
		reminder = NewReminder(nil)
	}
	reminderTargets := repos.reminderTargets
	if reminderTargets == nil {
		reminderTargets = model.NewReminderTarget()
	}
	idempotencyKeys := repos.idempotencyKeys
	if idempotencyKeys == nil {
		idempotencyKeys = model.NewIdempotencyKey()
	}
	questions := NewQuestionStore(repos.question, repos.option, repos.scaleLabel, repos.validation)
	members := NewMemberStore(repos.target, repos.targetUser, repos.targetGroup, repos.admin, repos.adminUser, repos.adminGroup, reminderTargets)
	query := NewQuestionnaireQuery(repos.questionnaire, repos.respondent, questions)
	responses := NewResponseStore(repos.respondent, repos.response)
	return &questionnaireAPI{
		QuestionnaireQuery:   query,
		QuestionnaireCommand: NewQuestionnaireCommand(repos.questionnaire, members, questions, responses, repos.transaction, repos.webhook, nil, reminder, query, idempotencyKeys),
		RemindStatus:         NewRemindStatus(repos.questionnaire, repos.target, reminderTargets),
		Response:             NewResponse(repos.questionnaire, repos.respondent, repos.response, questions, repos.transaction, idempotencyKeys),
		Reminder:             reminder,
	}
}

func TestMain(m *testing.M) {
	IQuestionnaire = model.NewQuestionnaire()
	IRespondent = model.NewRespondent()
	IResponse = model.NewResponse()
	ITarget = model.NewTarget()
	IQuestion = model.NewQuestion()
	IOption = model.NewOption()
	IValidation = model.NewValidation()
	IScaleLabel = model.NewScaleLabel()
	ITransaction = model.NewTransaction()

	ITargetGroup = model.NewTargetGroup()
	ITargetUser = model.NewTargetUser()
	IAdministrator = model.NewAdministrator()
	IAdministratorGroup = model.NewAdministratorGroup()
	IAdministratorUser = model.NewAdministratorUser()
	IWebhook = traq.NewWebhook()

	re = NewReminder(nil)
	repos := dbRepos()
	repos.reminder = re
	q = newQuestionnaireAPI(repos)
	r = q.Response

	err := model.EstablishConnection("test")
	if err != nil {
		panic(err)
	}

	_, err = model.Migrate()
	if err != nil {
		panic(err)
	}

	setupSampleQuestionnaire()
	setupSampleResponse()

	code := m.Run()
	os.Exit(code)
}
