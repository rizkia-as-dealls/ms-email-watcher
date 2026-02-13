package dto

import (
	"fmt"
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

type TodayEmailStatisticsResponse struct {
	Date               time.Time    `json:"date"`
	TotalRecipients    int64        `json:"total_recipients"`
	EmailsSent         int64        `json:"emails_sent"`
	TotalSent          int64        `json:"total_sent"`
	Pending            int64        `json:"pending"`
	Failed             int64        `json:"failed"`
	DeliveryRate       float64      `json:"delivery_rate"`
	SuccessRate        float64      `json:"success_rate"`
	HourlyDistribution []HourlyStat `json:"hourly_distribution"`
}

// Type aliases for backward compatibility
type DailyRecipientsResponse = TodayEmailStatisticsResponse
type TodayEmailsResponse = TodayEmailStatisticsResponse

type HourlyStat struct {
	Hour    int   `json:"hour"`
	Sent    int64 `json:"sent"`
	Pending int64 `json:"pending"`
	Failed  int64 `json:"failed"`
}

type EmailListResponse struct {
	Date       string         `json:"date"`
	HourRange  string         `json:"hour_range"`
	TotalCount int64          `json:"total_count"`
	Emails     []EmailSummary `json:"emails"`
}

type EmailSummary struct {
	Email  string     `json:"email"`
	Status string     `json:"status"`
	SentAt *time.Time `json:"sent_at"`
}

type EmailListRequest struct {
	Date      string     `form:"date" json:"date"`
	Hour      *int       `form:"hour" json:"hour"`
	StartHour *int       `form:"start_hour" json:"start_hour"`
	EndHour   *int       `form:"end_hour" json:"end_hour"`
	StartTime *time.Time `form:"start_time" json:"start_time"`
	EndTime   *time.Time `form:"end_time" json:"end_time"`
	Status    string     `form:"status" json:"status"`
	Limit     int        `form:"limit" json:"limit"`
}

func (r *EmailListRequest) SetDefaults() {
	if r.Limit == 0 {
		r.Limit = 100
	}
}

func (r *EmailListRequest) Validate() error {
	if r.Date == "" {
		return fmt.Errorf("date is required")
	}

	hasSingleHour := r.Hour != nil
	hasRangeHours := r.StartHour != nil && r.EndHour != nil

	if !hasSingleHour && !hasRangeHours {
		return fmt.Errorf("either hour or start_hour+end_hour is required")
	}

	if hasSingleHour {
		if *r.Hour < 0 || *r.Hour > 23 {
			return fmt.Errorf("hour must be between 0 and 23")
		}
	}

	if hasRangeHours {
		if *r.StartHour < 0 || *r.StartHour > 23 {
			return fmt.Errorf("start_hour must be between 0 and 23")
		}
		if *r.EndHour < 1 || *r.EndHour > 24 {
			return fmt.Errorf("end_hour must be between 1 and 24")
		}
		if *r.StartHour >= *r.EndHour {
			return fmt.Errorf("start_hour must be less than end_hour")
		}
	}

	return nil
}

type WeeklyEmailStatisticsResponse struct {
	Year              int         `json:"year"`
	WeekNumber        int         `json:"week_number"`
	WeekStart         time.Time   `json:"week_start"`
	WeekEnd           time.Time   `json:"week_end"`
	TotalRecipients   int64       `json:"total_recipients"`
	EmailsSent        int64       `json:"emails_sent"`
	TotalSent         int64       `json:"total_sent"`
	Pending           int64       `json:"pending"`
	Failed            int64       `json:"failed"`
	DeliveryRate      float64     `json:"delivery_rate"`
	SuccessRate       float64     `json:"success_rate"`
	DailyDistribution []DailyStat `json:"daily_distribution"`
}

type DailyStat struct {
	Day     int    `json:"day"`
	Date    string `json:"date"`
	Sent    int64  `json:"sent"`
	Pending int64  `json:"pending"`
	Failed  int64  `json:"failed"`
}

type WeeklyStatisticsRequest struct {
	Year int `form:"year" json:"year"`
	Week int `form:"week" json:"week"`
}

func (r *WeeklyStatisticsRequest) Validate() error {
	if r.Year == 0 {
		return fmt.Errorf("year is required")
	}
	if r.Week < 1 || r.Week > 53 {
		return fmt.Errorf("week must be between 1 and 53")
	}
	return nil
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
	Location            interface{}         `json:"location,omitempty"`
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
