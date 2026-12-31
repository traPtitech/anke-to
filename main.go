package main

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	oapiMiddleware "github.com/oapi-codegen/echo-v5-middleware"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

// 非力なマシンでも CPU を食わないよう、圧縮率より速度を優先する。
// BestSpeed は他のレベルより圧縮器1つあたりのメモリも小さい
const responseGzipLevel = gzip.BestSpeed

// これより小さいレスポンスは圧縮しても通信量がほとんど減らないので、そのまま返す
const responseGzipMinLength = 1024

func configureBaseMiddlewares(e *echo.Echo, env string) {
	e.Use(newRequestLogger(slog.Default(), env))
	// Recover より外側に置き、panic も 500 としてスパンに記録する
	e.Use(traceRouteMiddleware())
	e.Use(middleware.Recover())
	// Recover より内側に置き、ストリーミング中の panic(http.ErrAbortHandler) でも圧縮器を後始末させる
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level:     responseGzipLevel,
		MinLength: responseGzipMinLength,
	}))
	e.Use(middleware.BodyLimit(2_000_000))

	swagger, err := validationSpec()
	if err != nil {
		panic(err)
	}
	e.Use(oapiMiddleware.OapiRequestValidatorWithOptions(swagger, &oapiMiddleware.Options{
		ErrorHandler: func(_ *echo.Context, err *echo.HTTPError) error {
			// OpenAPI バリデータ内のストリーム読み込みで BodyLimit が中断した場合、デフォルトでは 400 に潰れるため 413 を保持する
			if errors.Is(err, echo.ErrStatusRequestEntityTooLarge) {
				return echo.ErrStatusRequestEntityTooLarge
			}
			return err
		},
	}))
}

// validationSpec は、リクエスト検証に使う OpenAPI spec を返す。
// spec の servers をそのまま使うとバリデータが Host ヘッダまで照合し、
// servers に載っていないホスト (127.0.0.1 やポートフォワード先など) への正しいリクエストを 404 にしてしまう。
// 検証では経路だけを見ればよいので、servers を共通のベースパスだけの相対 URL 1つに置き換える
func validationSpec() (*openapi3.T, error) {
	swagger, err := openapi.GetSpec()
	if err != nil {
		return nil, err
	}
	basePath := ""
	for i, server := range swagger.Servers {
		u, err := url.Parse(server.URL)
		if err != nil {
			return nil, fmt.Errorf("parse server url %q: %w", server.URL, err)
		}
		path := strings.TrimSuffix(u.Path, "/")
		if i > 0 && path != basePath {
			return nil, fmt.Errorf("servers have different base paths: %q and %q", basePath, path)
		}
		basePath = path
	}
	swagger.Servers = openapi3.Servers{{URL: basePath}}
	return swagger, nil
}

func newMiddlewareSwitcher(mw *controller.Middleware) *MiddlewareSwitcher {
	mws := NewMiddlewareSwitcher()
	mws.AddGroupConfig("/api", mw.TraPMemberAuthenticate)

	// 全メンバー向けの経路も、認可を決めた記録としてここに並べる
	mws.AddRouteConfig("/api/questionnaires", http.MethodGet, mw.TrapRateLimitMiddlewareFunc())
	mws.AddRouteConfig("/api/questionnaires", http.MethodPost)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID", http.MethodGet, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID", http.MethodPatch, mw.QuestionnaireAdministratorAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID", http.MethodDelete, mw.QuestionnaireAdministratorAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/close", http.MethodPost, mw.QuestionnaireAdministratorAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/myRemindStatus", http.MethodGet, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/myRemindStatus", http.MethodPatch, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/responses", http.MethodPost, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/responses", http.MethodGet, mw.ResultOrMyResponseAuthenticate)

	mws.AddRouteConfig("/api/responses/myResponses", http.MethodGet)
	mws.AddRouteConfig("/api/responses/:responseID", http.MethodGet, mw.ResponseReadAuthenticate)
	mws.AddRouteConfig("/api/responses/:responseID", http.MethodPatch, mw.RespondentAuthenticate)
	mws.AddRouteConfig("/api/responses/:responseID", http.MethodDelete, mw.RespondentAuthenticate)

	mws.AddRouteConfig("/api/traq/channels", http.MethodGet)
	// 公開チャンネルの投稿とファイルだけを返すので、全メンバーに見せてよい
	mws.AddRouteConfig("/api/traq/files/:fileID", http.MethodGet)
	mws.AddRouteConfig("/api/traq/files/:fileID/thumbnail", http.MethodGet)
	mws.AddRouteConfig("/api/traq/groups", http.MethodGet)
	mws.AddRouteConfig("/api/traq/messages/:messageID", http.MethodGet)
	mws.AddRouteConfig("/api/traq/stamps", http.MethodGet)
	mws.AddRouteConfig("/api/traq/users", http.MethodGet)
	mws.AddRouteConfig("/api/traq/users/me", http.MethodGet)
	return mws
}

// config はプロセス起動時に環境変数から読み取る設定。
type config struct {
	env         string
	port        string
	metricsPort string
	pprofPort   string
}

func loadConfig(lookup func(string) (string, bool)) (config, error) {
	var cfg config
	var ok bool
	if cfg.env, ok = lookup("ENV"); !ok {
		return config{}, errors.New("no ENV")
	}
	if cfg.port, ok = lookup("PORT"); !ok {
		return config{}, errors.New("no PORT")
	}
	// traQ クライアントはトークンを環境変数から直接読むため、ここでは存在確認だけを行う
	if token, ok := lookup("TRAQ_BOT_TOKEN"); !ok || strings.TrimSpace(token) == "" {
		return config{}, errors.New("no TRAQ_BOT_TOKEN")
	}
	metricsPort, _ := lookup("METRICS_PORT")
	cfg.metricsPort = strings.TrimSpace(metricsPort)
	pprofPort, _ := lookup("PPROF_PORT")
	cfg.pprofPort = strings.TrimSpace(pprofPort)
	return cfg, nil
}

const shutdownTimeout = 10 * time.Second

// idempotencyKeyCleanupInterval 期限切れの冪等キーを削除する間隔。有効期間に比べて十分短くする
const idempotencyKeyCleanupInterval = time.Hour

// run は ctx がキャンセルされるか API サーバーが停止するまでサービスを提供し、
// 処理中のリクエストとリマインダー送信を待ってから戻る。
func run(ctx context.Context, cfg config) (err error) {
	// DB への接続より前に設定し、gorm のトレース用プラグインが送信先を持つプロバイダーを使うようにする
	shutdownTracing, err := setupTracing(ctx, os.LookupEnv)
	if err != nil {
		return fmt.Errorf("failed to set up tracing: %w", err)
	}
	defer func() {
		// 終了直前のリクエストのスパンも送り切る
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if flushErr := shutdownTracing(flushCtx); flushErr != nil {
			slog.Warn("failed to flush traces", slog.Any("error", flushErr))
		}
	}()

	if err := model.EstablishConnection(cfg.env); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	if _, err := model.Migrate(); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	if err := model.RegisterDBMetrics(); err != nil {
		return fmt.Errorf("failed to register database metrics: %w", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	e := echo.New()
	var background sync.WaitGroup
	startAuxServer := func(name, addr string, handler http.Handler) {
		background.Add(1)
		go func() {
			defer background.Done()
			// 補助サーバーの失敗で API を止めない
			if err := serveHTTP(ctx, addr, handler); err != nil {
				e.Logger.ErrorContext(ctx, "server failed", "server", name, "error", err)
			}
		}()
	}
	if cfg.metricsPort != "" {
		e.Use(prometheusMiddleware())
		startAuxServer("metrics", cfg.metricsPort, newMetricsHandler())
	}
	if cfg.pprofPort != "" {
		startAuxServer("pprof", cfg.pprofPort, newPprofHandler())
	}

	api := InjectAPIServer()
	configureBaseMiddlewares(e, cfg.env)
	e.Use(api.Middleware.SetUserIDMiddleware)
	e.Use(newMiddlewareSwitcher(api.Middleware).ApplyMiddlewares)
	openapi.RegisterHandlersWithBaseURL(e, api, "/api")

	background.Add(1)
	go func() {
		defer background.Done()
		api.Reminder.ReminderWorkerWithContext(ctx)
	}()

	background.Add(1)
	go func() {
		defer background.Done()
		model.RunIdempotencyKeyCleanup(ctx, idempotencyKeyCleanupInterval, func(err error) {
			e.Logger.ErrorContext(ctx, "failed to clean up expired idempotency keys", "error", err)
		})
	}()

	// echo.Start はハンドラーを echo 自身に固定するため、スパンを開始するハンドラーで包んで自前で提供する
	serveErr := make(chan error, 1)
	go func() { serveErr <- serveHTTP(ctx, cfg.port, newAPIHandler(e)) }()
	slog.Info("api server started", slog.String("address", cfg.port))

	select {
	case <-ctx.Done():
		// serveHTTP は ctx のキャンセルで処理中のリクエストを待ってから戻る
		if serveStopErr := <-serveErr; serveStopErr != nil {
			err = fmt.Errorf("failed to shut down api server: %w", serveStopErr)
		}
	case serveStopErr := <-serveErr:
		// キャンセルと同時に正常終了した場合は nil が届く
		if serveStopErr != nil {
			err = fmt.Errorf("api server stopped: %w", serveStopErr)
		}
	}
	cancel()
	background.Wait()
	api.Reminder.Wg.Wait()
	return err
}

func main() {
	cfg, err := loadConfig(os.LookupEnv)
	if err != nil {
		log.Fatal(err)
	}
	// log パッケージの出力もこのロガーを通る
	slog.SetDefault(newLogger(cfg.env, os.Stderr))
	if limit, ok := configureMemoryLimit(os.LookupEnv, cgroupMemoryLimitFiles, debug.SetMemoryLimit); ok {
		log.Printf("set Go memory limit to %d bytes from cgroup memory limit", limit)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		log.Fatal(err)
	}
}
