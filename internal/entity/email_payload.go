package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EmailPayload struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Type       string             `bson:"type" json:"type"`     // 'job_recommendation'
	Status     string             `bson:"status" json:"status"` // 'pending', 'sent', 'failed'
	Payload    EmailPayloadData   `bson:"payload" json:"payload"`
	StudentID  string             `bson:"studentId" json:"student_id"`
	SentAt     *time.Time         `bson:"sentAt,omitempty" json:"sent_at,omitempty"`
	Error      string             `bson:"error,omitempty" json:"error,omitempty"`
	RetryCount int                `bson:"retryCount" json:"retry_count"`
	CreatedAt  time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt  time.Time          `bson:"updatedAt" json:"updated_at"`
}

type EmailPayloadData struct {
	Name  string              `bson:"name" json:"name"`
	Email string              `bson:"email" json:"email"`
	Jobs  []JobRecommendation `bson:"jobs" json:"jobs"`
}

type JobRecommendation struct {
	Role                   string      `bson:"role" json:"role"`
	Slug                   string      `bson:"slug" json:"slug"`
	ShowSalaryToApplicants bool        `bson:"showSalaryToApplicants" json:"show_salary_to_applicants"`
	SalaryRange            SalaryRange `bson:"salaryRange" json:"salary_range"`
	Location               string      `bson:"location" json:"location"`
	CompanyName            string      `bson:"companyName" json:"company_name"`
	CompanySlug            string      `bson:"companySlug" json:"company_slug"`
	CompanyLogoUrl         string      `bson:"companyLogoUrl" json:"company_logo_url"`
	CompanyIndustryName    string      `bson:"companyIndustryName" json:"company_industry_name"`
	SimilarityScore        float64     `bson:"similarityScore" json:"similarity_score"`
	WorkplaceType          string      `bson:"workplaceType" json:"workplace_type"`
	EmploymentType         string      `bson:"employmentType" json:"employment_type"`
	LastEducations         []string    `bson:"lastEducations" json:"last_educations"`
}

type SalaryRange struct {
	Start int64 `bson:"start" json:"start"`
	End   int64 `bson:"end" json:"end"`
}
