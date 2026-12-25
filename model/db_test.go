package model

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log"
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	userOne   = "mazrean"
	userTwo   = "ryoha"
	userThree = "YumizSui"
)

var (
	groupOne   = uuid.MustParse("e0ac793f-8c4b-441f-a6d4-a3719e01e99b")
	groupTwo   = uuid.MustParse("d39fb117-8a61-437b-860d-6216bdbec197")
	groupThree = uuid.MustParse("025794c3-2a1c-4647-947c-36e2a150fc47")
)

var (
	administratorImpl      = new(Administrator)
	administratorUserImpl  = new(AdministratorUser)
	administratorGroupImpl = new(AdministratorGroup)
	questionnaireImpl      = new(Questionnaire)
	questionImpl           = new(Question)
	respondentImpl         = new(Respondent)
	responseImpl           = new(Response)
	optionImpl             = new(Option)
	scaleLabelImpl         = new(ScaleLabel)
	validationImpl         = new(Validation)
	targetImpl             = new(Target)
	targetUserImpl         = new(TargetUser)
	targetGroupImpl        = new(TargetGroup)
)

// TestMain テストのmain
func TestMain(m *testing.M) {
	err := EstablishConnection("production")
	if err != nil {
		panic(err)
	}

	_, err = Migrate()
	if err != nil {
		panic(err)
	}

	code := m.Run()

	os.Exit(code)
}

func TestDSNFromEnv(t *testing.T) {
	defaultKeys := map[string]string{
		"MARIADB_USERNAME": "user", "MARIADB_PASSWORD": "pass", "MARIADB_HOSTNAME": "host",
		"MARIADB_PORT": "3306", "MARIADB_DATABASE": "anke-to",
	}
	neoshowcaseKeys := map[string]string{
		"NS_MARIADB_USER": "ns-user", "NS_MARIADB_PASSWORD": "ns-pass", "NS_MARIADB_HOSTNAME": "ns-host",
		"NS_MARIADB_PORT": "3307", "NS_MARIADB_DATABASE": "ns-db",
	}
	without := func(env map[string]string, key string) map[string]string {
		copied := map[string]string{}
		for k, v := range env {
			if k != key {
				copied[k] = v
			}
		}
		return copied
	}

	tests := []struct {
		name       string
		env        string
		vars       map[string]string
		want       string
		missingKey string
	}{
		{
			name: "production uses MARIADB_*",
			env:  "production",
			vars: defaultKeys,
			want: "user:pass@tcp(host:3306)/anke-to?parseTime=true&loc=Asia%2FTokyo&charset=utf8mb4",
		},
		{
			name: "neoshowcase uses NS_MARIADB_*",
			env:  "neoshowcase",
			vars: neoshowcaseKeys,
			want: "ns-user:ns-pass@tcp(ns-host:3307)/ns-db?parseTime=true&loc=Asia%2FTokyo&charset=utf8mb4",
		},
		{name: "missing user", env: "production", vars: without(defaultKeys, "MARIADB_USERNAME"), missingKey: "MARIADB_USERNAME"},
		{name: "missing password", env: "test", vars: without(defaultKeys, "MARIADB_PASSWORD"), missingKey: "MARIADB_PASSWORD"},
		{name: "missing host", env: "test", vars: without(defaultKeys, "MARIADB_HOSTNAME"), missingKey: "MARIADB_HOSTNAME"},
		{name: "missing port", env: "test", vars: without(defaultKeys, "MARIADB_PORT"), missingKey: "MARIADB_PORT"},
		{name: "missing database", env: "test", vars: without(defaultKeys, "MARIADB_DATABASE"), missingKey: "MARIADB_DATABASE"},
		{name: "neoshowcase ignores MARIADB_*", env: "neoshowcase", vars: defaultKeys, missingKey: "NS_MARIADB_USER"},
	}

	allKeys := append(slices.Collect(maps.Keys(defaultKeys)), slices.Collect(maps.Keys(neoshowcaseKeys))...)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range allKeys {
				t.Setenv(key, "")
				require.NoError(t, os.Unsetenv(key))
			}
			for key, value := range tc.vars {
				t.Setenv(key, value)
			}

			got, err := dsnFromEnv(tc.env)
			if tc.missingKey != "" {
				assert.ErrorContains(t, err, tc.missingKey)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDatabaseLogsInTestEnvironment(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	l := newTestDBLogger(log.New(&out, "", 0))
	query := func() (string, int64) { return "SELECT 1", 1 }
	l.Trace(t.Context(), time.Now(), query, nil)
	l.Trace(t.Context(), time.Now(), query, gorm.ErrRecordNotFound)
	assert.Empty(t, out.String())

	l.Trace(t.Context(), time.Now().Add(-time.Second), query, nil)
	assert.Contains(t, out.String(), "SLOW SQL")
	out.Reset()
	l.Trace(t.Context(), time.Now(), query, errors.New("connection lost"))
	assert.Contains(t, out.String(), "connection lost")
	assert.Contains(t, out.String(), "SELECT 1")
}

func TestEstablishConnectionFailureKeepsCurrentConnection(t *testing.T) {
	current := db
	t.Setenv("MARIADB_DATABASE", "database_that_does_not_exist")

	err := EstablishConnection("test")
	assert.ErrorContains(t, err, "failed to connect to DB")
	assert.Same(t, current, db)

	t.Setenv("MARIADB_PORT", os.Getenv("MARIADB_PORT")) // テスト終了時に元へ戻す
	require.NoError(t, os.Unsetenv("MARIADB_PORT"))
	err = EstablishConnection("test")
	assert.ErrorContains(t, err, "MARIADB_PORT")
	assert.Same(t, current, db)
}

func TestMetricsRefreshInterval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw  string
		want uint32
	}{
		{raw: "", want: 60},
		{raw: "   ", want: 60},
		{raw: "30", want: 30},
		{raw: " 15 ", want: 15},
		{raw: "1", want: 1},
		{raw: "0", want: 60},
		{raw: "-1", want: 60},
		{raw: "abc", want: 60},
		{raw: "4294967295", want: 4294967295},
		{raw: "4294967296", want: 60},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, metricsRefreshInterval(tc.raw))
		})
	}
}

func TestLoadPoolConfig(t *testing.T) {
	t.Parallel()

	defaults := poolConfig{
		maxOpenConns:    20,
		maxIdleConns:    5,
		connMaxIdleTime: 5 * time.Minute,
		connMaxLifetime: time.Hour,
	}
	tests := []struct {
		name string
		env  map[string]string
		want poolConfig
	}{
		{name: "未指定ならデフォルト", env: nil, want: defaults},
		{
			name: "指定した値を使う",
			env: map[string]string{
				"DB_MAX_OPEN_CONNS":     " 30 ",
				"DB_MAX_IDLE_CONNS":     "8",
				"DB_CONN_MAX_IDLE_TIME": "30s",
				"DB_CONN_MAX_LIFETIME":  "10m",
			},
			want: poolConfig{maxOpenConns: 30, maxIdleConns: 8, connMaxIdleTime: 30 * time.Second, connMaxLifetime: 10 * time.Minute},
		},
		{
			name: "不正な値・0以下はデフォルト",
			env: map[string]string{
				"DB_MAX_OPEN_CONNS":     "abc",
				"DB_MAX_IDLE_CONNS":     "-1",
				"DB_CONN_MAX_IDLE_TIME": "5",
				"DB_CONN_MAX_LIFETIME":  "0s",
			},
			want: defaults,
		},
		{
			name: "待機接続数は最大接続数を超えない",
			env:  map[string]string{"DB_MAX_OPEN_CONNS": "3"},
			want: poolConfig{maxOpenConns: 3, maxIdleConns: 3, connMaxIdleTime: 5 * time.Minute, connMaxLifetime: time.Hour},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, loadPoolConfig(func(key string) string { return tc.env[key] }))
		})
	}
}

func TestPoolConfigApply(t *testing.T) {
	t.Parallel()

	// sql.Open は接続しないので、DB がなくても設定の反映を確かめられる
	sqlDB, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:1)/db")
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	poolConfig{maxOpenConns: 7, maxIdleConns: 2, connMaxIdleTime: time.Minute, connMaxLifetime: time.Hour}.apply(sqlDB)
	assert.Equal(t, 7, sqlDB.Stats().MaxOpenConnections)
}

func TestEstablishConnectionLimitsPool(t *testing.T) {
	sqlDB, err := db.DB()
	require.NoError(t, err)
	assert.Equal(t, loadPoolConfig(os.Getenv).maxOpenConns, sqlDB.Stats().MaxOpenConnections)
}

func TestRegisterDBMetrics(t *testing.T) {
	gatheredNames := func(t *testing.T) map[string]*dto.MetricFamily {
		t.Helper()
		families, err := prometheus.DefaultGatherer.Gather()
		require.NoError(t, err)
		names := map[string]*dto.MetricFamily{}
		for _, family := range families {
			names[family.GetName()] = family
		}
		return names
	}

	t.Run("fails before the connection is established", func(t *testing.T) {
		current := db
		db = nil
		defer func() { db = current }()

		assert.Error(t, RegisterDBMetrics())
	})

	t.Run("disabled by default", func(t *testing.T) {
		t.Setenv("ENABLE_DB_METRICS", "")
		require.NoError(t, RegisterDBMetrics())
		assert.NotContains(t, gatheredNames(t), "gorm_anke_to_questionnaire_count")
	})

	// プロセス内で1回しか登録できないため、有効化のケースはここだけで確認する
	t.Run("enabled exposes collected metrics", func(t *testing.T) {
		_, err := questionnaireImpl.InsertQuestionnaire(context.Background(), "metrics registration", "", null.Time{}, "public", true, false, false)
		require.NoError(t, err)

		t.Setenv("ENABLE_DB_METRICS", "true")
		t.Setenv("DB_METRICS_REFRESH_INTERVAL", "3600")
		require.NoError(t, RegisterDBMetrics())

		names := gatheredNames(t)
		for _, name := range []string{
			"gorm_anke_to_metrics_last_success_timestamp_seconds",
		} {
			assert.Contains(t, names, name)
		}
		require.Contains(t, names, "gorm_anke_to_questionnaire_count")
		var active float64
		for _, metric := range names["gorm_anke_to_questionnaire_count"].GetMetric() {
			for _, label := range metric.GetLabel() {
				if label.GetName() == "status" && label.GetValue() == "active" {
					active = metric.GetGauge().GetValue()
				}
			}
		}
		assert.GreaterOrEqual(t, active, float64(1))
		require.Contains(t, names, "gorm_anke_to_metrics_last_success_timestamp_seconds")
		assert.Positive(t, names["gorm_anke_to_metrics_last_success_timestamp_seconds"].GetMetric()[0].GetGauge().GetValue())
	})
}

// パッケージ全体で共有する接続に条件を付けて連鎖しても、その条件が以後のクエリに残らないこと。
// gorm の Set が返すインスタンスは連鎖のたびに自分自身の Statement を書き換えるため、
// 共有接続として使うと、ある呼び出しの WHERE が別の呼び出しに漏れる
func TestSharedConnectionDoesNotLeakConditions(t *testing.T) {
	ctx := context.Background()
	questionnaireID, err := questionnaireImpl.InsertQuestionnaire(ctx, "shared connection", "", null.Time{}, "public", true, false, true)
	require.NoError(t, err)

	_ = db.Where("1 = 0")

	_, err = questionnaireImpl.GetQuestionnaireLimit(ctx, questionnaireID)
	assert.NoError(t, err)
}
