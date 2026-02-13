package http

import (
	stdHttp "net/http"

	deliveryDeps "github.com/Sejutacita/ms-email-watcher/internal/delivery/http/deps"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/http/health"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/http/middleware"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/http/recipients"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/http/router"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/http/stats"

	httpSwagger "github.com/swaggo/http-swagger"
)

func SetupHandler(deps deliveryDeps.Deps) stdHttp.Handler {
	// Initialize handlers
	healthHandler := health.NewHealthHandler(deps.Logger, deps.Tracer, deps.MongoClient)
	statsHandler := stats.NewStatsHandler(deps.Logger, deps.Tracer, deps.StatsUC)
	recipientsHandler := recipients.NewRecipientsHandler(deps.Logger, deps.Tracer, deps.RecipientsUC)

	r := router.NewRouter()

	// Configure exception handler for router
	r.SetErrorHandler(middleware.ErrorHandlingMiddleware(deps.ExceptionHandler))

	// Apply global middleware
	r.Use(middleware.TracingMiddleware(deps.Tracer))
	r.Use(middleware.RecoveryMiddleware(deps.Logger, deps.ExceptionHandler))
	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.LoggingMiddleware(deps.Logger))

	// Route without prefix
	r.Handle(stdHttp.MethodGet, "/readiness", healthHandler.Check)

	// Route group with prefix
	api := r.Group(deps.Cfg.RoutePrefix)

	api.HandlePrefix(stdHttp.MethodGet, "/swagger/", httpSwagger.WrapHandler)

	// QA Statistics endpoints
	api.Handle(stdHttp.MethodGet, "/stats/recipients/weekly", statsHandler.GetWeeklyRecipients)
	api.Handle(stdHttp.MethodGet, "/stats/recipients/daily", statsHandler.GetDailyRecipients)
	api.Handle(stdHttp.MethodGet, "/stats/emails/today", statsHandler.GetTodayEmails)
	api.Handle(stdHttp.MethodGet, "/stats/today", statsHandler.GetTodayStatistics)
	api.Handle(stdHttp.MethodGet, "/stats/weekly", statsHandler.GetWeeklyStatistics)
	api.Handle(stdHttp.MethodGet, "/stats/users/active-count", statsHandler.GetLast30DaysActiveUsers)

	// QA Session Monitoring endpoints
	api.Handle(stdHttp.MethodGet, "/stats/sessions/today", statsHandler.GetTodaySessionStats)
	api.Handle(stdHttp.MethodGet, "/stats/sessions/weekly", statsHandler.GetWeeklySessionStats)
	api.Handle(stdHttp.MethodGet, "/stats/sessions/debug-total", statsHandler.GetTotalSessionCount)

	// QA Email Count endpoints
	api.Handle(stdHttp.MethodGet, "/stats/emails/count/today", statsHandler.GetTodayEmailCount)
	api.Handle(stdHttp.MethodGet, "/stats/emails/count/weekly", statsHandler.GetWeeklyEmailCount)

	// QA Email List endpoints
	api.Handle(stdHttp.MethodGet, "/stats/emails/list", statsHandler.GetEmailPayloadsByWeekAndEmail)

	// QA Recipients endpoints
	api.Handle(stdHttp.MethodGet, "/recipients", recipientsHandler.GetRecipients)
	api.Handle(stdHttp.MethodGet, "/recipients/{id}", recipientsHandler.GetRecipientByID)
	api.Handle(stdHttp.MethodGet, "/delivery/check", recipientsHandler.GetDeliveryStatus)
	api.Handle(stdHttp.MethodPost, "/validation/batch", recipientsHandler.BatchValidation)

	return r
}
