package dto

import (
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/entity"
)

type WeeklyRecipientsResponse struct {
	WeekStart       time.Time `json:"week_start"`
	WeekEnd         time.Time `json:"week_end"`
	TotalRecipients int64     `json:"total_recipients"`
	UniqueEmails    int64     `json:"unique_emails"`
	EmailsSent      int64     `json:"emails_sent"`
	DeliveryRate    float64   `json:"delivery_rate"`
}

type DailyRecipientsResponse struct {
	Date            time.Time `json:"date"`
	TotalRecipients int64     `json:"total_recipients"`
	EmailsSent      int64     `json:"emails_sent"`
	Failed          int64     `json:"failed"`
	DeliveryRate    float64   `json:"delivery_rate"`
}

type TodayEmailsResponse struct {
	Date        time.Time `json:"date"`
	TotalSent   int64     `json:"total_sent"`
	Pending     int64     `json:"pending"`
	Failed      int64     `json:"failed"`
	SuccessRate float64   `json:"success_rate"`
}

type RecipientResponse struct {
	ID        string                      `json:"id"`
	StudentID string                      `json:"student_id"`
	Email     string                      `json:"email"`
	Name      string                      `json:"name"`
	Status    string                      `json:"status"`
	SentAt    *time.Time                  `json:"sent_at,omitempty"`
	JobsCount int                         `json:"jobs_count"`
	Jobs      []JobRecommendationResponse `json:"jobs,omitempty"`
}

type JobRecommendationResponse struct {
	Role                string              `json:"role"`
	CompanyName         string              `json:"company_name"`
	SimilarityScore     float64             `json:"similarity_score"`
	SalaryRange         *entity.SalaryRange `json:"salary_range,omitempty"`
	Location            string              `json:"location,omitempty"`
	CompanyIndustryName string              `json:"company_industry_name,omitempty"`
}

type RecipientsListResponse struct {
	Recipients []RecipientResponse `json:"recipients"`
	Pagination PaginationResponse  `json:"pagination"`
}

type PaginationResponse struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
	Pages int   `json:"pages"`
}

type EmailContentResponse struct {
	EmailID   string                   `json:"email_id"`
	Recipient RecipientResponse        `json:"recipient"`
	Payload   EmailPayloadDataResponse `json:"payload"`
	Delivery  DeliveryInfoResponse     `json:"delivery"`
}

type EmailPayloadDataResponse struct {
	Jobs []JobRecommendationResponse `json:"jobs"`
}

type DeliveryInfoResponse struct {
	Status     string     `json:"status"`
	SentAt     *time.Time `json:"sent_at,omitempty"`
	RetryCount int        `json:"retry_count"`
}

type DeliveryStatusResponse struct {
	Found           bool                        `json:"found"`
	DeliveryStatus  *DeliveryStatusDetail       `json:"delivery_status,omitempty"`
	Recommendations []JobRecommendationResponse `json:"recommendations,omitempty"`
}

type DeliveryStatusDetail struct {
	EmailID        string     `json:"email_id"`
	Status         string     `json:"status"`
	SentAt         *time.Time `json:"sent_at,omitempty"`
	RecipientEmail string     `json:"recipient_email"`
	JobsDelivered  int        `json:"jobs_delivered"`
}

type BatchValidationRequest struct {
	StudentIDs []string `json:"student_ids,omitempty"`
	Emails     []string `json:"emails,omitempty"`
}

type BatchValidationItem struct {
	StudentID   string     `json:"student_id"`
	Email       string     `json:"email"`
	Delivered   bool       `json:"delivered"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	JobsCount   int        `json:"jobs_count"`
	Status      string     `json:"status"`
}

type BatchValidationResponse struct {
	Results []BatchValidationItem  `json:"results"`
	Summary BatchValidationSummary `json:"summary"`
}

type BatchValidationSummary struct {
	TotalChecked int `json:"total_checked"`
	Delivered    int `json:"delivered"`
	Failed       int `json:"failed"`
	NotFound     int `json:"not_found"`
}

type Last30DaysActiveUsersResponse struct {
	Count     int64     `json:"count"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type TodaySessionStatsResponse struct {
	TotalCount              int64     `json:"total_count"`
	StudentCount            int64     `json:"student_count"`
	HasJobPreferenceCount   int64     `json:"has_job_preference_count"`
	HasWorkExperienceCount  int64     `json:"has_work_experience_count"`
	HasJobApplicationsCount int64     `json:"has_job_applications_count"`
	Date                    time.Time `json:"date"`
	RecordCount             int64     `json:"record_count"`
}

type WeeklySessionStatsResponse struct {
	TotalCount              int64     `json:"total_count"`
	StudentCount            int64     `json:"student_count"`
	HasJobPreferenceCount   int64     `json:"has_job_preference_count"`
	HasWorkExperienceCount  int64     `json:"has_work_experience_count"`
	HasJobApplicationsCount int64     `json:"has_job_applications_count"`
	WeekStart               time.Time `json:"week_start"`
	WeekEnd                 time.Time `json:"week_end"`
	RecordCount             int64     `json:"record_count"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}
