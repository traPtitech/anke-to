package model

import (
	"context"
	"errors"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

// tracingPlugin はクエリごとにスパンを作る gorm のプラグイン。
// gorm.io/plugin/opentelemetry は PostgreSQL や ClickHouse のドライバーまで取り込みバイナリが 20MB 近く増えるため、必要な分だけを持つ
type tracingPlugin struct {
	tracer trace.Tracer
}

func newTracingPlugin(tp trace.TracerProvider) *tracingPlugin {
	return &tracingPlugin{tracer: tp.Tracer("github.com/traPtitech/anke-to/model")}
}

func (*tracingPlugin) Name() string {
	return "anke-to:tracing"
}

type tracingSpanKey struct{}

type tracingSpan struct {
	span   trace.Span
	parent context.Context
}

func (p *tracingPlugin) Initialize(db *gorm.DB) error {
	cb := db.Callback()
	hooks := []struct {
		before, after interface {
			Register(name string, fn func(*gorm.DB)) error
		}
		operation string
	}{
		{cb.Create().Before("gorm:create"), cb.Create().After("gorm:create"), "INSERT"},
		{cb.Query().Before("gorm:query"), cb.Query().After("gorm:query"), "SELECT"},
		{cb.Update().Before("gorm:update"), cb.Update().After("gorm:update"), "UPDATE"},
		{cb.Delete().Before("gorm:delete"), cb.Delete().After("gorm:delete"), "DELETE"},
		{cb.Row().Before("gorm:row"), cb.Row().After("gorm:row"), ""},
		{cb.Raw().Before("gorm:raw"), cb.Raw().After("gorm:raw"), ""},
	}
	for _, h := range hooks {
		if err := h.before.Register("anke-to:tracing:before", p.before); err != nil {
			return err
		}
		if err := h.after.Register("anke-to:tracing:after", p.after(h.operation)); err != nil {
			return err
		}
	}
	return nil
}

func (p *tracingPlugin) before(tx *gorm.DB) {
	ctx := tx.Statement.Context
	if ctx == nil {
		return
	}
	// リクエストやリマインダー送信の中のクエリだけを記録する。
	// 定期的な集計や期限切れキーの削除のたびに単独のトレースができて、本当に見たいトレースが埋もれないようにする
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return
	}
	_, span := p.tracer.Start(ctx, "db", trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(semconv.DBSystemNameMariaDB))
	tx.Statement.Context = context.WithValue(ctx, tracingSpanKey{}, tracingSpan{span: span, parent: ctx})
}

func (*tracingPlugin) after(operation string) func(*gorm.DB) {
	return func(tx *gorm.DB) {
		ctx := tx.Statement.Context
		if ctx == nil {
			return
		}
		ts, ok := ctx.Value(tracingSpanKey{}).(tracingSpan)
		if !ok {
			return
		}
		span := ts.span
		defer span.End()
		// 同じ Statement で続けて発行するクエリが、終わったスパンを拾わないよう元に戻す
		tx.Statement.Context = ts.parent

		// 回答の本文などが残らないよう、バインド値を埋め込む前のプレースホルダー付きの SQL を記録する
		query := tx.Statement.SQL.String()
		op := operation
		if op == "" {
			op = sqlOperation(query)
		}
		name := op
		if table := tx.Statement.Table; table != "" {
			name += " " + table
			span.SetAttributes(semconv.DBCollectionName(table))
		}
		span.SetName(name)
		span.SetAttributes(
			semconv.DBOperationName(op),
			semconv.DBQueryText(query),
			attribute.Int64("db.rows_affected", tx.Statement.RowsAffected),
		)
		if err := tx.Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}
}

// sqlOperation は Raw や Row で組み立てた SQL の先頭の命令を返す
func sqlOperation(query string) string {
	fields := strings.Fields(query)
	if len(fields) == 0 {
		return "QUERY"
	}
	return strings.ToUpper(fields[0])
}
