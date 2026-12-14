package model

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// openScratchDatabase テスト用に空のデータベースを作成して接続する
func openScratchDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	name := fmt.Sprintf("migration_%d", time.Now().UnixNano())
	require.NoError(t, db.Exec("CREATE DATABASE "+name).Error)
	t.Cleanup(func() {
		assert.NoError(t, db.Exec("DROP DATABASE "+name).Error)
	})

	t.Setenv("MARIADB_DATABASE", name)
	dsn, err := dsnFromEnv("")
	require.NoError(t, err)

	conn, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Discard})
	require.NoError(t, err)
	sqlDB, err := conn.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	// Set はチェーン用のインスタンスを返すため、使い回せるよう Session にしておく
	return conn.Set("gorm:table_options", tableOptions).Session(&gorm.Session{})
}

func execAll(t *testing.T, conn *gorm.DB, statements ...string) {
	t.Helper()
	for _, statement := range statements {
		require.NoError(t, conn.Exec(statement).Error, statement)
	}
}

// legacyV2Schema v3 移行前 (Migrations() が空で InitSchema のみだった頃) のスキーマ
var legacyV2Schema = []string{
	`CREATE TABLE migrations (id varchar(255) NOT NULL, PRIMARY KEY (id))`,
	`INSERT INTO migrations (id) VALUES ('SCHEMA_INIT')`,
	`CREATE TABLE questionnaires (
		id int(11) NOT NULL AUTO_INCREMENT,
		title char(50) NOT NULL,
		description text NOT NULL,
		res_time_limit TIMESTAMP NULL DEFAULT NULL,
		deleted_at TIMESTAMP NULL DEFAULT NULL,
		res_shared_to char(30) NOT NULL DEFAULT 'administrators',
		created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
		modified_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
		is_published boolean DEFAULT false,
		PRIMARY KEY (id)
	)`,
	`CREATE TABLE question (
		id int(11) NOT NULL AUTO_INCREMENT,
		questionnaire_id int(11) NOT NULL,
		page_num int(11) NOT NULL,
		question_num int(11) NOT NULL,
		type char(20) NOT NULL,
		body text DEFAULT NULL,
		is_required tinyint(4) NOT NULL DEFAULT 0,
		deleted_at TIMESTAMP NULL DEFAULT NULL,
		created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (id)
	)`,
	`CREATE TABLE respondents (
		response_id int(11) NOT NULL AUTO_INCREMENT,
		questionnaire_id int(11) NOT NULL,
		user_traqid varchar(32) DEFAULT NULL,
		modified_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
		submitted_at TIMESTAMP NULL DEFAULT NULL,
		deleted_at TIMESTAMP NULL DEFAULT NULL,
		PRIMARY KEY (response_id)
	)`,
	`CREATE TABLE response (
		response_id int(11) NOT NULL,
		question_id int(11) NOT NULL,
		body text DEFAULT NULL,
		modified_at timestamp NOT NULL,
		deleted_at TIMESTAMP NULL DEFAULT NULL
	)`,
	`CREATE TABLE administrators (
		questionnaire_id int(11) NOT NULL,
		user_traqid varchar(32) NOT NULL,
		PRIMARY KEY (questionnaire_id, user_traqid)
	)`,
	`CREATE TABLE targets (
		questionnaire_id int(11) NOT NULL AUTO_INCREMENT,
		user_traqid varchar(32) NOT NULL,
		PRIMARY KEY (questionnaire_id, user_traqid)
	)`,
	`CREATE TABLE options (
		id int(11) NOT NULL AUTO_INCREMENT,
		question_id int(11) NOT NULL,
		option_num int(11) NOT NULL,
		body text DEFAULT NULL,
		PRIMARY KEY (id)
	)`,
	`CREATE TABLE scale_labels (
		question_id int(11) NOT NULL AUTO_INCREMENT,
		scale_label_right text DEFAULT NULL,
		scale_label_left text DEFAULT NULL,
		scale_min int(11) DEFAULT NULL,
		scale_max int(11) DEFAULT NULL,
		PRIMARY KEY (question_id)
	)`,
	`CREATE TABLE validations (
		question_id int(11) NOT NULL,
		regex_pattern text DEFAULT NULL,
		min_bound text DEFAULT NULL,
		max_bound text DEFAULT NULL,
		PRIMARY KEY (question_id)
	)`,
}

// legacyV2Data アンケート1は公開中、アンケート2は論理削除済み
var legacyV2Data = []string{
	`INSERT INTO questionnaires (id, title, description, res_shared_to, is_published, deleted_at) VALUES
		(1, 'active', 'active questionnaire', 'public', true, NULL),
		(2, 'deleted', 'deleted questionnaire', 'public', true, CURRENT_TIMESTAMP)`,
	`INSERT INTO question (id, questionnaire_id, page_num, question_num, type, body, is_required) VALUES
		(1, 1, 1, 1, 'Text', 'text question', true),
		(2, 1, 1, 2, 'MultipleChoice', 'choice question', false),
		(3, 2, 1, 1, 'Text', 'question of deleted questionnaire', false)`,
	`INSERT INTO respondents (response_id, questionnaire_id, user_traqid, submitted_at) VALUES
		(1, 1, 'mazrean', CURRENT_TIMESTAMP),
		(2, 2, 'ryoha', CURRENT_TIMESTAMP)`,
	`INSERT INTO response (response_id, question_id, body, modified_at) VALUES
		(1, 1, 'hello', CURRENT_TIMESTAMP),
		(1, 1, '', CURRENT_TIMESTAMP),
		(1, 2, '', CURRENT_TIMESTAMP),
		(2, 3, 'answer to deleted questionnaire', CURRENT_TIMESTAMP)`,
	`INSERT INTO administrators (questionnaire_id, user_traqid) VALUES (1, 'mazrean'), (2, 'ryoha')`,
	`INSERT INTO targets (questionnaire_id, user_traqid) VALUES (1, 'ryoha'), (2, 'mazrean')`,
	`INSERT INTO options (id, question_id, option_num, body) VALUES (1, 2, 1, 'choice'), (2, 3, 1, 'deleted choice')`,
	`INSERT INTO scale_labels (question_id, scale_min, scale_max) VALUES (3, 1, 5)`,
	`INSERT INTO validations (question_id, regex_pattern) VALUES (1, '^.{0,10}$'), (2, '^[a-z]+$')`,
}

type columnDefinition struct {
	TableName     string
	ColumnName    string
	ColumnType    string
	IsNullable    string
	ColumnDefault *string
}

func columnDefinitions(t *testing.T, conn *gorm.DB) []columnDefinition {
	t.Helper()
	var columns []columnDefinition
	require.NoError(t, conn.Raw(`
		SELECT table_name, column_name, column_type, is_nullable, column_default
		FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name <> 'migrations'
		ORDER BY table_name, column_name`).Scan(&columns).Error)
	return columns
}

func TestMigrateFromLegacyV2Schema(t *testing.T) {
	legacy := openScratchDatabase(t)
	execAll(t, legacy, legacyV2Schema...)
	execAll(t, legacy, legacyV2Data...)

	initialized, err := migrate(legacy)
	require.NoError(t, err)
	assert.False(t, initialized, "existing schema must be migrated, not re-initialized")

	t.Run("schema matches a fresh install", func(t *testing.T) {
		fresh := openScratchDatabase(t)
		initialized, err := migrate(fresh)
		require.NoError(t, err)
		require.True(t, initialized)

		assert.Equal(t, columnDefinitions(t, fresh), columnDefinitions(t, legacy))
	})

	t.Run("response table is renamed", func(t *testing.T) {
		assert.False(t, legacy.Migrator().HasTable("response"))
		assert.True(t, legacy.Migrator().HasTable(&Responses{}))
	})

	t.Run("metrics indexes are created", func(t *testing.T) {
		for _, idx := range []struct {
			model any
			name  string
		}{
			{&Questionnaires{}, "idx_questionnaires_deleted_at"},
			{&Questions{}, "idx_question_metrics"},
			{&Respondents{}, "idx_respondents_user_deleted_qid"},
			{&Respondents{}, "idx_respondents_qid_user_deleted_submitted"},
			{&Responses{}, "idx_responses_deleted_at"},
			{&Administrators{}, "idx_administrators_user_traqid"},
			{&Targets{}, "idx_targets_user_traqid"},
		} {
			assert.True(t, legacy.Migrator().HasIndex(idx.model, idx.name), idx.name)
		}
	})

	t.Run("idempotency keys are unique per user, scope and key", func(t *testing.T) {
		assert.True(t, legacy.Migrator().HasIndex(&IdempotencyKeys{}, "idx_idempotency_keys_user_scope_key"))
	})

	t.Run("targets and administrators are copied to user tables", func(t *testing.T) {
		var targetUsers []TargetUsers
		require.NoError(t, legacy.Find(&targetUsers).Error)
		assert.Equal(t, []TargetUsers{{QuestionnaireID: 1, UserTraqid: userTwo}}, targetUsers)

		var administratorUsers []AdministratorUsers
		require.NoError(t, legacy.Find(&administratorUsers).Error)
		assert.Equal(t, []AdministratorUsers{{QuestionnaireID: 1, UserTraqid: userOne}}, administratorUsers)
	})

	t.Run("empty non-choice responses are removed", func(t *testing.T) {
		type responseRow struct {
			ResponseID int
			QuestionID int
			Body       string
		}
		var responses []responseRow
		require.NoError(t, legacy.Table("responses").Order("question_id, body").Find(&responses).Error)
		assert.Equal(t, []responseRow{
			{ResponseID: 1, QuestionID: 1, Body: "hello"},
			{ResponseID: 1, QuestionID: 2, Body: ""},
		}, responses)
	})

	t.Run("data of soft-deleted questionnaires is removed", func(t *testing.T) {
		// アンケート2 と、その質問 (id=3) に紐づく行が残っていないこと
		for _, tc := range []struct {
			table, column string
			deletedID     int
		}{
			{"respondents", "questionnaire_id", 2},
			{"question", "questionnaire_id", 2},
			{"targets", "questionnaire_id", 2},
			{"target_users", "questionnaire_id", 2},
			{"administrators", "questionnaire_id", 2},
			{"administrator_users", "questionnaire_id", 2},
			{"responses", "question_id", 3},
			{"options", "question_id", 3},
			{"scale_labels", "question_id", 3},
			{"validations", "question_id", 3},
		} {
			var count int64
			require.NoError(t, legacy.Table(tc.table).Where(tc.column+" = ?", tc.deletedID).Count(&count).Error)
			assert.Zero(t, count, tc.table)
		}
	})

	t.Run("legacy max length regex is backfilled", func(t *testing.T) {
		var validations []Validations
		require.NoError(t, legacy.Order("question_id").Find(&validations).Error)
		require.Len(t, validations, 2)
		assert.Equal(t, int64(10), validations[0].MaxLength.ValueOrZero())
		assert.False(t, validations[1].MaxLength.Valid, "non legacy regex must not be converted")
	})

	t.Run("existing questionnaire keeps its values and accepts long titles", func(t *testing.T) {
		var questionnaire Questionnaires
		require.NoError(t, legacy.First(&questionnaire, 1).Error)
		assert.Equal(t, "active", questionnaire.Title)
		assert.True(t, questionnaire.IsPublished)
		assert.False(t, questionnaire.IsAnonymous)

		longTitle := strings.Repeat("あ", 1024)
		require.NoError(t, legacy.Model(&questionnaire).Update("title", longTitle).Error)
		require.NoError(t, legacy.First(&questionnaire, 1).Error)
		assert.Equal(t, longTitle, questionnaire.Title)
	})

	t.Run("migrating again is a no-op", func(t *testing.T) {
		before := columnDefinitions(t, legacy)
		initialized, err := migrate(legacy)
		require.NoError(t, err)
		assert.False(t, initialized)
		assert.Equal(t, before, columnDefinitions(t, legacy))
	})
}

// v3 以降に新規作成された DB は、当時のモデル定義の誤り
// (responses.modified_at の既定値なし、administrator_groups.group_id が varchar) を引き継いでいる。
// 移行後は現在の新規作成と同じスキーマになり、既存の行も保たれることを確認する。
func TestMigrateFixesSchemaDriftOfEarlierFreshInstalls(t *testing.T) {
	fresh := openScratchDatabase(t)
	_, err := migrate(fresh)
	require.NoError(t, err)
	want := columnDefinitions(t, fresh)

	earlier := openScratchDatabase(t)
	_, err = migrate(earlier)
	require.NoError(t, err)
	groupID := uuid.New()
	questionnaire := Questionnaires{Title: "drift", ResSharedTo: "administrators"}
	require.NoError(t, earlier.Create(&questionnaire).Error)
	execAll(t, earlier,
		`ALTER TABLE responses MODIFY COLUMN modified_at timestamp NOT NULL`,
		`ALTER TABLE administrator_groups MODIFY COLUMN group_id varchar(36) NOT NULL`,
		`DELETE FROM migrations WHERE id = '3.3_schema_drift'`,
		`INSERT INTO administrator_groups (questionnaire_id, group_id) VALUES (`+strconv.Itoa(questionnaire.ID)+`, '`+groupID.String()+`')`,
	)
	require.NotEqual(t, want, columnDefinitions(t, earlier), "precondition: the earlier schema differs")

	initialized, err := migrate(earlier)
	require.NoError(t, err)
	assert.False(t, initialized)
	assert.Equal(t, want, columnDefinitions(t, earlier))

	var groups []AdministratorGroups
	require.NoError(t, earlier.Find(&groups).Error)
	assert.Equal(t, []AdministratorGroups{{QuestionnaireID: questionnaire.ID, GroupID: groupID}}, groups)

	t.Run("responses inserted without modified_at get the current time", func(t *testing.T) {
		question := Questions{QuestionnaireID: questionnaire.ID, Type: "Text", Body: "q"}
		require.NoError(t, earlier.Create(&question).Error)
		respondent := Respondents{QuestionnaireID: questionnaire.ID, UserTraqid: userOne}
		require.NoError(t, earlier.Create(&respondent).Error)
		// アプリを経由しない書き込み (BeforeCreate が働かない) でも既定値が入ること
		execAll(t, earlier, fmt.Sprintf(`INSERT INTO responses (response_id, question_id, body) VALUES (%d, %d, 'x')`, respondent.ResponseID, question.ID))
		// DB とアプリのタイムゾーン設定に左右されないよう、経過秒数は DB 側で計算する
		var elapsed int64
		require.NoError(t, earlier.Raw(`SELECT TIMESTAMPDIFF(SECOND, modified_at, CURRENT_TIMESTAMP) FROM responses WHERE response_id = ?`, respondent.ResponseID).Scan(&elapsed).Error)
		assert.GreaterOrEqual(t, elapsed, int64(0))
		assert.Less(t, elapsed, int64(60))
	})
}

func TestMemberCollations(t *testing.T) {
	conn := openScratchDatabase(t)
	_, err := migrate(conn)
	require.NoError(t, err)
	check := func(want int) {
		t.Helper()
		var count int
		require.NoError(t, conn.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME IN
			('target_users','administrator_users','target_groups','administrator_groups','administrators','respondents','targets')
			AND COLUMN_NAME IN ('user_traqid','group_id') AND COLLATION_NAME = 'utf8mb4_unicode_ci'`).Scan(&count).Error)
		require.Equal(t, want, count)
	}
	check(7)
	for _, table := range []string{"target_users", "administrator_users", "target_groups", "administrator_groups"} {
		execAll(t, conn, "ALTER TABLE "+table+" CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci")
	}
	q := Questionnaires{Title: "collation", ResSharedTo: "administrators"}
	require.NoError(t, conn.Create(&q).Error)
	execAll(t, conn, "DELETE FROM migrations WHERE id = '3.5_member_collations'")
	require.NoError(t, conn.Exec("INSERT INTO administrator_users (questionnaire_id,user_traqid) VALUES (?, 'ß'), (?, 'ss')", q.ID, q.ID).Error)
	var members []struct{ Kind, Value string }
	load := func() error {
		return conn.Raw(questionnaireMembersQuery, q.ID, q.ID, q.ID, q.ID, q.ID, q.ID).Scan(&members).Error
	}
	require.ErrorContains(t, load(), "1271")
	_, err = migrate(conn)
	require.ErrorContains(t, err, "primary key collision in administrator_users")
	check(3)
	execAll(t, conn, "DELETE FROM administrator_users WHERE user_traqid = 'ss'")
	_, err = migrate(conn)
	require.NoError(t, err)
	check(7)
	require.NoError(t, load())
	require.Len(t, members, 1)
	assert.Equal(t, "ß", members[0].Value)

	// 旧版で新規構築した DB では、未回答者の判定に使う targets も general_ci。
	for _, table := range []string{"target_users", "administrator_users", "target_groups", "administrator_groups", "targets", "administrators", "respondents"} {
		execAll(t, conn, "ALTER TABLE "+table+" CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci")
	}
	execAll(t, conn, "DELETE FROM migrations WHERE id = '3.5_member_collations'")
	_, err = migrate(conn)
	require.NoError(t, err)
	check(7)
	require.NoError(t, load())
}
