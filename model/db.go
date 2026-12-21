package model

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"go.opentelemetry.io/otel"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/prometheus"
)

var db *gorm.DB

// dbEnvKeys 接続情報を読み出す環境変数名 (user, password, host, port, database の順)
var dbEnvKeys = map[string][5]string{
	"neoshowcase": {"NS_MARIADB_USER", "NS_MARIADB_PASSWORD", "NS_MARIADB_HOSTNAME", "NS_MARIADB_PORT", "NS_MARIADB_DATABASE"},
	"":            {"MARIADB_USERNAME", "MARIADB_PASSWORD", "MARIADB_HOSTNAME", "MARIADB_PORT", "MARIADB_DATABASE"},
}

const tableOptions = "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci"

// dsnFromEnv 環境変数から接続文字列を組み立てる
func dsnFromEnv(env string) (string, error) {
	keys, ok := dbEnvKeys[env]
	if !ok {
		keys = dbEnvKeys[""]
	}

	values := make([]any, 0, len(keys))
	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		if !ok {
			return "", fmt.Errorf("environment variable %s is not set", key)
		}
		values = append(values, value)
	}

	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Asia%%2FTokyo&charset=utf8mb4", values...), nil
}

func newTestDBLogger(w logger.Writer) logger.Interface {
	return logger.New(w, logger.Config{
		LogLevel:                  logger.Warn,
		SlowThreshold:             200 * time.Millisecond,
		IgnoreRecordNotFoundError: true,
	})
}

// EstablishConnection DBと接続
func EstablishConnection(env string) error {
	dsn, err := dsnFromEnv(env)
	if err != nil {
		return fmt.Errorf("failed to read DB config: %w", err)
	}

	sqlLogger := logger.Default.LogMode(logger.Info)
	switch env {
	case "production":
		sqlLogger = logger.Default.LogMode(logger.Silent)
	case "test":
		sqlLogger = newTestDBLogger(log.Default())
	}

	tracing := newTracingPlugin(otel.GetTracerProvider())
	conn, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: sqlLogger,
		// リクエストのトレースに、どのクエリにどれだけかかったかを載せる
		Plugins: map[string]gorm.Plugin{tracing.Name(): tracing},
	})
	if err != nil {
		return fmt.Errorf("failed to connect to DB: %w", err)
	}

	sqlDB, err := conn.DB()
	if err != nil {
		return fmt.Errorf("failed to get *sql.DB: %w", err)
	}
	loadPoolConfig(os.Getenv).apply(sqlDB)

	// Set が返すインスタンスは連鎖のたびに自分の Statement を書き換えるため、
	// 共有接続として使えるよう Session で「連鎖ごとに新しい Statement を作る」インスタンスにする
	db = conn.Set("gorm:table_options", tableOptions).Session(&gorm.Session{})

	return nil
}

// 小さなマシンで MariaDB とアプリのメモリを食い潰さないよう、接続数に上限を設ける。
// 回答一覧のストリーミングは送信が終わるまで接続を1本保持するため、遅い回線の閲覧者が数人いても詰まらない程度にする。
// database/sql のデフォルトは接続数無制限・待機接続2本
const (
	defaultDBMaxOpenConns    = 20
	defaultDBMaxIdleConns    = 5
	defaultDBConnMaxIdleTime = 5 * time.Minute
	defaultDBConnMaxLifetime = time.Hour
)

// poolConfig DB接続プールの設定
type poolConfig struct {
	maxOpenConns    int
	maxIdleConns    int
	connMaxIdleTime time.Duration
	connMaxLifetime time.Duration
}

// loadPoolConfig 環境変数 DB_MAX_OPEN_CONNS, DB_MAX_IDLE_CONNS (正の整数)、
// DB_CONN_MAX_IDLE_TIME, DB_CONN_MAX_LIFETIME (time.ParseDuration の形式で正の値) を読む。
// 不正な値・未指定ならデフォルト値を使う
func loadPoolConfig(getenv func(string) string) poolConfig {
	cfg := poolConfig{
		maxOpenConns:    positiveIntOr(getenv("DB_MAX_OPEN_CONNS"), defaultDBMaxOpenConns),
		maxIdleConns:    positiveIntOr(getenv("DB_MAX_IDLE_CONNS"), defaultDBMaxIdleConns),
		connMaxIdleTime: positiveDurationOr(getenv("DB_CONN_MAX_IDLE_TIME"), defaultDBConnMaxIdleTime),
		connMaxLifetime: positiveDurationOr(getenv("DB_CONN_MAX_LIFETIME"), defaultDBConnMaxLifetime),
	}
	// 上限を超える待機接続は保持できないので、上限に揃える
	cfg.maxIdleConns = min(cfg.maxIdleConns, cfg.maxOpenConns)
	return cfg
}

func (cfg poolConfig) apply(sqlDB *sql.DB) {
	sqlDB.SetMaxOpenConns(cfg.maxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.maxIdleConns)
	sqlDB.SetConnMaxIdleTime(cfg.connMaxIdleTime)
	sqlDB.SetConnMaxLifetime(cfg.connMaxLifetime)
}

func positiveIntOr(raw string, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func positiveDurationOr(raw string, fallback time.Duration) time.Duration {
	parsed, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

const defaultMetricsRefreshInterval uint32 = 60

// metricsRefreshInterval DB_METRICS_REFRESH_INTERVAL の値(秒)を解釈する。不正な値・未指定ならデフォルト値を使う
func metricsRefreshInterval(raw string) uint32 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultMetricsRefreshInterval
	}
	parsed, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || parsed == 0 {
		return defaultMetricsRefreshInterval
	}
	return uint32(parsed)
}

// テーブル・インデックス作成前にメトリクス収集が走らないよう、Migrate 後に呼び出す
func RegisterDBMetrics() error {
	if db == nil {
		return errors.New("database is not initialized")
	}

	enabled, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("ENABLE_DB_METRICS")))
	if err != nil || !enabled {
		return nil
	}

	refreshInterval := metricsRefreshInterval(os.Getenv("DB_METRICS_REFRESH_INTERVAL"))
	err = db.Use(prometheus.New(prometheus.Config{
		DBName:          "anke-to",
		RefreshInterval: refreshInterval,
		MetricsCollector: []prometheus.MetricsCollector{
			&MetricsCollector{
				Interval: refreshInterval,
			},
		},
	}))
	if err != nil {
		return fmt.Errorf("failed to use prometheus plugin: %w", err)
	}

	return nil
}

// Migrate DBのMigrationを行う。1つ目の戻り値はスキーマを新規作成したかどうか
func Migrate() (bool, error) {
	return migrate(db)
}

func migrate(conn *gorm.DB) (init bool, err error) {
	m := gormigrate.New(conn.Session(&gorm.Session{}), gormigrate.DefaultOptions, Migrations())

	m.InitSchema(func(db *gorm.DB) error {
		init = true

		return db.AutoMigrate(AllTables()...)
	})
	err = m.Migrate()
	return
}
