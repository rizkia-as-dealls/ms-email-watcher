APP_NAME=email-newsletter-qa
BUILD_DIR=bin
CMD_SERVER=./cmd/server
SWAG=swag

.PHONY: all swag build run dev clean install test watch lint-fix curl-health curl-recipients curl-recipients-paged curl-recipients-status curl-recipients-date curl-recipient curl-delivery curl-stats-today curl-stats-daily curl-stats-weekly curl-batch-validate curl-batch-validate-example curl-test-all

all: dev

# ==================== Setup ====================

# Install development dependencies
install:
	@echo "Installing dependency packages..."
	go mod download
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/vektra/mockery/v2@latest
	go install github.com/air-verse/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# ==================== Development ====================

# Dev: Generate Swagger + Build + Run
dev:
	@$(MAKE) swag
	@$(MAKE) build
	@$(MAKE) run

# With Backend Compose
with-backend-compose: swag
	@docker-compose -p backend-compose --env-file ./.env up

# Run without building (hot reload friendly)
run-dev:
	@echo "Running app in development mode..."
	go run $(CMD_SERVER)

# Hot reload with Air
watch:
	@echo "Starting hot reload with Air..."
	@air

# ==================== Build ====================

# Build binary
build:
	@echo "🔨 Building app binary..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_SERVER)

# Run binary
run:
	@echo "🚀 Running app..."
	./$(BUILD_DIR)/$(APP_NAME)

# Clean build
clean:
	@echo "🧹 Cleaning build directory..."
	rm -rf $(BUILD_DIR)

# ==================== Documentation ====================

# Generate Swagger docs
swag:
	@echo "📚 Generating Swagger docs..."
	$(SWAG) init -g $(CMD_SERVER)/main.go -o ./docs

# ==================== Testing ====================

# Run all tests
test:
	@echo "🧪 Running all tests..."
	go test ./... -v

# Run unit tests only
unit-test:
	@echo "🧲 Running unit tests..."
	go test ./internal/usecase -v

# Run tests with coverage
test-coverage:
	@echo "📊 Running tests with coverage..."
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "📄 Coverage report: coverage.html"

# ==================== Docker ====================

# Docker Build and Run
docker-up:
	@echo "🐳 Starting Docker containers..."
	docker-compose up -d

# Docker stop
docker-down:
	@echo "🐳 Stopping Docker containers..."
	docker-compose down

# Docker Rebuild and Run
docker-rebuild:
	@echo "🐳 Rebuilding Docker containers..."
	docker-compose down --remove-orphans --volumes
	docker-compose build --no-cache
	docker-compose up -d

# View Docker logs
docker-logs:
	docker-compose logs -f

# ==================== Code Quality ====================

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Run golangci-lint
lint:
	@echo "Running golangci-lint..."
	@golangci-lint run ./...

# Run golangci-lint with auto-fix
lint-fix:
	@echo "Running golangci-lint with auto-fix..."
	@golangci-lint run --fix ./...

# Tidy go modules
tidy:
	@echo "Tidying go modules..."
	go mod tidy

# ==================== API Testing ====================

# Default base URL
BASE_URL ?= http://localhost:3000/v1/email-newsletter-qa
BASE_URL ?= http://localhost:3000/v1/email-newsletter-qa

# Health check
curl-health:
	@echo "🏥 Health check..."
	@APP_PORT=$$(grep APP_PORT ./.env | cut -d'=' -f2); \
	curl -s -X GET "http://localhost:$$APP_PORT/readiness" | jq .

# Get recipients list
curl-recipients:
	@echo "📋 Get recipients list..."
	curl s -X GET "$(BASE_URL)/recipients" | jq .

# Get recipients with pagination
curl-recipients-paged:
	@echo "📋 Get recipients with pagination..."
	@if [ -z "$(PAGE)" ]; then PAGE=1; fi; \
	if [ -z "$(LIMIT)" ]; then LIMIT=10; fi; \
	curl -s -X GET "$(BASE_URL)/recipients?page=$(PAGE)&limit=$(LIMIT)" | jq .

# Get recipients by status
curl-recipients-status:
	@echo "📋 Get recipients by status..."
	@if [ -z "$(STATUS)" ]; then echo "Usage: make curl-recipients-status STATUS=pending|sent|failed"; exit 1; fi; \
	curl -s -X GET "$(BASE_URL)/recipients?status=$(STATUS)" | jq .

# Get recipients by date
curl-recipients-date:
	@echo "📋 Get recipients by date..."
	@if [ -z "$(DATE)" ]; then echo "Usage: make curl-recipients-date DATE=YYYY-MM-DD"; exit 1; fi; \
	curl -s -X GET "$(BASE_URL)/recipients?date=$(DATE)" | jq .

# Get specific recipient by ID
curl-recipient:
	@echo "👤 Get recipient by ID..."
	@if [ -z "$(ID)" ]; then echo "Usage: make curl-recipient ID=<recipient-id>"; exit 1; fi; \
	curl -s -X GET "$(BASE_URL)/recipients/$(ID)" | jq .

# Check delivery status
curl-delivery:
	@echo "📬 Check delivery status..."
	@if [ -z "$(EMAIL)" ] && [ -z "$(STUDENT_ID)" ]; then echo "Usage: make curl-delivery EMAIL=<email> STUDENT_ID=<student-id> (provide at least one)"; exit 1; fi; \
	URL="$(BASE_URL)/delivery/check"; \
	if [ -n "$(EMAIL)" ]; then URL="$$URL?email=$(EMAIL)"; fi; \
	if [ -n "$(STUDENT_ID)" ]; then \
		if [ -n "$(EMAIL)" ]; then URL="$$URL&student_id=$(STUDENT_ID)"; else URL="$$URL?student_id=$(STUDENT_ID)"; fi; \
	fi; \
	curl -s -X GET "$$URL" | jq .

# Get today's email statistics
curl-stats-today:
	@echo "📊 Get today's email statistics..."
	curl -s -X GET "$(BASE_URL)/stats/emails/today" | jq .

# Get daily recipients statistics
curl-stats-daily:
	@echo "📊 Get daily recipients statistics..."
	@if [ -z "$(DATE)" ]; then \
		curl -s -X GET "$(BASE_URL)/stats/recipients/daily" | jq .; \
	else \
		curl -s -X GET "$(BASE_URL)/stats/recipients/daily?date=$(DATE)" | jq .; \
	fi

# Get weekly recipients statistics
curl-stats-weekly:
	@echo "📊 Get weekly recipients statistics..."
	curl -s -X GET "$(BASE_URL)/stats/recipients/weekly" | jq .

# Batch validation
curl-batch-validate:
	@echo "✅ Batch validation..."
	@if [ -z "$(FILE)" ]; then echo "Usage: make curl-batch-validate FILE=<json-file>"; exit 1; fi; \
	curl -s -X POST "$(BASE_URL)/validation/batch" \
		-H "Content-Type: application/json" \
		-d @"$(FILE)" | jq .

# Batch validation with example data
curl-batch-validate-example:
	@echo "✅ Batch validation with example data..."
	curl -s -X POST "$(BASE_URL)/validation/batch" \
		-H "Content-Type: application/json" \
		-d '{
			"emails": ["test1@example.com", "test2@example.com"],
			"student_ids": ["STU001", "STU002"]
		}' | jq .

# Test all endpoints
curl-test-all:
	@echo "🧪 Testing all endpoints..."
	@echo "=== Health Check ==="
	@$(MAKE) curl-health
	@echo ""
	@echo "=== Today's Stats ==="
	@$(MAKE) curl-stats-today
	@echo ""
	@echo "=== Weekly Stats ==="
	@$(MAKE) curl-stats-weekly
	@echo ""
	@echo "=== Recipients List (first 5) ==="
	@$(MAKE) curl-recipients PAGE=1 LIMIT=5
	@echo ""

# ==================== Help ====================

help:
	@echo "Available commands:"
	@echo ""
	@echo "  Setup:"
	@echo "    make install          - Install development dependencies"
	@echo ""
	@echo "  Development:"
	@echo "    make dev              - Generate docs, build, and run"
	@echo "    make watch            - Run with hot reload (Air)"
	@echo "    make run-dev          - Run without building (go run)"
	@echo ""
	@echo "  Build:"
	@echo "    make build            - Build application binary"
	@echo "    make run              - Run built binary"
	@echo "    make clean            - Remove build artifacts"
	@echo ""
	@echo "  Documentation:"
	@echo "    make swag             - Generate Swagger documentation"
	@echo ""
	@echo "  Testing:"
	@echo "    make test             - Run all tests"
	@echo "    make unit-test        - Run unit tests only"
	@echo "    make test-coverage    - Run tests with coverage report"
	@echo ""
	@echo "  API Testing (Curl):"
	@echo "    make curl-health                 - Health check"
	@echo "    make curl-recipients             - Get recipients list"
	@echo "    make curl-recipients-paged      - Get with pagination (PAGE=1 LIMIT=10)"
	@echo "    make curl-recipients-status      - Get by status (STATUS=pending|sent|failed)"
	@echo "    make curl-recipients-date        - Get by date (DATE=YYYY-MM-DD)"
	@echo "    make curl-recipient ID=<id>      - Get specific recipient"
	@echo "    make curl-delivery EMAIL=<email> STUDENT_ID=<id> - Check delivery status"
	@echo "    make curl-stats-today            - Today's email statistics"
	@echo "    make curl-stats-daily DATE=<date> - Daily stats (optional date)"
	@echo "    make curl-stats-weekly           - Weekly recipients statistics"
	@echo "    make curl-batch-validate FILE=<json> - Batch validation from file"
	@echo "    make curl-batch-validate-example - Batch validation with sample data"
	@echo "    make curl-test-all               - Test all main endpoints"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-up        - Start Docker containers"
	@echo "    make docker-down      - Stop Docker containers"
	@echo "    make docker-rebuild   - Rebuild and start containers"
	@echo "    make docker-logs      - View container logs"
	@echo ""
	@echo "  Code Quality:"
	@echo "    make lint             - Run golangci-lint"
	@echo "    make lint-fix         - Run golangci-lint with auto-fix"
	@echo "    make fmt              - Format code"
	@echo "    make vet              - Run go vet"
	@echo "    make tidy             - Tidy go modules"
	@echo "  Variables:"
	@echo "    BASE_URL              - Override default base URL (http://localhost:3000/v1/email-newsletter-qa)"
	@echo ""
	@echo "  Setup:"
	@echo "    make install          - Install development dependencies"
	@echo ""
	@echo "  Development:"
	@echo "    make dev              - Generate docs, build, and run"
	@echo "    make watch            - Run with hot reload (Air)"
	@echo "    make run-dev          - Run without building (go run)"
	@echo ""
	@echo "  Build:"
	@echo "    make build            - Build application binary"
	@echo "    make run              - Run built binary"
	@echo "    make clean            - Remove build artifacts"
	@echo ""
	@echo "  Documentation:"
	@echo "    make swag             - Generate Swagger documentation"
	@echo ""
	@echo "  Testing:"
	@echo "    make test             - Run all tests"
	@echo "    make unit-test        - Run unit tests only"
	@echo "    make test-coverage    - Run tests with coverage report"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-up        - Start Docker containers"
	@echo "    make docker-down      - Stop Docker containers"
	@echo "    make docker-rebuild   - Rebuild and start containers"
	@echo "    make docker-logs      - View container logs"
	@echo ""
	@echo "  Code Quality:"
	@echo "    make lint             - Run golangci-lint"
	@echo "    make lint-fix         - Run golangci-lint with auto-fix"
	@echo "    make fmt              - Format code"
	@echo "    make vet              - Run go vet"
	@echo "    make tidy             - Tidy go modules"
