package health

import (
	"github.com/Sejutacita/ms-email-watcher/internal/pkg/database"
	"github.com/Sejutacita/ms-email-watcher/internal/tracer"
	"github.com/rs/zerolog"
)

type HealthHandler struct {
	Logger      zerolog.Logger
	Tracer      tracer.Tracer
	MongoClient *database.MultiMongoClient
}

func NewHealthHandler(logger zerolog.Logger, tracer tracer.Tracer, mongoClient *database.MultiMongoClient) *HealthHandler {
	return &HealthHandler{
		Logger:      logger,
		Tracer:      tracer,
		MongoClient: mongoClient,
	}
}
