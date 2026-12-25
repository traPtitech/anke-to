package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"
)

const defaultServiceName = "anke-to"

// tracingEnabled は OTLP の送信先が設定されているときだけトレースを送る。
// 送信先のない開発環境やテストで、エクスポーターが localhost:4318 へ接続を試み続けないようにする
func tracingEnabled(lookup func(string) (string, bool)) bool {
	if disabled, _ := lookup("OTEL_SDK_DISABLED"); strings.EqualFold(strings.TrimSpace(disabled), "true") {
		return false
	}
	for _, key := range []string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_ENDPOINT"} {
		if v, _ := lookup(key); strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

// setupTracing はトレースの伝搬と送信を設定し、未送信のスパンを送り切る終了処理を返す。
// 送信先やサンプリングは OTEL_* 環境変数 (OTEL_EXPORTER_OTLP_TRACES_ENDPOINT, OTEL_TRACES_SAMPLER など) で決める。
// 送信しない場合も、ブラウザから届いた traceparent をログへ載せられるよう伝搬だけは設定する
func setupTracing(ctx context.Context, lookup func(string) (string, bool)) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	if !tracingEnabled(lookup) {
		return func(context.Context) error { return nil }, nil
	}

	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP trace exporter: %w", err)
	}
	res, err := resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			semconv.ServiceName(defaultServiceName),
			semconv.ServiceVersion(serviceVersion()),
		),
		// OTEL_SERVICE_NAME と OTEL_RESOURCE_ATTRIBUTES で上書きできるよう後に置く
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// サンプラーは OTEL_TRACES_SAMPLER / OTEL_TRACES_SAMPLER_ARG から SDK が読む。
	// 既定は parentbased_always_on で、ブラウザ側の採否 (traceparent の sampled フラグ) に従う
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		slog.Warn("opentelemetry error", slog.Any("error", err))
	}))

	return tp.Shutdown, nil
}

func serviceVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}
	if info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}

// newAPIHandler は echo の前段でスパンを開始する。
// echo のミドルウェアより外側に置くことで、認証や圧縮、リクエストのバリデーションにかかった時間もスパンに含める
func newAPIHandler(e *echo.Echo, opts ...otelhttp.Option) http.Handler {
	return otelhttp.NewHandler(e, "anke-to", opts...)
}

// traceRouteMiddleware はスパン名とスパンの属性にルートのパターンを入れる。
// URL そのものではなくパターンにすることで、ID ごとに別の名前にならず Tempo で集計できる
func traceRouteMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			span := trace.SpanFromContext(c.Request().Context())
			if !span.IsRecording() {
				return next(c)
			}
			route := c.Path()
			if route == "" {
				route = "unmatched"
			}
			span.SetName(c.Request().Method + " " + route)
			span.SetAttributes(semconv.HTTPRoute(route))
			if sc := span.SpanContext(); sc.IsSampled() {
				// ブラウザの Faro がリソースタイミングからこのトレースを辿れるようにする。
				// Faro を読み込む前に済んだ初回表示の API 呼び出しも、画面側の計測と結びつく
				c.Response().Header().Set("Server-Timing", fmt.Sprintf(`traceparent;desc="00-%s-%s-01"`, sc.TraceID(), sc.SpanID()))
			}

			err := next(c)
			// 4xx は利用者の操作による想定内の失敗なので、スパンをエラーにしない
			if err != nil && responseStatusCode(c, err) >= http.StatusInternalServerError {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			}
			return err
		}
	}
}

// newRequestLogger はリクエストのログを、スパンと結びつけられる形で出す。
// echo 既定の RequestLogger はコンテキストを渡さずに記録するため trace_id を付けられない
func newRequestLogger(logger *slog.Logger, env string) echo.MiddlewareFunc {
	detailed := env != "test"
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogLatency:   detailed,
		LogMethod:    true,
		LogURI:       detailed,
		LogRoutePath: detailed,
		LogStatus:    true,
		LogRemoteIP:  detailed,
		LogUserAgent: detailed,
		// エラーをグローバルのエラーハンドラーへ渡して、記録するステータスを実際の応答と揃える
		HandleError: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			uri := v.URI
			if !detailed {
				// httptest の絶対URLからもホストを除き、検索条件は残す
				uri = c.Request().URL.RequestURI()
			}
			attrs := make([]slog.Attr, 0, 8)
			attrs = append(attrs,
				slog.String("method", v.Method),
				slog.String("uri", uri),
				slog.Int("status", v.Status),
			)
			if detailed {
				attrs = append(attrs,
					slog.String("route", v.RoutePath),
					slog.Float64("latency_ms", float64(v.Latency)/float64(time.Millisecond)),
					slog.String("remote_ip", v.RemoteIP),
					slog.String("user_agent", v.UserAgent),
				)
			}
			level := slog.LevelInfo
			if v.Error != nil {
				attrs = append(attrs, slog.String("error", v.Error.Error()))
				if v.Status >= http.StatusInternalServerError {
					level = slog.LevelError
				}
			}
			logger.LogAttrs(c.Request().Context(), level, "request", attrs...)
			return nil
		},
	})
}

// traceContextHandler はログに trace_id と span_id を付ける。
// Grafana で Loki のログから Tempo のトレースへ移れるようにする
type traceContextHandler struct {
	slog.Handler
}

func (h traceContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.Handler.Handle(ctx, r)
}

func (h traceContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceContextHandler{h.Handler.WithAttrs(attrs)}
}

func (h traceContextHandler) WithGroup(name string) slog.Handler {
	return traceContextHandler{h.Handler.WithGroup(name)}
}

// newLogger はデプロイ先 (production, staging) では Loki で項目を取り出せる JSON を、
// 手元の開発やテストでは読みやすいテキストを出すロガーを作る
func newLogger(env string, w io.Writer) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	var h slog.Handler
	switch env {
	case "dev", "test":
		h = slog.NewTextHandler(w, opts)
	default:
		h = slog.NewJSONHandler(w, opts)
	}
	return slog.New(traceContextHandler{h})
}
