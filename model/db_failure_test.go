package model

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/anke-to/usecase"
)

// repositoryCall は ctx だけを差し替えてリポジトリのメソッドを呼び出し、エラーのみを返す。
type repositoryCall struct {
	name string
	call func(ctx context.Context) error
}

func ignoreValue[T any](_ T, err error) error { return err }

// allRepositoryCalls はDBにアクセスする全リポジトリメソッドを、DBへ到達する(早期returnしない)引数で呼び出す。
func allRepositoryCalls() []repositoryCall {
	isDraft := true
	noop := func(RespondentDetail, bool) error { return nil }

	return []repositoryCall{
		{"InsertAdministrators", func(ctx context.Context) error {
			return administratorImpl.InsertAdministrators(ctx, 1, []string{userOne})
		}},
		{"DeleteAdministrators", func(ctx context.Context) error { return administratorImpl.DeleteAdministrators(ctx, 1) }},
		{"GetAdministrators", func(ctx context.Context) error {
			return ignoreValue(administratorImpl.GetAdministrators(ctx, []int{1}))
		}},
		{"CheckQuestionnaireAdmin", func(ctx context.Context) error {
			return ignoreValue(administratorImpl.CheckQuestionnaireAdmin(ctx, userOne, 1))
		}},
		{"InsertAdministratorUsers", func(ctx context.Context) error {
			return administratorUserImpl.InsertAdministratorUsers(ctx, 1, []string{userOne})
		}},
		{"DeleteAdministratorUsers", func(ctx context.Context) error { return administratorUserImpl.DeleteAdministratorUsers(ctx, 1) }},
		{"GetAdministratorUsers", func(ctx context.Context) error {
			return ignoreValue(administratorUserImpl.GetAdministratorUsers(ctx, []int{1}))
		}},
		{"InsertAdministratorGroups", func(ctx context.Context) error {
			return administratorGroupImpl.InsertAdministratorGroups(ctx, 1, []uuid.UUID{groupOne})
		}},
		{"DeleteAdministratorGroups", func(ctx context.Context) error {
			return administratorGroupImpl.DeleteAdministratorGroups(ctx, 1)
		}},
		{"GetAdministratorGroups", func(ctx context.Context) error {
			return ignoreValue(administratorGroupImpl.GetAdministratorGroups(ctx, []int{1}))
		}},
		{"InsertTargets", func(ctx context.Context) error { return targetImpl.InsertTargets(ctx, 1, []string{userOne}) }},
		{"DeleteTargets", func(ctx context.Context) error { return targetImpl.DeleteTargets(ctx, 1) }},
		{"GetTargets", func(ctx context.Context) error { return ignoreValue(targetImpl.GetTargets(ctx, []int{1})) }},
		{"IsTargetingMe", func(ctx context.Context) error { return ignoreValue(targetImpl.IsTargetingMe(ctx, 1, userOne)) }},
		{"GetTargetsCancelStatus", func(ctx context.Context) error {
			return ignoreValue(targetImpl.GetTargetsCancelStatus(ctx, 1, []string{userOne}))
		}},
		{"UpdateTargetsCancelStatus", func(ctx context.Context) error {
			return targetImpl.UpdateTargetsCancelStatus(ctx, 1, []string{userOne}, true)
		}},
		{"InsertTargetUsers", func(ctx context.Context) error { return targetUserImpl.InsertTargetUsers(ctx, 1, []string{userOne}) }},
		{"DeleteTargetUsers", func(ctx context.Context) error { return targetUserImpl.DeleteTargetUsers(ctx, 1) }},
		{"GetTargetUsers", func(ctx context.Context) error { return ignoreValue(targetUserImpl.GetTargetUsers(ctx, []int{1})) }},
		{"InsertTargetGroups", func(ctx context.Context) error {
			return targetGroupImpl.InsertTargetGroups(ctx, 1, []uuid.UUID{groupOne})
		}},
		{"DeleteTargetGroups", func(ctx context.Context) error { return targetGroupImpl.DeleteTargetGroups(ctx, 1) }},
		{"GetTargetGroups", func(ctx context.Context) error {
			return ignoreValue(targetGroupImpl.GetTargetGroups(ctx, []int{1}))
		}},
		{"InsertOption", func(ctx context.Context) error { return optionImpl.InsertOption(ctx, 1, 1, "option") }},
		{"UpdateOptions", func(ctx context.Context) error { return optionImpl.UpdateOptions(ctx, []string{"a", "b"}, 1) }},
		{"DeleteOptions", func(ctx context.Context) error { return optionImpl.DeleteOptions(ctx, 1) }},
		{"GetOptions", func(ctx context.Context) error { return ignoreValue(optionImpl.GetOptions(ctx, []int{1})) }},
		{"InsertScaleLabel", func(ctx context.Context) error {
			return scaleLabelImpl.InsertScaleLabel(ctx, 1, ScaleLabels{ScaleMin: 1, ScaleMax: 5})
		}},
		{"UpdateScaleLabel", func(ctx context.Context) error {
			return scaleLabelImpl.UpdateScaleLabel(ctx, 1, ScaleLabels{ScaleMin: 1, ScaleMax: 5})
		}},
		{"DeleteScaleLabel", func(ctx context.Context) error { return scaleLabelImpl.DeleteScaleLabel(ctx, 1) }},
		{"GetScaleLabels", func(ctx context.Context) error { return ignoreValue(scaleLabelImpl.GetScaleLabels(ctx, []int{1})) }},
		{"InsertValidation", func(ctx context.Context) error {
			return validationImpl.InsertValidation(ctx, 1, Validations{MinBound: "0", MaxBound: "10"})
		}},
		{"UpdateValidation", func(ctx context.Context) error {
			return validationImpl.UpdateValidation(ctx, 1, Validations{MinBound: "0", MaxBound: "10"})
		}},
		{"DeleteValidation", func(ctx context.Context) error { return validationImpl.DeleteValidation(ctx, 1) }},
		{"GetValidations", func(ctx context.Context) error { return ignoreValue(validationImpl.GetValidations(ctx, []int{1})) }},
		{"InsertQuestion", func(ctx context.Context) error {
			return ignoreValue(questionImpl.InsertQuestion(ctx, 1, 1, 1, "Text", "title", "description", true))
		}},
		{"UpdateQuestion", func(ctx context.Context) error {
			return questionImpl.UpdateQuestion(ctx, 1, 1, 1, "Text", "title", "description", true, 1)
		}},
		{"DeleteQuestion", func(ctx context.Context) error { return questionImpl.DeleteQuestion(ctx, 1) }},
		{"GetQuestions", func(ctx context.Context) error { return ignoreValue(questionImpl.GetQuestions(ctx, 1)) }},
		{"CheckQuestionAdmin", func(ctx context.Context) error {
			return ignoreValue(questionImpl.CheckQuestionAdmin(ctx, userOne, 1))
		}},
		{"CheckQuestionNum", func(ctx context.Context) error { return ignoreValue(questionImpl.CheckQuestionNum(ctx, 1, 1)) }},
		{"InsertResponses", func(ctx context.Context) error {
			return responseImpl.InsertResponses(ctx, 1, []*ResponseMeta{{QuestionID: 1, Data: "body"}})
		}},
		{"DeleteResponse", func(ctx context.Context) error { return responseImpl.DeleteResponse(ctx, 1) }},
		{"DeleteResponsesByResponseIDs", func(ctx context.Context) error {
			return responseImpl.DeleteResponsesByResponseIDs(ctx, []int{1})
		}},
		{"InsertRespondent", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.InsertRespondent(ctx, userOne, 1, null.Time{}))
		}},
		{"UpdateSubmittedAt", func(ctx context.Context) error { return respondentImpl.UpdateSubmittedAt(ctx, 1) }},
		{"UpdateModifiedAt", func(ctx context.Context) error { return respondentImpl.UpdateModifiedAt(ctx, 1) }},
		{"DeleteRespondent", func(ctx context.Context) error { return respondentImpl.DeleteRespondent(ctx, 1) }},
		{"DeleteRespondentsByQuestionnaireID", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.DeleteRespondentsByQuestionnaireID(ctx, 1))
		}},
		{"GetRespondent", func(ctx context.Context) error { return ignoreValue(respondentImpl.GetRespondent(ctx, 1)) }},
		{"LockRespondentForUpdate", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.LockRespondentForUpdate(ctx, 1))
		}},
		{"GetRespondentInfos", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.GetRespondentInfos(ctx, userOne, 1))
		}},
		{"GetRespondentDetail", func(ctx context.Context) error { return ignoreValue(respondentImpl.GetRespondentDetail(ctx, 1)) }},
		{"GetRespondentDetails", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.GetRespondentDetails(ctx, 1, userOne, usecase.ResponseFilter{}))
		}},
		{"StreamRespondentDetails", func(ctx context.Context) error {
			return respondentImpl.StreamRespondentDetails(ctx, 1, userOne, usecase.ResponseFilter{}, noop)
		}},
		{"GetMyResponseGroups", func(ctx context.Context) error {
			_, _, err := respondentImpl.GetMyResponseGroups(ctx, userOne, nil, &isDraft, 1)
			return err
		}},
		{"GetRespondentsUserIDs", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.GetRespondentsUserIDs(ctx, []int{1}))
		}},
		{"GetNotAllRespondedQuestionnaireIDs", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.GetNotAllRespondedQuestionnaireIDs(ctx, []int{1}))
		}},
		{"GetMyResponseIDs", func(ctx context.Context) error {
			return ignoreValue(respondentImpl.GetMyResponseIDs(ctx, usecase.ResponseSortDefault, userOne, []int{1}, &isDraft))
		}},
		{"CheckRespondent", func(ctx context.Context) error { return ignoreValue(respondentImpl.CheckRespondent(ctx, userOne, 1)) }},
		{"InsertQuestionnaire", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.InsertQuestionnaire(ctx, "title", "description", null.Time{}, "public", true, false, false))
		}},
		{"UpdateQuestionnaire", func(ctx context.Context) error {
			return questionnaireImpl.UpdateQuestionnaire(ctx, "title", "description", null.Time{}, "public", 1, true, false, false)
		}},
		{"LockQuestionnaireForUpdate", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.LockQuestionnaireForUpdate(ctx, 1))
		}},
		{"UpdateQuestionnaireLimit", func(ctx context.Context) error {
			return questionnaireImpl.UpdateQuestionnaireLimit(ctx, 1, null.TimeFrom(time.Now()))
		}},
		{"DeleteQuestionnaire", func(ctx context.Context) error { return questionnaireImpl.DeleteQuestionnaire(ctx, 1) }},
		{"GetQuestionnaires", func(ctx context.Context) error {
			_, err := questionnaireImpl.GetQuestionnaires(ctx, usecase.QuestionnaireSearch{UserID: userOne, PageNum: 1})
			return err
		}},
		{"GetAdminQuestionnaires", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetAdminQuestionnaires(ctx, userOne))
		}},
		{"GetQuestionnaireInfo", func(ctx context.Context) error {
			_, err := questionnaireImpl.GetQuestionnaireInfo(ctx, 1)
			return err
		}},
		{"GetTargettedQuestionnaires", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetTargettedQuestionnaires(ctx, userOne, "", usecase.QuestionnaireSortDefault))
		}},
		{"GetQuestionnairesInfoForReminder", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetQuestionnairesInfoForReminder(ctx))
		}},
		{"GetQuestionnaireLimit", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetQuestionnaireLimit(ctx, 1))
		}},
		{"GetQuestionnaireLimitByResponseID", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetQuestionnaireLimitByResponseID(ctx, 1))
		}},
		{"GetResponseReadPrivilegeInfoByResponseID", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetResponseReadPrivilegeInfoByResponseID(ctx, userOne, 1))
		}},
		{"GetResponseReadPrivilegeInfoByQuestionnaireID", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetResponseReadPrivilegeInfoByQuestionnaireID(ctx, userOne, 1))
		}},
		{"GetResponseIsAnonymousByQuestionnaireID", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetResponseIsAnonymousByQuestionnaireID(ctx, 1))
		}},
		{"GetQuestionnaireIsPublished", func(ctx context.Context) error {
			return ignoreValue(questionnaireImpl.GetQuestionnaireIsPublished(ctx, 1))
		}},
		{"GetReminderTarget", func(ctx context.Context) error {
			return ignoreValue(NewReminderTarget().GetReminderTarget(ctx, 1, userOne))
		}},
		{"GetReminderTargets", func(ctx context.Context) error {
			return ignoreValue(NewReminderTarget().GetReminderTargets(ctx, 1))
		}},
		{"UpsertReminderTarget", func(ctx context.Context) error {
			return NewReminderTarget().UpsertReminderTarget(ctx, 1, userOne, true)
		}},
		{"DeleteReminderTargets", func(ctx context.Context) error {
			return NewReminderTarget().DeleteReminderTargets(ctx, 1)
		}},
		{"InsertIdempotencyKey", func(ctx context.Context) error {
			return ignoreValue(NewIdempotencyKey().InsertIdempotencyKey(ctx, userOne, "scope", "key", "hash"))
		}},
		{"SetIdempotencyKeyResource", func(ctx context.Context) error {
			return NewIdempotencyKey().SetIdempotencyKeyResource(ctx, 1, 1)
		}},
		{"GetIdempotencyKey", func(ctx context.Context) error {
			return ignoreValue(NewIdempotencyKey().GetIdempotencyKey(ctx, userOne, "scope", "key"))
		}},
		{"DeleteExpiredIdempotencyKeys", func(ctx context.Context) error {
			return ignoreValue(NewIdempotencyKey().DeleteExpiredIdempotencyKeys(ctx))
		}},
	}
}

// TestRepositoryRejectsInvalidTransaction はctxに不正なトランザクションが入っている場合、
// どのリポジトリもDBへアクセスせずErrInvalidTxを返すことを確認する。
func TestRepositoryRejectsInvalidTransaction(t *testing.T) {
	t.Parallel()

	ctx := context.WithValue(context.Background(), txKey, "not a *gorm.DB")
	for _, tc := range allRepositoryCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.ErrorIs(t, tc.call(ctx), ErrInvalidTx)
		})
	}
}

// TestRepositoryPropagatesQueryFailure はDBへのクエリが失敗した場合(ここではctxのキャンセル)、
// どのリポジトリもエラーを握りつぶしたり別のエラー(not foundなど)にすり替えたりせず、原因を辿れる形で返すことを確認する。
func TestRepositoryPropagatesQueryFailure(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range allRepositoryCalls() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.call(ctx)
			assert.ErrorIs(t, err, context.Canceled)
			assert.False(t, errors.Is(err, ErrRecordNotFound), "query failure must not be reported as not found")
		})
	}
}

// TestGetQuestionnairesReportsDeadlineExceeded は一覧取得がタイムアウトした場合に
// 呼び出し側が判別できる ErrDeadlineExceeded を返すことを確認する。
func TestGetQuestionnairesReportsDeadlineExceeded(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	_, err := questionnaireImpl.GetQuestionnaires(ctx, usecase.QuestionnaireSearch{UserID: userOne, PageNum: 1})
	assert.ErrorIs(t, err, ErrDeadlineExceeded)
}

// TestTransactionDo はトランザクション内の処理結果に応じてコミット/ロールバックされることを確認する。
func TestTransactionDo(t *testing.T) {
	t.Parallel()

	errAbort := errors.New("abort")
	tests := []struct {
		name       string
		txOption   *sql.TxOptions
		fail       bool
		wantExists bool
	}{
		{name: "default options commit", txOption: nil, fail: false, wantExists: true},
		{name: "default options rollback", txOption: nil, fail: true, wantExists: false},
		{name: "explicit options commit", txOption: &sql.TxOptions{Isolation: sql.LevelReadCommitted}, fail: false, wantExists: true},
		{name: "explicit options rollback", txOption: &sql.TxOptions{Isolation: sql.LevelReadCommitted}, fail: true, wantExists: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			var questionnaireID int
			err := NewTransaction().Do(ctx, tc.txOption, func(ctx context.Context) error {
				var err error
				questionnaireID, err = questionnaireImpl.InsertQuestionnaire(ctx, "transaction test", "", null.Time{}, "public", true, false, false)
				if err != nil {
					return err
				}
				if tc.fail {
					return errAbort
				}
				return nil
			})
			if tc.fail {
				assert.ErrorIs(t, err, errAbort, "the callback error must be returned as is")
			} else {
				assert.NoError(t, err)
			}

			_, err = questionnaireImpl.GetQuestionnaireLimit(ctx, questionnaireID)
			if tc.wantExists {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrRecordNotFound)
			}
		})
	}
}

// TestTransactionDoHonorsContext は打ち切られたリクエストのトランザクションが、
// 接続を取りに行かずにエラーで終わることを確認する
func TestTransactionDoHonorsContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, txOption := range []*sql.TxOptions{nil, {ReadOnly: true}} {
		called := false
		err := NewTransaction().Do(ctx, txOption, func(context.Context) error {
			called = true
			return nil
		})
		assert.ErrorIs(t, err, context.Canceled)
		assert.False(t, called)
	}
}
