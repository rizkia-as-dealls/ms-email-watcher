// @title           Integration Employer Dealls API
// @version         1.0
// @description     API service for employer integration utilizing Clean Architecture. This service manages B2B authentication, job postings, and candidate applications.

// @contact.name   Dealls Engineering
// @contact.url    https://github.com/Sejutacita

// @host      api-dev.sejutacita.id
// @BasePath  /v1/face-recognition

// @securityDefinitions.basic BasicAuth
// @in header
// @name Authorization
// @description Basic Authentication with ClientID as username (format: Basic base64(ClientID:1))

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer Token Authentication (format: Bearer <token>)

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sejutacita/ms-email-watcher/config"
	_ "github.com/Sejutacita/ms-email-watcher/docs"
	deliveryHttp "github.com/Sejutacita/ms-email-watcher/internal/delivery/http"
	deliveryHttpDeps "github.com/Sejutacita/ms-email-watcher/internal/delivery/http/deps"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/response"
	pkgDatabase "github.com/Sejutacita/ms-email-watcher/internal/pkg/database"
	pkgLogger "github.com/Sejutacita/ms-email-watcher/internal/pkg/logger"
	pkgValidator "github.com/Sejutacita/ms-email-watcher/internal/pkg/validator"
	"github.com/Sejutacita/ms-email-watcher/internal/repository"
	"github.com/Sejutacita/ms-email-watcher/internal/tracer"
	"github.com/Sejutacita/ms-email-watcher/internal/usecase"
	"github.com/joho/godotenv"
)

const LiveFile = "/tmp/app_server_live"
const version = "v1.0.0"

func main() {
	_, err := os.Create(LiveFile)
	if err != nil {
		log.Fatal("fail to create live file :: ", err)
	}

	_ = godotenv.Load() // Load .env

	// Load env config
	cfg := config.LoadConfig()

	// Override tracer service version if not set
	if cfg.TracerServiceVersion == "" {
		cfg.TracerServiceVersion = version
	}

	logger := pkgLogger.InitLogger(cfg.Env, cfg.LogLevel)

	// Initialize tracer
	tracerInstance, err := tracer.New(cfg)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to initialize tracer")
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tracerInstance.Shutdown(ctx); err != nil {
			logger.Error().Err(err).Msg("Failed to shutdown tracer")
		}
	}()

	httpClient := &http.Client{
		Timeout: 5 * time.Second,
	}
	_ = httpClient

	// MongoDB Initialization
	mongoClient := pkgDatabase.NewMultiMongoClient(logger)
	dbs := mongoClient.InitMongoDB(cfg)
	defer mongoClient.Disconnect(context.Background())

	// Repository Initialization
	emailPayloadRepo := repository.NewEmailPayloadRepo(dbs.JobRetargeting)
	userSessionRepo := repository.NewUserSessionRepo(dbs.Profile)
	sessionCountRepo := repository.NewSessionCountRepo(dbs.JobRetargeting)
	emailPayloadStatsRepo := repository.NewEmailPayloadStatsRepo(dbs.JobRetargeting)

	// UseCase Initialization
	statsUC := usecase.NewStatsUseCase(emailPayloadRepo, userSessionRepo, sessionCountRepo, emailPayloadStatsRepo, logger)
	recipientsUC := usecase.NewRecipientUseCase(emailPayloadRepo, logger)

	// Validator Initialization
	validate := pkgValidator.New()

	// Exception Handler Initialization
	exceptionHandler := response.NewHTTPExceptionHandler(logger, cfg.EnableStackTrace)

	// HTTP Handler Setup
	handler := deliveryHttp.SetupHandler(deliveryHttpDeps.Deps{
		Cfg:              cfg,
		Logger:           logger,
		Validator:        validate,
		Tracer:           tracerInstance,
		ExceptionHandler: exceptionHandler,
		MongoClient:      mongoClient,
		StatsUC:          statsUC,
		RecipientsUC:     recipientsUC,
	})

	// HTTP server config
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: handler,
	}

	// Run server in goroutine
	go func() {
		logger.Info().Msgf("Server running on http://localhost:%s", cfg.Port)
		logger.Info().Msgf("Swagger running on http://localhost:%s%s/swagger/index.html", cfg.Port, cfg.RoutePrefix)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msgf("Server failed: %v", err)
		}
	}()

	// Setup signal listener
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msgf("Gracefully shutting down server...")

	// Remove liveness file
	removeLivenessErr := os.Remove(LiveFile)
	if removeLivenessErr != nil {
		log.Fatal(removeLivenessErr)
	}

	// Graceful shutdown context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal().Err(err).Msgf("Server shutdown failed: %v", err)
	}

	logger.Info().Msgf("Server shutdown completed.")
}
