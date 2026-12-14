package model

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// tracedDB は共有の接続を使い、クエリのスパンを recorder に記録する gorm.DB を返す
func tracedDB(t *testing.T) (*gorm.DB, *tracetest.SpanRecorder, *sdktrace.TracerProvider) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	conn, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB, SkipInitializeWithVersion: true}), &gorm.Config{
		Logger: logger.Discard,
	})
	require.NoError(t, err)

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	require.NoError(t, conn.Use(newTracingPlugin(tp)))
	return conn, recorder, tp
}

func spanAttr(span sdktrace.ReadOnlySpan, key attribute.Key) (attribute.Value, bool) {
	for _, kv := range span.Attributes() {
		if kv.Key == key {
			return kv.Value, true
		}
	}
	return attribute.Value{}, false
}

func TestTracingPlugin(t *testing.T) {
	t.Parallel()

	t.Run("records queries inside a traced request without bound values", func(t *testing.T) {
		t.Parallel()
		conn, recorder, tp := tracedDB(t)
		ctx, parent := tp.Tracer("test").Start(context.Background(), "request")

		const secret = "回答の本文"
		var found []Questionnaires
		require.NoError(t, conn.WithContext(ctx).Where("title = ?", secret).Find(&found).Error)
		require.NoError(t, conn.WithContext(ctx).Exec("UPDATE questionnaires SET title = title WHERE title = ?", secret).Error)
		parent.End()

		var dbSpans []sdktrace.ReadOnlySpan
		for _, s := range recorder.Ended() {
			if s.Name() != "request" {
				dbSpans = append(dbSpans, s)
			}
		}
		require.Len(t, dbSpans, 2)

		query := dbSpans[0]
		assert.Equal(t, "SELECT questionnaires", query.Name())
		assert.Equal(t, parent.SpanContext().SpanID(), query.Parent().SpanID(), "query spans are children of the request span")
		text, ok := spanAttr(query, "db.query.text")
		require.True(t, ok)
		assert.Contains(t, text.AsString(), "title = ?")
		assert.NotContains(t, text.AsString(), secret, "bound values such as answers must not be recorded")
		system, _ := spanAttr(query, "db.system.name")
		assert.Equal(t, "mariadb", system.AsString())

		// Exec は操作の種類を SQL から読み取る
		assert.Equal(t, "UPDATE", dbSpans[1].Name())
		op, _ := spanAttr(dbSpans[1], "db.operation.name")
		assert.Equal(t, "UPDATE", op.AsString())
	})

	t.Run("does not start traces for background queries", func(t *testing.T) {
		t.Parallel()
		conn, recorder, _ := tracedDB(t)
		var count int64
		require.NoError(t, conn.WithContext(context.Background()).Model(&Questionnaires{}).Count(&count).Error)
		assert.Empty(t, recorder.Ended())
	})

	t.Run("marks failed queries as errors but not missing records", func(t *testing.T) {
		t.Parallel()
		conn, recorder, tp := tracedDB(t)
		ctx, parent := tp.Tracer("test").Start(context.Background(), "request")
		assert.Error(t, conn.WithContext(ctx).Exec("SELECT * FROM table_that_does_not_exist").Error)
		var q Questionnaires
		assert.ErrorIs(t, conn.WithContext(ctx).Where("id = ?", -1).First(&q).Error, gorm.ErrRecordNotFound)
		parent.End()

		statuses := map[string]codes.Code{}
		for _, s := range recorder.Ended() {
			statuses[s.Name()] = s.Status().Code
		}
		assert.Equal(t, codes.Error, statuses["SELECT"])
		assert.Equal(t, codes.Unset, statuses["SELECT questionnaires"])
	})
}

func TestSQLOperation(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "SELECT", sqlOperation("  select * from t"))
	assert.Equal(t, "QUERY", sqlOperation(""))
}
