package main

import (
	"errors"
	"net/http"
	"os"
	"strings"
	_ "time/tzdata"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	oapiMiddleware "github.com/oapi-codegen/echo-middleware"
	"github.com/traPtitech/anke-to/controller"
	"github.com/traPtitech/anke-to/model"
	"github.com/traPtitech/anke-to/openapi"
)

func configureBaseMiddlewares(e *echo.Echo) {
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.BodyLimit("2M"))

	swagger, err := openapi.GetSwagger()
	if err != nil {
		panic(err)
	}
	e.Use(oapiMiddleware.OapiRequestValidatorWithOptions(swagger, &oapiMiddleware.Options{
		ErrorHandler: func(_ echo.Context, err *echo.HTTPError) error {
			// OpenAPI バリデータ内のストリーム読み込みで BodyLimit が中断した場合、デフォルトでは 400 に潰れるため 413 を保持する
			if errors.Is(err, echo.ErrStatusRequestEntityTooLarge) {
				return echo.ErrStatusRequestEntityTooLarge
			}
			return err
		},
	}))
}

func newMiddlewareSwitcher(mw *controller.Middleware) *MiddlewareSwitcher {
	mws := NewMiddlewareSwitcher()
	mws.AddGroupConfig("/api", mw.TraPMemberAuthenticate)

	mws.AddRouteConfig("/api/questionnaires", http.MethodGet, mw.TrapRateLimitMiddlewareFunc())
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID", http.MethodGet, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID", http.MethodPatch, mw.QuestionnaireAdministratorAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID", http.MethodDelete, mw.QuestionnaireAdministratorAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/close", http.MethodPost, mw.QuestionnaireAdministratorAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/myRemindStatus", http.MethodGet, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/myRemindStatus", http.MethodPatch, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/responses", http.MethodPost, mw.QuestionnaireReadAuthenticate)
	mws.AddRouteConfig("/api/questionnaires/:questionnaireID/responses", http.MethodGet, mw.ResultOrMyResponseAuthenticate)

	mws.AddRouteConfig("/api/responses/:responseID", http.MethodGet, mw.ResponseReadAuthenticate)
	mws.AddRouteConfig("/api/responses/:responseID", http.MethodPatch, mw.RespondentAuthenticate)
	mws.AddRouteConfig("/api/responses/:responseID", http.MethodDelete, mw.RespondentAuthenticate)
	return mws
}

func main() {
	env, ok := os.LookupEnv("ENV")
	if !ok {
		panic("no ENV")
	}

	err := model.EstablishConnection(env)
	if err != nil {
		panic(err)
	}

	_, err = model.Migrate()
	if err != nil {
		panic(err)
	}

	if err := model.RegisterDBMetrics(); err != nil {
		panic(err)
	}

	port, ok := os.LookupEnv("PORT")
	if !ok {
		panic("no PORT")
	}
	traqBotToken, ok := os.LookupEnv("TRAQ_BOT_TOKEN")
	if !ok || strings.TrimSpace(traqBotToken) == "" {
		panic("no TRAQ_BOT_TOKEN")
	}

	e := echo.New()
	if metricsPort := strings.TrimSpace(os.Getenv("METRICS_PORT")); metricsPort != "" {
		e.Use(prometheusMiddleware())
		go startMetricsServer(metricsPort, e.Logger)
	}
	if pprofPort := strings.TrimSpace(os.Getenv("PPROF_PORT")); pprofPort != "" {
		go startPprofServer(pprofPort, e.Logger)
	}
	api := InjectAPIServer()

	api.Reminder.Wg.Add(1)
	go func() {
		configureBaseMiddlewares(e)

		e.Use(api.Middleware.SetUserIDMiddleware)
		e.Use(newMiddlewareSwitcher(api.Middleware).ApplyMiddlewares)

		openapi.RegisterHandlersWithBaseURL(e, api, "/api")

		e.Logger.Fatal(e.Start(port))

		api.Reminder.Wg.Done()
	}()

	api.Reminder.Wg.Add(1)
	go func() {
		api.Reminder.ReminderWorker()
		api.Reminder.Wg.Done()
	}()

	api.Reminder.Wg.Wait()
}
