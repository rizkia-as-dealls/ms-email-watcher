# Email Job Newsletter QA Service

A clean and modular Golang microservice for QA testing and monitoring of the Email Job Newsletter system.

---

## Overview

This service provides **READ-ONLY** comprehensive QA testing capabilities for the Email Job Newsletter feature, enabling QA teams to:

- **Statistics & Reporting**: Monitor email delivery metrics and recipient statistics
- **Recipient Validation**: Verify email content and delivery status  
- **Batch Testing**: Validate multiple recipients in bulk
- **Delivery Monitoring**: Track email delivery success rates and failures

> **🔒 READ-ONLY SERVICE**: This service is designed for QA testing and monitoring only. It will **NEVER** modify, create, update, or delete any data in the connected databases. All operations are strictly read-only queries.

---

## Features

- **Weekly/Daily Statistics**: Track total recipients and emails sent
- **Recipient Details**: View detailed recipient data with job recommendations
- **Email Content Validation**: Verify email payloads and job lists
- **Delivery Status Check**: Monitor delivery status per recipient
- **Batch Validation**: Test multiple recipients simultaneously
- **Multi-Database Support**: Connect to db-job-retargeting, db-job-portal, and db-profile
- **Clean Architecture**: Modular and testable codebase

---

## Prerequisites

- **Go** 1.23+
- **MongoDB** (3 separate databases: db-job-retargeting, db-job-portal, db-profile)
- **Redis** (Optional, for caching)

---

## Getting Started

### 1. Clone and Setup Environment

```bash
# Copy environment file
cp .env.example .env

# Fill in your configuration in .env
# Configure all three MongoDB databases
```

### 2. Install Dependencies

```bash
make install
```

### 3. Start the Server

**Development Mode (Hot Reload):**
```bash
make run-dev
or
make with-backend-compose
```

**Standard Run:**
```bash
make run
```

The server will start at `http://localhost:3000` (default port).

### 4. Docker Support

You can also run the application using Docker Compose:

```bash
make with-backend-compose
```

---

## API Documentation

Swagger documentation is available at:
`http://localhost:3000/v1/email-newsletter-qa/swagger/index.html`

### Key Endpoints

#### Statistics
- **Weekly Recipients**: `GET /v1/email-newsletter-qa/stats/recipients/weekly`
- **Daily Recipients**: `GET /v1/email-newsletter-qa/stats/recipients/daily?date=2026-02-08`
- **Today's Emails**: `GET /v1/email-newsletter-qa/stats/emails/today`

#### Recipients
- **List Recipients**: `GET /v1/email-newsletter-qa/recipients?date=2026-02-08&status=sent&page=1&limit=20`
- **Email Details**: `GET /v1/email-newsletter-qa/recipients/{id}`
- **Delivery Check**: `GET /v1/email-newsletter-qa/delivery/check?student_id=xxx&email=xxx`

#### Batch Operations
- **Batch Validation**: `POST /v1/email-newsletter-qa/validation/batch`
  ```json
  {
    "student_ids": ["60a1b2c3d4e5f6789abcdef0"],
    "emails": ["student@example.com"]
  }
  ```

#### Health Check
- **Readiness**: `GET /readiness`

---

## Project Structure

```
email-newsletter-qa/
├── cmd/
│   └── server/
│       └── main.go             # Application entry point
├── config/
│   └── config.go               # Environment configuration loader (multi-database)
├── internal/
│   ├── delivery/
│   │   ├── http/
│   │   │   ├── health/         # Health check handlers
│   │   │   ├── middleware/     # HTTP middlewares
│   │   │   ├── recipients/     # QA recipient endpoints
│   │   │   ├── stats/         # QA statistics endpoints  
│   │   │   └── route.go        # Route definitions
│   │   └── response/           # Standardized API response helpers
│   ├── entity/                 # Newsletter domain entities
│   ├── dto/                   # Data transfer objects
│   ├── pkg/
│   │   ├── database/           # Multi-database MongoDB clients
│   │   └── logger/             # Logging utilities
│   ├── repository/             # Data access layer
│   └── usecase/                # Business logic layer
└── Makefile                    # Make commands
```

---

## Configuration

The service requires configuration for three MongoDB databases:

```bash
# Job Retargeting Database (for email payloads)
JOB_RETARGETING_MONGO_URL=mongodb://localhost:27017
JOB_RETARGETING_DB_NAME=db-job-retargeting

# Job Portal Database (for jobs, students, applications)
JOB_PORTAL_MONGO_URL=mongodb://localhost:27017  
JOB_PORTAL_DB_NAME=db-job-portal

# Profile Database (for user sessions)
PROFILE_MONGO_URL=mongodb://localhost:27017
PROFILE_DB_NAME=db-profile

# Application settings
APP_PORT=3000
APP_ROUTE_PREFIX=/v1/email-newsletter-qa
ENV=development
```

---

## QA Testing Capabilities

### 1. Delivery Statistics
- Total recipients for current week/day
- Total emails sent with success/failure rates
- Delivery trend analysis

### 2. Recipient Validation  
- Detailed recipient information with job lists
- Email content verification
- Individual delivery status

### 3. Batch Testing
- Validate multiple recipients simultaneously
- Comprehensive testing reports
- Error analysis and debugging

---

## Useful Commands

| Command | Description |
|---------|-------------|
| `make install` | Install dependencies |
| `make run-dev` | Run in development mode (no build) |
| `make watch` | Run with hot reload (Air) |
| `make build` | Build binary |
| `make test` | Run all tests |
| `make swag` | Generate Swagger docs |
| `make lint` | Run code linter |
| `make tidy` | Clean Go modules |
