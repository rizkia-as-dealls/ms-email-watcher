package usecase

import (
	"context"
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/dto"
	"github.com/Sejutacita/ms-email-watcher/internal/repository"
	"github.com/rs/zerolog"
)

// READ-ONLY USECASE INTERFACE
// This service provides read-only access to email newsletter data for QA testing.
// No data modifications will be performed.
type StatsUseCase interface {
	GetWeeklyRecipients(ctx context.Context) (*dto.WeeklyRecipientsResponse, error)
	GetDailyRecipients(ctx context.Context, date string) (*dto.DailyRecipientsResponse, error)
	GetTodayEmails(ctx context.Context) (*dto.TodayEmailsResponse, error)
}

type statsUseCase struct {
	emailPayloadRepo repository.EmailPayloadRepository
	logger           zerolog.Logger
}

func NewStatsUseCase(emailPayloadRepo repository.EmailPayloadRepository, logger zerolog.Logger) StatsUseCase {
	return &statsUseCase{
		emailPayloadRepo: emailPayloadRepo,
		logger:           logger,
	}
}

func (u *statsUseCase) GetWeeklyRecipients(ctx context.Context) (*dto.WeeklyRecipientsResponse, error) {
	now := time.Now()
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday()), 0, 0, 0, 0, now.Location())
	weekEnd := weekStart.Add(7 * 24 * time.Hour)

	// Get total unique recipients
	totalRecipients, err := u.emailPayloadRepo.GetWeeklyRecipients(ctx, weekStart, weekEnd)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get weekly recipients")
		return nil, err
	}

	// Get daily stats for the week to calculate emails sent
	sent, failed, _, err := u.emailPayloadRepo.GetDailyStats(ctx, weekStart, weekEnd)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get weekly email stats")
		return nil, err
	}

	emailsSent := sent
	uniqueEmails := totalRecipients // For now, assume 1:1, could be enhanced
	deliveryRate := float64(0)
	if emailsSent > 0 {
		deliveryRate = float64(sent-failed) / float64(emailsSent) * 100
	}

	return &dto.WeeklyRecipientsResponse{
		WeekStart:       weekStart,
		WeekEnd:         weekEnd,
		TotalRecipients: totalRecipients,
		UniqueEmails:    uniqueEmails,
		EmailsSent:      emailsSent,
		DeliveryRate:    deliveryRate,
	}, nil
}

func (u *statsUseCase) GetDailyRecipients(ctx context.Context, date string) (*dto.DailyRecipientsResponse, error) {
	var targetDate time.Time
	var err error

	if date == "" {
		targetDate = time.Now()
	} else {
		targetDate, err = time.Parse("2006-01-02", date)
		if err != nil {
			return nil, err
		}
	}

	dateStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, targetDate.Location())
	dateEnd := dateStart.Add(24 * time.Hour)

	sent, failed, _, err := u.emailPayloadRepo.GetDailyStats(ctx, dateStart, dateEnd)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get daily stats")
		return nil, err
	}

	totalRecipients := sent + failed
	deliveryRate := float64(0)
	if totalRecipients > 0 {
		deliveryRate = float64(sent) / float64(totalRecipients) * 100
	}

	return &dto.DailyRecipientsResponse{
		Date:            dateStart,
		TotalRecipients: totalRecipients,
		EmailsSent:      sent,
		Failed:          failed,
		DeliveryRate:    deliveryRate,
	}, nil
}

func (u *statsUseCase) GetTodayEmails(ctx context.Context) (*dto.TodayEmailsResponse, error) {
	sent, pending, _, err := u.emailPayloadRepo.GetTodayEmails(ctx)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get today's emails")
		return nil, err
	}

	total := sent + pending
	successRate := float64(0)
	if total > 0 {
		successRate = float64(sent) / float64(total) * 100
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return &dto.TodayEmailsResponse{
		Date:        today,
		TotalSent:   sent,
		Pending:     pending,
		Failed:      0,
		SuccessRate: successRate,
	}, nil
}
