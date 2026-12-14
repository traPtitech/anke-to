package model

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var errInjected = errors.New("injected failure")

type dbOperation string

const (
	opQuery  dbOperation = "query"
	opCreate dbOperation = "create"
	opUpdate dbOperation = "update"
	opDelete dbOperation = "delete"
)

// ctxFailingOn は、指定したテーブルへの指定した種類の操作だけが失敗するDB接続を ctx に入れて返す。
// 複数のクエリを順に発行するメソッドで、途中の操作が失敗した場合の振る舞いを確かめるために使う。
func ctxFailingOn(t *testing.T, op dbOperation, table string) context.Context {
	t.Helper()

	sqlDB, err := db.DB()
	require.NoError(t, err)
	conn, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB, SkipInitializeWithVersion: true}), &gorm.Config{
		Logger: logger.Discard,
	})
	require.NoError(t, err)

	fail := func(tx *gorm.DB) {
		if tx.Statement.Table == table {
			_ = tx.AddError(errInjected)
		}
	}
	callbacks := conn.Callback()
	switch op {
	case opQuery:
		require.NoError(t, callbacks.Query().Before("gorm:query").Register("test:fail", fail))
	case opCreate:
		require.NoError(t, callbacks.Create().Before("gorm:create").Register("test:fail", fail))
	case opUpdate:
		require.NoError(t, callbacks.Update().Before("gorm:update").Register("test:fail", fail))
	case opDelete:
		require.NoError(t, callbacks.Delete().Before("gorm:delete").Register("test:fail", fail))
	}

	return context.WithValue(context.Background(), txKey, conn)
}

// TestMultiStepOperationsPropagateLaterFailures は複数のクエリからなる操作で、
// 2つ目以降のクエリが失敗しても結果を部分的に返さず、原因を辿れるエラーを返すことを確認する。
func TestMultiStepOperationsPropagateLaterFailures(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "fault injection", "", null.Time{}, "public", true, false, false)
	require.NoError(t, err)
	questionID, err := questionImpl.InsertQuestion(ctx, questionnaireID, 1, 1, "MultipleChoice", "choice", "", false)
	require.NoError(t, err)
	require.NoError(t, optionImpl.UpdateOptions(ctx, []string{"a", "b"}, questionID))
	responseID, err := respondentImpl.InsertRespondent(ctx, userOne, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)
	require.NoError(t, responseImpl.InsertResponses(ctx, responseID, []*ResponseMeta{{QuestionID: questionID, Data: "a"}}))

	streamAll := func(sort string) func(ctx context.Context) error {
		return func(ctx context.Context) error {
			return respondentImpl.StreamRespondentDetails(ctx, questionnaireID, sort, false, "", nil, func(RespondentDetail, bool) error { return nil })
		}
	}
	getQuestionnaireInfo := func(ctx context.Context) error {
		_, _, _, _, _, _, _, _, err := questionnaireImpl.GetQuestionnaireInfo(ctx, questionnaireID)
		return err
	}

	tests := []struct {
		name  string
		op    dbOperation
		table string
		call  func(ctx context.Context) error
	}{
		{"GetQuestionnaireInfo targets", opQuery, "targets", getQuestionnaireInfo},
		{"GetQuestionnaireInfo target users", opQuery, "target_users", getQuestionnaireInfo},
		{"GetQuestionnaireInfo target groups", opQuery, "target_groups", getQuestionnaireInfo},
		{"GetQuestionnaireInfo administrators", opQuery, "administrators", getQuestionnaireInfo},
		{"GetQuestionnaireInfo administrator users", opQuery, "administrator_users", getQuestionnaireInfo},
		{"GetQuestionnaireInfo administrator groups", opQuery, "administrator_groups", getQuestionnaireInfo},
		{"GetQuestionnaireInfo respondents", opQuery, "respondents", getQuestionnaireInfo},
		{"UpdateQuestionnaireLimit update", opUpdate, "questionnaires", func(ctx context.Context) error {
			return questionnaireImpl.UpdateQuestionnaireLimit(ctx, questionnaireID, null.TimeFrom(time.Now().Add(time.Hour)))
		}},
		{"UpdateQuestion update", opUpdate, "question", func(ctx context.Context) error {
			return questionImpl.UpdateQuestion(ctx, questionnaireID, 1, 1, "MultipleChoice", "changed", "", true, questionID)
		}},
		{"UpdateOptions update existing", opUpdate, "options", func(ctx context.Context) error {
			return optionImpl.UpdateOptions(ctx, []string{"changed", "b"}, questionID)
		}},
		{"UpdateOptions create new", opCreate, "options", func(ctx context.Context) error {
			return optionImpl.UpdateOptions(ctx, []string{"a", "b", "c"}, questionID)
		}},
		{"UpdateOptions delete removed", opDelete, "options", func(ctx context.Context) error {
			return optionImpl.UpdateOptions(ctx, []string{"a"}, questionID)
		}},
		{"InsertRespondent duplicate check", opQuery, "respondents", func(ctx context.Context) error {
			_, err := respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, null.TimeFrom(time.Now()))
			return err
		}},
		{"DeleteRespondentsByQuestionnaireID delete", opDelete, "respondents", func(ctx context.Context) error {
			_, err := respondentImpl.DeleteRespondentsByQuestionnaireID(ctx, questionnaireID)
			return err
		}},
		{"GetRespondentDetail questions", opQuery, "question", func(ctx context.Context) error {
			_, err := respondentImpl.GetRespondentDetail(ctx, responseID)
			return err
		}},
		{"StreamRespondentDetails anonymity", opQuery, "questionnaires", streamAll("")},
		{"StreamRespondentDetails questions", opQuery, "question", streamAll("")},
		{"StreamRespondentDetails responses", opQuery, "responses", streamAll("")},
		{"StreamRespondentDetails sorted responses", opQuery, "responses", streamAll("1")},
		{"GetMyResponseGroups questions", opQuery, "question", func(ctx context.Context) error {
			_, _, err := respondentImpl.GetMyResponseGroups(ctx, userOne, []int{questionnaireID}, nil, 1)
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.ErrorIs(t, tc.call(ctxFailingOn(t, tc.op, tc.table)), errInjected)
		})
	}
}
