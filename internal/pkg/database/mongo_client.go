package database

import (
	"context"
	"time"

	"github.com/Sejutacita/ms-email-watcher/config"
	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type MultiMongoClient struct {
	Clients map[string]*mongo.Client
	logger  zerolog.Logger
}

type Databases struct {
	JobRetargeting *mongo.Database
	JobPortal      *mongo.Database
	Profile        *mongo.Database
}

func NewMultiMongoClient(logger zerolog.Logger) *MultiMongoClient {
	return &MultiMongoClient{
		Clients: make(map[string]*mongo.Client),
		logger:  logger,
	}
}

func (m *MultiMongoClient) InitMongoDB(cfg *config.AppConfig) *Databases {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbs := &Databases{}

	// Connect to Job Retargeting Database
	if cfg.JobRetargetingMongoURL != "" {
		clientOptions := options.Client().ApplyURI(cfg.JobRetargetingMongoURL)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			m.logger.Error().Err(err).Msg("Failed to connect to Job Retargeting MongoDB - continuing without it")
			m.logger.Info().Msg("Service will start without Job Retargeting database connection")
			return dbs
		}

		if err := client.Ping(ctx, readpref.Primary()); err != nil {
			m.logger.Error().Err(err).Msg("Failed to ping Job Retargeting MongoDB - continuing without it")
			m.logger.Info().Msg("Service will start without Job Retargeting database connection")
			return dbs
		}

		m.Clients["job-retargeting"] = client
		dbs.JobRetargeting = client.Database(cfg.JobRetargetingDBName)
		m.logger.Info().Str("database", cfg.JobRetargetingDBName).Msg("Connected to Job Retargeting MongoDB")
	} else {
		m.logger.Info().Msg("Job Retargeting MongoDB not configured - service will start without it")
	}

	// Connect to Job Portal Database
	if cfg.JobPortalMongoURL != "" {
		clientOptions := options.Client().ApplyURI(cfg.JobPortalMongoURL)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			m.logger.Error().Err(err).Msg("Failed to connect to Job Portal MongoDB - continuing without it")
			m.logger.Info().Msg("Service will start without Job Portal database connection")
			return dbs
		}

		if err := client.Ping(ctx, readpref.Primary()); err != nil {
			m.logger.Error().Err(err).Msg("Failed to ping Job Portal MongoDB - continuing without it")
			m.logger.Info().Msg("Service will start without Job Portal database connection")
			return dbs
		}

		m.Clients["job-portal"] = client
		dbs.JobPortal = client.Database(cfg.JobPortalDBName)
		m.logger.Info().Str("database", cfg.JobPortalDBName).Msg("Connected to Job Portal MongoDB")
	} else {
		m.logger.Info().Msg("Job Portal MongoDB not configured - service will start without it")
	}

	// Connect to Profile Database
	if cfg.ProfileMongoURL != "" {
		clientOptions := options.Client().ApplyURI(cfg.ProfileMongoURL)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			m.logger.Error().Err(err).Msg("Failed to connect to Profile MongoDB - continuing without it")
			m.logger.Info().Msg("Service will start without Profile database connection")
			return dbs
		}

		if err := client.Ping(ctx, readpref.Primary()); err != nil {
			m.logger.Error().Err(err).Msg("Failed to ping Profile MongoDB - continuing without it")
			m.logger.Info().Msg("Service will start without Profile database connection")
			return dbs
		}

		m.Clients["profile"] = client
		dbs.Profile = client.Database(cfg.ProfileDBName)
		m.logger.Info().Str("database", cfg.ProfileDBName).Msg("Connected to Profile MongoDB")
	} else {
		m.logger.Info().Msg("Profile MongoDB not configured - service will start without it")
	}

	m.logger.Info().Msg("MongoDB connections established")

	return dbs
}

func (m *MultiMongoClient) Disconnect(ctx context.Context) {
	for name, client := range m.Clients {
		if client == nil {
			continue
		}

		if err := client.Disconnect(ctx); err != nil {
			m.logger.Error().Err(err).Str("database", name).Msg("Failed to disconnect from MongoDB")
		} else {
			m.logger.Info().Str("database", name).Msg("MongoDB connection closed")
		}
	}
}
