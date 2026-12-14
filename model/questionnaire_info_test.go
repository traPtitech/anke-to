package model

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ctxCountingQueries は、発行した SELECT の数を数える DB 接続を ctx に入れて返す
func ctxCountingQueries(t *testing.T) (context.Context, *int) {
	t.Helper()

	sqlDB, err := db.DB()
	require.NoError(t, err)
	conn, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB, SkipInitializeWithVersion: true}), &gorm.Config{
		Logger: logger.Discard,
	})
	require.NoError(t, err)

	count := 0
	require.NoError(t, conn.Callback().Query().Before("gorm:query").Register("test:count", func(*gorm.DB) { count++ }))
	return context.WithValue(context.Background(), txKey, conn), &count
}

func TestGetQuestionnaireInfoMembers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "members", "", null.Time{}, "public", true, false, true)
	require.NoError(t, err)

	targetGroup, adminGroup := uuid.New(), uuid.New()
	require.NoError(t, targetImpl.InsertTargets(ctx, questionnaireID, []string{userTwo, userOne}))
	require.NoError(t, targetUserImpl.InsertTargetUsers(ctx, questionnaireID, []string{userOne}))
	require.NoError(t, targetGroupImpl.InsertTargetGroups(ctx, questionnaireID, []uuid.UUID{targetGroup}))
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userThree, userOne}))
	require.NoError(t, administratorUserImpl.InsertAdministratorUsers(ctx, questionnaireID, []string{userThree}))
	require.NoError(t, administratorGroupImpl.InsertAdministratorGroups(ctx, questionnaireID, []uuid.UUID{adminGroup}))
	// 同じ人の複数回の回答は重複して数え、未提出の回答は含めない
	for _, submitted := range []null.Time{null.TimeFrom(time.Now()), null.TimeFrom(time.Now()), {}} {
		_, err = respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, submitted)
		require.NoError(t, err)
	}

	countingCtx, queries := ctxCountingQueries(t)
	questionnaire, targets, targetUsers, targetGroups, admins, adminUsers, adminGroups, respondents, err := questionnaireImpl.GetQuestionnaireInfo(countingCtx, questionnaireID)
	require.NoError(t, err)

	// アンケート本体、Preload する対象者、それ以外の一覧のまとめ取りの3回で済ませる
	assert.Equal(t, 3, *queries)
	assert.Equal(t, questionnaireID, questionnaire.ID)
	assert.ElementsMatch(t, []string{userOne, userTwo}, targets)
	assert.Len(t, questionnaire.Targets, 2)
	assert.Equal(t, []string{userOne}, targetUsers)
	assert.Equal(t, []uuid.UUID{targetGroup}, targetGroups)
	assert.Equal(t, []string{userOne, userThree}, admins)
	assert.Equal(t, []string{userThree}, adminUsers)
	assert.Equal(t, []uuid.UUID{adminGroup}, adminGroups)
	assert.Equal(t, []string{userTwo, userTwo}, respondents)
}

func TestGetQuestionnaireInfoRejectsBrokenGroupID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	for _, table := range []string{"target_groups", "administrator_groups"} {
		t.Run(table, func(t *testing.T) {
			t.Parallel()

			questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "broken group", "", null.Time{}, "public", true, false, false)
			require.NoError(t, err)
			require.NoError(t, db.Exec("INSERT INTO "+table+" (questionnaire_id, group_id) VALUES (?, ?)", questionnaireID, "not-a-uuid").Error)

			_, _, _, _, _, _, _, _, err = questionnaireImpl.GetQuestionnaireInfo(ctx, questionnaireID)
			assert.ErrorContains(t, err, "not-a-uuid")
		})
	}
}

// 本番の表は照合順序が揃っていない。表ごとに照合順序が違っても一覧をまとめて取れることを確かめる。
// 表の定義を書き換えるので並列にせず、終わったら元に戻す (並列のテストはこのテストの後に走る)
func TestGetQuestionnaireInfoMixedCollations(t *testing.T) {
	ctx := context.Background()
	for _, table := range []string{"target_users", "administrator_groups", "respondents"} {
		require.NoError(t, db.Exec("ALTER TABLE "+table+" CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error)
		t.Cleanup(func() {
			require.NoError(t, db.Exec("ALTER TABLE "+table+" CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci").Error)
		})
	}

	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "mixed collations", "", null.Time{}, "public", true, false, false)
	require.NoError(t, err)
	adminGroup := uuid.New()
	require.NoError(t, targetUserImpl.InsertTargetUsers(ctx, questionnaireID, []string{userOne}))
	require.NoError(t, administratorImpl.InsertAdministrators(ctx, questionnaireID, []string{userThree}))
	require.NoError(t, administratorGroupImpl.InsertAdministratorGroups(ctx, questionnaireID, []uuid.UUID{adminGroup}))
	_, err = respondentImpl.InsertRespondent(ctx, userTwo, questionnaireID, null.TimeFrom(time.Now()))
	require.NoError(t, err)

	_, _, targetUsers, _, admins, _, adminGroups, respondents, err := questionnaireImpl.GetQuestionnaireInfo(ctx, questionnaireID)
	require.NoError(t, err)
	assert.Equal(t, []string{userOne}, targetUsers)
	assert.Equal(t, []string{userThree}, admins)
	assert.Equal(t, []uuid.UUID{adminGroup}, adminGroups)
	assert.Equal(t, []string{userTwo}, respondents)
}
