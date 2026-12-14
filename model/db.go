package model

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/go-gormigrate/gormigrate/v2"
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

// EstablishConnection DBと接続
func EstablishConnection(env string) error {
	dsn, err := dsnFromEnv(env)
	if err != nil {
		return fmt.Errorf("failed to read DB config: %w", err)
	}

	logLevel := logger.Info
	if env == "production" {
		logLevel = logger.Silent
	}

	conn, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to DB: %w", err)
	}

	// Set が返すインスタンスは連鎖のたびに自分の Statement を書き換えるため、
	// 共有接続として使えるよう Session で「連鎖ごとに新しい Statement を作る」インスタンスにする
	db = conn.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci").Session(&gorm.Session{})

	return nil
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
