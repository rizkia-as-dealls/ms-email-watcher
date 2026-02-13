package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	// Application
	Env         string
	Port        string
	RoutePrefix string
	LogLevel    string

	// MongoDB Connections - Multi-database setup
	JobRetargetingMongoURL string
	JobRetargetingDBName   string
	JobPortalMongoURL      string
	JobPortalDBName        string
	ProfileMongoURL        string
	ProfileDBName          string

	// OpenTelemetry Tracing
	TracerEnabled             bool
	TracerExporter            string
	TracerZipkinCreateSpanURL string
	TracerServiceName         string
	TracerServiceVersion      string

	// GCP Configuration (auto-detected if empty)
	GCPProject string

	// Error Handling
	EnableStackTrace bool
}

func LoadConfig() *AppConfig {
	// Load from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	return &AppConfig{
		// Application
		Env:         getEnv("ENV", "development"),
		Port:        getEnv("APP_PORT", "3000"),
		RoutePrefix: getEnv("APP_ROUTE_PREFIX", "/v1/email-newsletter-qa"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		// MongoDB Connections - Multi-database setup
		JobRetargetingMongoURL: getEnv("JOB_RETARGETING_MONGO_URL", "mongodb://localhost:27017"),
		JobRetargetingDBName:   getEnv("JOB_RETARGETING_DB_NAME", "db-job-retargeting"),
		JobPortalMongoURL:      getEnv("JOB_PORTAL_MONGO_URL", "mongodb://localhost:27017"),
		JobPortalDBName:        getEnv("JOB_PORTAL_DB_NAME", "db-job-portal"),
		ProfileMongoURL:        getEnv("PROFILE_MONGO_URL", "mongodb://localhost:27017"),
		ProfileDBName:          getEnv("PROFILE_DB_NAME", "db-profile"),

		// OpenTelemetry Tracing
		TracerEnabled:             getEnvBool("TRACER_ENABLED", false),
		TracerExporter:            getEnv("TRACER_EXPORTER", "zipkin"),
		TracerZipkinCreateSpanURL: getEnv("TRACER_ZIPKIN_CREATE_SPAN_URL", "http://localhost:9411/api/v2/spans"),
		TracerServiceName:         getEnv("TRACER_SERVICE_NAME", "face-recognition"),
		TracerServiceVersion:      getEnv("TRACER_SERVICE_VERSION", "v1.0.0"),

		// Error Handling
		EnableStackTrace: getEnvBool("ENABLE_STACK_TRACE", false),
	}
}

// getEnv retrieves a string environment variable or returns the default value
func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return defaultVal
}

// getEnvInt retrieves an integer environment variable or returns the default value
func getEnvInt(key string, defaultVal int) int {
	if val, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}

// getEnvBool retrieves a boolean environment variable or returns the default value
func getEnvBool(key string, defaultVal bool) bool {
	if val, exists := os.LookupEnv(key); exists {
		if boolVal, err := strconv.ParseBool(val); err == nil {
			return boolVal
		}
	}
	return defaultVal
}
