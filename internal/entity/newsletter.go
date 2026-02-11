package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Student struct {
	ID                primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserID            primitive.ObjectID   `bson:"userId" json:"user_id"`
	PublicEmail       string               `bson:"publicEmail" json:"public_email"`
	Name              string               `bson:"name" json:"name"`
	RolePreferenceIDs []primitive.ObjectID `bson:"rolePreferenceIds" json:"role_preference_ids"`
	WorkExperiences   []WorkExperience     `bson:"workExperiences" json:"work_experiences"`
	CreatedAt         time.Time            `bson:"createdAt" json:"created_at"`
	UpdatedAt         time.Time            `bson:"updatedAt" json:"updated_at"`
}

type WorkExperience struct {
	RoleID            primitive.ObjectID `bson:"roleId" json:"role_id"`
	CompanyName       string             `bson:"companyName" json:"company_name"`
	StartDate         time.Time          `bson:"startDate" json:"start_date"`
	EndDate           *time.Time         `bson:"endDate,omitempty" json:"end_date,omitempty"`
	CurrentlyOccupied bool               `bson:"currentlyOccupied" json:"currently_occupied"`
}

type UserSession struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"userId" json:"user_id"`
	CreatedAt time.Time          `bson:"createdAt" json:"created_at"`
	Platform  string             `bson:"platform" json:"platform"`
}

type JobApplication struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	StudentID primitive.ObjectID `bson:"studentId" json:"student_id"`
	JobID     string             `bson:"jobId" json:"job_id"`
	CreatedAt time.Time          `bson:"createdAt" json:"created_at"`
}

type StudentNewsletter struct {
	StudentID   primitive.ObjectID `bson:"studentId" json:"student_id"`
	Type        string             `bson:"type" json:"type"` // 'job'
	IsSubscribe bool               `bson:"isSubscribe" json:"is_subscribe"`
	SendAt      *time.Time         `bson:"sendAt,omitempty" json:"send_at,omitempty"`
	Name        string             `bson:"name" json:"name"`
	Email       string             `bson:"email" json:"email"`
	// Additional profile fields as needed
	RolePreferenceIDs []primitive.ObjectID `bson:"rolePreferenceIds,omitempty" json:"role_preference_ids,omitempty"`
	WorkExperiences   []WorkExperience     `bson:"workExperiences,omitempty" json:"work_experiences,omitempty"`
}

type Job struct {
	ID                     primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Role                   string              `bson:"role" json:"role"`
	Slug                   string              `bson:"slug" json:"slug"`
	JobRoleID              primitive.ObjectID  `bson:"jobRoleId" json:"job_role_id"`
	Location               JobLocation         `bson:"location" json:"location"`
	CompanyName            string              `bson:"companyName" json:"company_name"`
	CompanySlug            string              `bson:"companySlug" json:"company_slug"`
	SalaryRange            SalaryRange         `bson:"salaryRange" json:"salary_range"`
	ShowSalaryToApplicants bool                `bson:"showSalaryToApplicants" json:"show_salary_to_applicants"`
	EmploymentTypes        []string            `bson:"employmentTypes" json:"employment_types"`
	WorkplaceType          string              `bson:"workplaceType" json:"workplace_type"`
	CandidatePreference    CandidatePreference `bson:"candidatePreference" json:"candidate_preference"`
	CompanyIndustry        CompanyIndustry     `bson:"companyIndustry" json:"company_industry"`
	CreatedAt              time.Time           `bson:"createdAt" json:"created_at"`
	UpdatedAt              time.Time           `bson:"updatedAt" json:"updated_at"`
}

type JobLocation struct {
	City    LocationDetail `bson:"city" json:"city"`
	Country LocationDetail `bson:"country" json:"country"`
}

type LocationDetail struct {
	Name string `bson:"name" json:"name"`
}

type CandidatePreference struct {
	LastEducations []string `bson:"lastEducations" json:"last_educations"`
}

type CompanyIndustry struct {
	Name string `bson:"name" json:"name"`
}
