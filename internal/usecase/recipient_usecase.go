package usecase

import (
	"context"
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/dto"
	"github.com/Sejutacita/ms-email-watcher/internal/entity"
	"github.com/Sejutacita/ms-email-watcher/internal/repository"
	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// READ-ONLY USECASE INTERFACE
// This service provides read-only access to recipient data for QA testing.
// No data modifications will be performed.
type RecipientUseCase interface {
	GetRecipients(ctx context.Context, date, status string, page, limit int) (*dto.RecipientsListResponse, error)
	GetRecipientByID(ctx context.Context, emailID string) (*dto.EmailContentResponse, error)
	GetDeliveryStatus(ctx context.Context, studentID, email string) (*dto.DeliveryStatusResponse, error)
	BatchValidation(ctx context.Context, studentIDs, emails []string) (*dto.BatchValidationResponse, error)
}

type recipientUseCase struct {
	emailPayloadRepo repository.EmailPayloadRepository
	logger           zerolog.Logger
}

func NewRecipientUseCase(emailPayloadRepo repository.EmailPayloadRepository, logger zerolog.Logger) RecipientUseCase {
	return &recipientUseCase{
		emailPayloadRepo: emailPayloadRepo,
		logger:           logger,
	}
}

func (u *recipientUseCase) GetRecipients(ctx context.Context, date, status string, page, limit int) (*dto.RecipientsListResponse, error) {
	// Set defaults
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var dateStart, dateEnd time.Time
	var err error

	if date != "" {
		dateStart, err = time.Parse("2006-01-02", date)
		if err != nil {
			return nil, err
		}
		dateEnd = dateStart.Add(24 * time.Hour)
	} else {
		now := time.Now()
		dateStart = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		dateEnd = dateStart.Add(24 * time.Hour)
	}

	offset := (page - 1) * limit

	payloads, total, err := u.emailPayloadRepo.GetRecipients(ctx, dateStart, dateEnd, status, limit, offset)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get recipients")
		return nil, err
	}

	// Convert to response format
	recipients := make([]dto.RecipientResponse, len(payloads))
	for i, payload := range payloads {
		recipients[i] = dto.RecipientResponse{
			ID:        payload.ID.Hex(),
			StudentID: payload.StudentID,
			Email:     payload.Payload.Email,
			Name:      payload.Payload.Name,
			Status:    payload.Status,
			SentAt:    payload.SentAt,
			JobsCount: len(payload.Payload.Jobs),
		}

		// Include job details for small result sets
		if len(payloads) <= 10 {
			jobs := make([]dto.JobRecommendationResponse, len(payload.Payload.Jobs))
			for j, job := range payload.Payload.Jobs {
				jobs[j] = dto.JobRecommendationResponse{
					Role:                job.Role,
					CompanyName:         job.CompanyName,
					SimilarityScore:     job.SimilarityScore,
					SalaryRange:         &job.SalaryRange,
					Location:            job.Location,
					CompanyIndustryName: job.CompanyIndustryName,
				}
			}
			recipients[i].Jobs = jobs
		}
	}

	pages := int((total + int64(limit) - 1) / int64(limit))

	return &dto.RecipientsListResponse{
		Recipients: recipients,
		Pagination: dto.PaginationResponse{
			Page:  page,
			Limit: limit,
			Total: total,
			Pages: pages,
		},
	}, nil
}

func (u *recipientUseCase) GetRecipientByID(ctx context.Context, emailID string) (*dto.EmailContentResponse, error) {
	objectID, err := primitive.ObjectIDFromHex(emailID)
	if err != nil {
		return nil, err
	}

	payload, err := u.emailPayloadRepo.GetEmailByID(ctx, objectID)
	if err != nil {
		u.logger.Error().Err(err).Str("emailID", emailID).Msg("Failed to get email by ID")
		return nil, err
	}

	if payload == nil {
		return nil, nil
	}

	// Convert jobs to response format
	jobs := make([]dto.JobRecommendationResponse, len(payload.Payload.Jobs))
	for i, job := range payload.Payload.Jobs {
		jobs[i] = dto.JobRecommendationResponse{
			Role:                job.Role,
			CompanyName:         job.CompanyName,
			SimilarityScore:     job.SimilarityScore,
			SalaryRange:         &job.SalaryRange,
			Location:            job.Location,
			CompanyIndustryName: job.CompanyIndustryName,
		}
	}

	return &dto.EmailContentResponse{
		EmailID: payload.ID.Hex(),
		Recipient: dto.RecipientResponse{
			ID:        payload.ID.Hex(),
			StudentID: payload.StudentID,
			Email:     payload.Payload.Email,
			Name:      payload.Payload.Name,
			Status:    payload.Status,
			SentAt:    payload.SentAt,
			JobsCount: len(payload.Payload.Jobs),
		},
		Payload: dto.EmailPayloadDataResponse{
			Jobs: jobs,
		},
		Delivery: dto.DeliveryInfoResponse{
			Status:     payload.Status,
			SentAt:     payload.SentAt,
			RetryCount: payload.RetryCount,
		},
	}, nil
}

func (u *recipientUseCase) GetDeliveryStatus(ctx context.Context, studentID, email string) (*dto.DeliveryStatusResponse, error) {
	now := time.Now()
	dateStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dateEnd := dateStart.Add(24 * time.Hour)

	var payload *entity.EmailPayload
	var err error

	if studentID != "" {
		payload, err = u.emailPayloadRepo.GetEmailByStudentID(ctx, studentID, dateStart, dateEnd)
	} else if email != "" {
		// Get by email - need to implement this method or use batch validation
		payloads, err := u.emailPayloadRepo.BatchValidate(ctx, []string{}, []string{email})
		if err == nil && len(payloads) > 0 {
			payload = &payloads[0]
		}
	}

	if err != nil {
		u.logger.Error().Err(err).Str("studentID", studentID).Str("email", email).Msg("Failed to get delivery status")
		return nil, err
	}

	if payload == nil {
		return &dto.DeliveryStatusResponse{
			Found: false,
		}, nil
	}

	// Convert jobs to response format
	jobs := make([]dto.JobRecommendationResponse, len(payload.Payload.Jobs))
	for i, job := range payload.Payload.Jobs {
		jobs[i] = dto.JobRecommendationResponse{
			Role:            job.Role,
			CompanyName:     job.CompanyName,
			SimilarityScore: job.SimilarityScore,
		}
	}

	return &dto.DeliveryStatusResponse{
		Found: true,
		DeliveryStatus: &dto.DeliveryStatusDetail{
			EmailID:        payload.ID.Hex(),
			Status:         payload.Status,
			SentAt:         payload.SentAt,
			RecipientEmail: payload.Payload.Email,
			JobsDelivered:  len(payload.Payload.Jobs),
		},
		Recommendations: jobs,
	}, nil
}

func (u *recipientUseCase) BatchValidation(ctx context.Context, studentIDs, emails []string) (*dto.BatchValidationResponse, error) {
	payloads, err := u.emailPayloadRepo.BatchValidate(ctx, studentIDs, emails)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to perform batch validation")
		return nil, err
	}

	// Create a map for quick lookup
	payloadMap := make(map[string]*entity.EmailPayload)
	for i := range payloads {
		payload := &payloads[i]
		payloadMap[payload.StudentID] = payload
		payloadMap[payload.Payload.Email] = payload
	}

	var results []dto.BatchValidationItem
	var summary dto.BatchValidationSummary

	// Process student IDs
	for _, studentID := range studentIDs {
		item := dto.BatchValidationItem{
			StudentID: studentID,
		}

		if payload, exists := payloadMap[studentID]; exists {
			item.Email = payload.Payload.Email
			item.Delivered = payload.Status == "sent"
			item.JobsCount = len(payload.Payload.Jobs)
			item.Status = payload.Status
			if payload.SentAt != nil {
				item.DeliveredAt = payload.SentAt
			}
			if payload.Status == "sent" {
				summary.Delivered++
			} else if payload.Status == "failed" {
				summary.Failed++
			}
		} else {
			summary.NotFound++
		}

		results = append(results, item)
		summary.TotalChecked++
	}

	// Process emails (avoiding duplicates)
	processedEmails := make(map[string]bool)
	for _, email := range emails {
		if processedEmails[email] {
			continue
		}
		processedEmails[email] = true

		item := dto.BatchValidationItem{
			Email: email,
		}

		if payload, exists := payloadMap[email]; exists {
			item.StudentID = payload.StudentID
			item.Delivered = payload.Status == "sent"
			item.JobsCount = len(payload.Payload.Jobs)
			item.Status = payload.Status
			if payload.SentAt != nil {
				item.DeliveredAt = payload.SentAt
			}
			if payload.Status == "sent" {
				summary.Delivered++
			} else if payload.Status == "failed" {
				summary.Failed++
			}
		} else {
			summary.NotFound++
		}

		results = append(results, item)
		summary.TotalChecked++
	}

	return &dto.BatchValidationResponse{
		Results: results,
		Summary: summary,
	}, nil
}
