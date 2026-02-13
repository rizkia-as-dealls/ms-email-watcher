package http

import (
	"github.com/Sejutacita/ms-email-watcher/config"
	"github.com/Sejutacita/ms-email-watcher/internal/delivery/response"
	"github.com/Sejutacita/ms-email-watcher/internal/pkg/database"
	"github.com/Sejutacita/ms-email-watcher/internal/pkg/validator"
	"github.com/Sejutacita/ms-email-watcher/internal/tracer"
	"github.com/Sejutacita/ms-email-watcher/internal/usecase"
	"github.com/rs/zerolog"
)

type Deps struct {
	Cfg              *config.AppConfig
	Logger           zerolog.Logger
	Validator        *validator.Validator
	Tracer           tracer.Tracer
	ExceptionHandler *response.HTTPExceptionHandler
	MongoClient      *database.MultiMongoClient
	StatsUC          usecase.StatsUseCase
	RecipientsUC     usecase.RecipientUseCase
}
