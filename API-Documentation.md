# MS Email Watcher API Documentation

## Overview

This is a comprehensive API for monitoring and analyzing email payload data from the MS Email Watcher service. The API provides endpoints for statistics, recipient management, and email payload inspection.

## Base Configuration

- **Base URL**: `http://localhost:3000`
- **API Prefix**: `/v1/email-newsletter-qa` (configurable via `APP_ROUTE_PREFIX` environment variable)
- **Authentication**: Currently not enforced on most endpoints (JWT authentication available but not applied)

## Standard Response Format

All responses follow this standard format:

### Success Response
```json
{
  "request_id": "uuid",
  "trace_id": "uuid", 
  "message": "Success",
  "data": { ... }
}
```

### Error Response
```json
{
  "request_id": "uuid",
  "trace_id": "uuid",
  "message": "Error description",
  "data": {
    "error_code": "ERROR_CODE",
    "validation_errors": null
  }
}
```

## API Endpoints

### Health Check

#### `GET /readiness`
Service health check endpoint.

**Response**: 
```json
{
  "message": "Service is healthy",
  "data": {
    "status": "ok"
  }
}
```

---

## Statistics Endpoints

### Recipients Statistics

#### `GET /v1/email-newsletter-qa/stats/recipients/weekly`
Get weekly recipients statistics for the current week.

**Query Parameters**: None

**Response**:
```json
{
  "week_start": "2026-02-08T00:00:00+09:00",
  "week_end": "2026-02-15T00:00:00+09:00", 
  "total_recipients": 0,
  "unique_emails": 0,
  "emails_sent": 0,
  "delivery_rate": 0
}
```

#### `GET /v1/email-newsletter-qa/stats/recipients/daily`
Get daily recipients statistics for a specific date.

**Query Parameters**:
- `date` (optional): Date in YYYY-MM-DD format. Defaults to today.

**Response**:
```json
{
  "date": "2026-02-12T00:00:00+09:00",
  "total_recipients": 0,
  "emails_sent": 0,
  "failed": 0,
  "delivery_rate": 0
}
```

### Email Statistics

#### `GET /v1/email-newsletter-qa/stats/emails/today`
Get today's email statistics with detailed breakdown.

**Response**:
```json
{
  "date": "2026-02-12T00:00:00+09:00",
  "total_sent": 0,
  "pending": 0,
  "failed": 0,
  "success_rate": 0
}
```

#### `GET /v1/email-newsletter-qa/stats/emails/count/today`
Get today's email count with optional status filtering.

**Query Parameters**:
- `status` (optional): Filter by email status (`sent`, `pending`, `failed`). If not provided, counts all emails.

**Response**:
```json
{
  "count": 0,
  "date": "2026-02-12T00:00:00+09:00"
}
```

#### `GET /v1/email-newsletter-qa/stats/emails/count/weekly`
Get weekly email count with optional status filtering.

**Query Parameters**:
- `status` (optional): Filter by email status (`sent`, `pending`, `failed`). If not provided, counts all emails.

**Response**:
```json
{
  "count": 4,
  "week_start": "2026-02-08T00:00:00+09:00",
  "week_end": "2026-02-15T00:00:00+09:00"
}
```

#### `GET /v1/email-newsletter-qa/stats/emails/list`
**🔥 NEW**: Get detailed email payloads by week and user email with full document data.

**Required Query Parameters**:
- `email`: Email address to filter by

**Optional Query Parameters**:
- `status`: Filter by email status (`sent`, `pending`, `failed`)
- `limit`: Results per page (default: 10, max: 100)
- `offset`: Results to skip (default: 0)

**Response**:
```json
{
  "email_payloads": [
    {
      "id": "698ca048d6f1ffed061db508",
      "type": "job_recommendation",
      "status": "sent",
      "payload": {
        "name": "[DEBUG] Andi",
        "email": "andi.pratama@example.com",
        "jobs": [ ... ]
      },
      "student_id": "",
      "sent_at": "2026-02-11T08:01:00Z",
      "retry_count": 0,
      "created_at": "2026-02-11T08:00:00Z",
      "updated_at": "2026-02-11T08:00:00Z"
    }
  ],
  "total": 2,
  "limit": 10,
  "offset": 0,
  "week_start": "2026-02-08T00:00:00+09:00",
  "week_end": "2026-02-15T00:00:00+09:00"
}
```

### User Statistics

#### `GET /v1/email-newsletter-qa/stats/users/active-count`
Get count of active users in the last 30 days.

**Response**:
```json
{
  "count": 4,
  "start_date": "2026-01-13T00:00:00+09:00",
  "end_date": "2026-02-12T07:42:33.12006306+09:00"
}
```

### Session Statistics

#### `GET /v1/email-newsletter-qa/stats/sessions/today`
Get today's session statistics from user session data.

**Response**:
```json
{
  "total_count": 3,
  "student_count": 2,
  "has_job_preference_count": 2,
  "has_work_experience_count": 0,
  "has_job_applications_count": 2,
  "date": "2026-02-12T00:00:00+09:00",
  "record_count": 2
}
```

#### `GET /v1/email-newsletter-qa/stats/sessions/weekly`
Get weekly session statistics (Sunday 6:00 AM to next Sunday 6:00 AM).

**Response**:
```json
{
  "total_count": 309235,
  "student_count": 273234,
  "has_job_preference_count": 248660,
  "has_work_experience_count": 226621,
  "has_job_applications_count": 114246,
  "week_start": "2026-02-08T06:00:00Z",
  "week_end": "2026-02-15T06:00:00Z",
  "record_count": 44
}
```

#### `GET /v1/email-newsletter-qa/stats/sessions/debug-total`
Get total count of all session documents for debugging purposes.

**Response**:
```json
{
  "total_count": 45
}
```

---

## Recipients Endpoints

### Recipients Management

#### `GET /v1/email-newsletter-qa/recipients`
Get paginated list of email recipients with optional filtering.

**Optional Query Parameters**:
- `date`: Date in YYYY-MM-DD format (defaults to today)
- `status`: Email status filter (`pending`, `sent`, `failed`)
- `page`: Page number (default: 1)
- `limit`: Items per page (default: 20, max: 100)

**Response**:
```json
{
  "recipients": [],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 0,
    "pages": 0
  }
}
```

#### `GET /v1/email-newsletter-qa/recipients/{id}`
Get email content by specific ID.

**Path Parameters**:
- `id`: Email ID (MongoDB ObjectID)

**Response**: Full email payload document with all details.

#### `GET /v1/email-newsletter-qa/delivery/check`
Check delivery status for specific user.

**Query Parameters** (at least one required):
- `student_id`: Student ID
- `email`: Recipient email

**Response**:
```json
{
  "found": false,
  "delivery_status": "not_found",
  "details": {}
}
```

#### `POST /v1/email-newsletter-qa/validation/batch`
Batch validation of multiple recipients.

**Request Body**:
```json
{
  "student_ids": ["507f1f77bcf86cd799439011", "507f1f77bcf86cd799439012"],
  "emails": ["test1@example.com", "test2@example.com"]
}
```

**Response**:
```json
{
  "results": [
    {
      "student_id": "507f1f77bcf86cd799439011",
      "email": "",
      "delivered": false,
      "jobs_count": 0,
      "status": ""
    }
  ],
  "summary": {
    "total_checked": 4,
    "delivered": 0,
    "failed": 0,
    "not_found": 4
  }
}
```

---

## Documentation

#### `GET /v1/email-newsletter-qa/swagger/`
Access Swagger UI for interactive API documentation.

---

## Error Handling

### Common Error Codes

| Error Code | Description |
|------------|-------------|
| `VALIDATION_ERROR` | Request parameters are invalid or missing |
| `INTERNAL_ERROR` | Server encountered an internal error |
| `NOT_FOUND` | Resource not found |

### Common HTTP Status Codes

| Status | Meaning |
|--------|---------|
| `200` | Request successful |
| `400` | Bad request - validation failed |
| `404` | Endpoint not found or resource not found |
| `405` | Method not allowed |
| `500` | Internal server error |

### Important Test Cases

#### 404 Errors
```bash
# Nonexistent endpoint
GET /v1/email-newsletter-qa/nonexistent

# Invalid stats endpoint  
GET /v1/email-newsletter-qa/stats/nonexistent
```

#### Validation Errors
```bash
# Missing required email parameter
GET /v1/email-newsletter-qa/stats/emails/list

# Invalid date format
GET /v1/email-newsletter-qa/stats/recipients/daily?date=invalid-date

# Missing batch validation data
POST /v1/email-newsletter-qa/validation/batch
Content-Type: application/json
{}
```

#### Method Not Allowed
```bash
# Wrong HTTP method
POST /v1/email-newsletter-qa/stats/emails/today
```

---

## Usage Examples

### Get today's sent emails count
```bash
curl "http://localhost:3000/v1/email-newsletter-qa/stats/emails/count/today?status=sent"
```

### Get email payloads for specific user this week
```bash
curl "http://localhost:3000/v1/email-newsletter-qa/stats/emails/list?email=user@example.com&status=sent&limit=5"
```

### Check delivery status
```bash
curl "http://localhost:3000/v1/email-newsletter-qa/delivery/check?student_id=12345"
```

### Batch validation
```bash
curl -X POST "http://localhost:3000/v1/email-newsletter-qa/validation/batch" \
  -H "Content-Type: application/json" \
  -d '{"student_ids": ["123", "456"], "emails": ["test@example.com"]}'
```

---

## Postman Collection

A comprehensive Postman collection has been created (`MS-Email-Watcher-API.postman_collection.json`) that includes:

✅ All working endpoints with proper URL patterns  
✅ Test scripts for response validation  
✅ Error scenario testing (404, 400, 405)  
✅ Default variable values for easy testing  
✅ Detailed descriptions and examples  
✅ Pagination and filtering examples  

Import this collection into Postman and update the `baseUrl` variable if needed.

---

## Environment Variables

The API uses these environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | 3000 | Server port |
| `APP_ROUTE_PREFIX` | `/v1/email-newsletter-qa` | API path prefix |
| `JOB_RETARGETING_MONGO_URL` | - | MongoDB connection for email payloads |
| `LOG_LEVEL` | info | Logging level |

---

## Database Collections

The API queries these MongoDB collections:

### db-job-retargeting
- `emailpayloads`: Complete email payload documents with job recommendations
- `usersessioncount`: Session statistics data

### db-auth  
- `usersessions`: User session activity data

### db-job-portal
- `students`: Student information
- `jobs`: Job posting data
- `applications`: Job application records

---

## 🚀 New Features

The following endpoints were recently added to enhance API functionality:

1. **Email Count Today** - `/stats/emails/count/today`
2. **Email Count Weekly** - `/stats/emails/count/weekly` 
3. **Email Payloads List** - `/stats/emails/list` 🔥 **NEW**
   - Returns complete email payload documents
   - Supports week-based filtering
   - Full document details including job recommendations
   - Pagination support

All new endpoints follow the existing patterns and include comprehensive error handling and testing.