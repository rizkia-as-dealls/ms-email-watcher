package usecase

import (
	"context"
	"fmt"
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
	GetLast30DaysActiveUsers(ctx context.Context) (*dto.Last30DaysActiveUsersResponse, error)
	GetTodaySessionStats(ctx context.Context) (*dto.TodaySessionStatsResponse, error)
	GetWeeklySessionStats(ctx context.Context) (*dto.WeeklySessionStatsResponse, error)
	GetTotalSessionCount(ctx context.Context) (int64, error)
	GetTodayEmailPayloadStats(ctx context.Context, status string) (*dto.EmailPayloadStatsResponse, error)
	GetTodayEmailCount(ctx context.Context, status string) (*dto.TodayEmailCountResponse, error)
	GetWeeklyEmailCount(ctx context.Context, status string) (*dto.WeeklyEmailCountResponse, error)
	GetEmailPayloadsByWeekAndEmail(ctx context.Context, email, status string, limit, offset int) (*dto.EmailPayloadListResponse, error)
	GetTodayStatistics(ctx context.Context, date string) (*dto.TodayEmailStatisticsResponse, error)
	GetEmailListByHourRange(ctx context.Context, req dto.EmailListRequest) (*dto.EmailListResponse, error)
	GetEmailListByTimeRange(ctx context.Context, req dto.EmailListRequest) (*dto.EmailListResponse, error)
	GetWeeklyStatistics(ctx context.Context, year, week int) (*dto.WeeklyEmailStatisticsResponse, error)
}

type statsUseCase struct {
	emailPayloadRepo      repository.EmailPayloadRepository
	userSessionRepo       repository.UserSessionRepository
	sessionCountRepo      repository.SessionCountRepository
	emailPayloadStatsRepo repository.EmailPayloadStatsRepository
	logger                zerolog.Logger
}

func NewStatsUseCase(emailPayloadRepo repository.EmailPayloadRepository, userSessionRepo repository.UserSessionRepository, sessionCountRepo repository.SessionCountRepository, emailPayloadStatsRepo repository.EmailPayloadStatsRepository, logger zerolog.Logger) StatsUseCase {
	return &statsUseCase{
		emailPayloadRepo:      emailPayloadRepo,
		userSessionRepo:       userSessionRepo,
		sessionCountRepo:      sessionCountRepo,
		emailPayloadStatsRepo: emailPayloadStatsRepo,
		logger:                logger,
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

func (u *statsUseCase) GetLast30DaysActiveUsers(ctx context.Context) (*dto.Last30DaysActiveUsersResponse, error) {
	now := time.Now()
	// For last 30 days: from 30 days ago until now
	thirtyDaysAgo := now.AddDate(0, 0, -30)
	startDate := time.Date(thirtyDaysAgo.Year(), thirtyDaysAgo.Month(), thirtyDaysAgo.Day(), 0, 0, 0, 0, now.Location())
	endDate := now

	// Get total unique active users for last 30 days
	count, err := u.userSessionRepo.GetLast30DaysUserSessions(ctx, startDate, endDate)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get last 30 days active users")
		return nil, err
	}

	return &dto.Last30DaysActiveUsersResponse{
		Count:     count,
		StartDate: startDate,
		EndDate:   endDate,
	}, nil
}

func (u *statsUseCase) GetTodaySessionStats(ctx context.Context) (*dto.TodaySessionStatsResponse, error) {
	aggregation, err := u.sessionCountRepo.GetTodaySessionStats(ctx)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get today's session stats")
		return nil, err
	}

	now := time.Now()
	// Use local timezone for display (but query uses UTC)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Check if no records found
	if aggregation.RecordCount == 0 {
		return &dto.TodaySessionStatsResponse{
			TotalCount:              0,
			StudentCount:            0,
			HasJobPreferenceCount:   0,
			HasWorkExperienceCount:  0,
			HasJobApplicationsCount: 0,
			Date:                    today,
			RecordCount:             0,
		}, nil
	}

	return &dto.TodaySessionStatsResponse{
		TotalCount:              aggregation.TotalCount,
		StudentCount:            aggregation.StudentCount,
		HasJobPreferenceCount:   aggregation.HasJobPreferenceCount,
		HasWorkExperienceCount:  aggregation.HasWorkExperienceCount,
		HasJobApplicationsCount: aggregation.HasJobApplicationsCount,
		Date:                    today,
		RecordCount:             aggregation.RecordCount,
	}, nil
}

func (u *statsUseCase) GetWeeklySessionStats(ctx context.Context) (*dto.WeeklySessionStatsResponse, error) {
	now := time.Now()
	// From Sunday 6:00 AM to next Sunday 6:00 AM (use UTC for query)
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday()), 6, 0, 0, 0, time.UTC)
	weekEnd := weekStart.Add(7 * 24 * time.Hour)

	aggregation, err := u.sessionCountRepo.GetWeeklySessionStats(ctx, weekStart, weekEnd)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get weekly session stats")
		return nil, err
	}

	// Check if no records found
	if aggregation.RecordCount == 0 {
		return &dto.WeeklySessionStatsResponse{
			TotalCount:              0,
			StudentCount:            0,
			HasJobPreferenceCount:   0,
			HasWorkExperienceCount:  0,
			HasJobApplicationsCount: 0,
			WeekStart:               weekStart,
			WeekEnd:                 weekEnd,
			RecordCount:             0,
		}, nil
	}

	return &dto.WeeklySessionStatsResponse{
		TotalCount:              aggregation.TotalCount,
		StudentCount:            aggregation.StudentCount,
		HasJobPreferenceCount:   aggregation.HasJobPreferenceCount,
		HasWorkExperienceCount:  aggregation.HasWorkExperienceCount,
		HasJobApplicationsCount: aggregation.HasJobApplicationsCount,
		WeekStart:               weekStart,
		WeekEnd:                 weekEnd,
		RecordCount:             aggregation.RecordCount,
	}, nil
}

func (u *statsUseCase) GetTotalSessionCount(ctx context.Context) (int64, error) {
	count, err := u.sessionCountRepo.GetTotalSessionCount(ctx)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get total session count")
		return 0, err
	}

	return count, nil
}

func (u *statsUseCase) GetTodayEmailPayloadStats(ctx context.Context, status string) (*dto.EmailPayloadStatsResponse, error) {
	aggregation, err := u.emailPayloadStatsRepo.GetTodayEmailStats(ctx, status)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get today's email payload stats")
		return nil, err
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return &dto.EmailPayloadStatsResponse{
		TotalCount:   aggregation.TotalCount,
		SentCount:    aggregation.SentCount,
		PendingCount: aggregation.PendingCount,
		FailedCount:  aggregation.FailedCount,
		RecordCount:  aggregation.RecordCount,
		Date:         today,
	}, nil
}

func (u *statsUseCase) GetTodayEmailCount(ctx context.Context, status string) (*dto.TodayEmailCountResponse, error) {
	count, err := u.emailPayloadRepo.CountTodayEmails(ctx, status)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get today's email count")
		return nil, err
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return &dto.TodayEmailCountResponse{
		Count: count,
		Date:  today,
	}, nil
}

func (u *statsUseCase) GetWeeklyEmailCount(ctx context.Context, status string) (*dto.WeeklyEmailCountResponse, error) {
	count, err := u.emailPayloadRepo.CountWeeklyEmails(ctx, status)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get weekly email count")
		return nil, err
	}

	now := time.Now()
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday()), 0, 0, 0, 0, now.Location())
	weekEnd := weekStart.Add(7 * 24 * time.Hour)

	return &dto.WeeklyEmailCountResponse{
		Count:     count,
		WeekStart: weekStart,
		WeekEnd:   weekEnd,
	}, nil
}

func (u *statsUseCase) GetEmailPayloadsByWeekAndEmail(ctx context.Context, email, status string, limit, offset int) (*dto.EmailPayloadListResponse, error) {
	// Set default pagination values
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	// Calculate week boundaries
	now := time.Now()
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday()), 0, 0, 0, 0, now.Location())
	weekEnd := weekStart.Add(7 * 24 * time.Hour)

	payloads, total, err := u.emailPayloadRepo.GetEmailPayloadsByWeekAndEmail(ctx, email, status, weekStart, weekEnd, limit, offset)
	if err != nil {
		u.logger.Error().Err(err).Str("email", email).Str("status", status).Msg("Failed to get email payloads by week and email")
		return nil, err
	}

	return &dto.EmailPayloadListResponse{
		EmailPayloads: payloads,
		Total:         total,
		Limit:         limit,
		Offset:        offset,
		WeekStart:     weekStart,
		WeekEnd:       weekEnd,
	}, nil
}

func (u *statsUseCase) GetTodayStatistics(ctx context.Context, date string) (*dto.TodayEmailStatisticsResponse, error) {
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

	stats, err := u.emailPayloadRepo.GetCompleteEmailStats(ctx, dateStart, dateEnd)
	if err != nil {
		u.logger.Error().Err(err).Msg("Failed to get today statistics")
		return nil, err
	}

	return stats, nil
}

func (u *statsUseCase) GetEmailListByHourRange(ctx context.Context, req dto.EmailListRequest) (*dto.EmailListResponse, error) {
	req.SetDefaults()

	if err := req.Validate(); err != nil {
		return nil, err
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %w", err)
	}

	var startHour, endHour int
	if req.Hour != nil {
		startHour = *req.Hour
		endHour = startHour + 1
	} else {
		startHour = *req.StartHour
		endHour = *req.EndHour
	}

	resp, err := u.emailPayloadRepo.GetEmailListByHourRange(ctx, date, startHour, endHour, req.Status, req.Limit)
	if err != nil {
		u.logger.Error().Err(err).Int("startHour", startHour).Int("endHour", endHour).Msg("Failed to get email list by hour range")
		return nil, err
	}

	return resp, nil
}

func (u *statsUseCase) GetWeeklyStatistics(ctx context.Context, year, week int) (*dto.WeeklyEmailStatisticsResponse, error) {
	// Calculate week start and end dates from ISO week number
	weekStart := getWeekStart(year, week)
	weekEnd := weekStart.Add(7 * 24 * time.Hour)

	stats, err := u.emailPayloadRepo.GetWeeklyEmailStats(ctx, weekStart, weekEnd)
	if err != nil {
		u.logger.Error().Err(err).Int("year", year).Int("week", week).Msg("Failed to get weekly statistics")
		return nil, err
	}

	return stats, nil
}

func (u *statsUseCase) GetEmailListByTimeRange(ctx context.Context, req dto.EmailListRequest) (*dto.EmailListResponse, error) {
	if req.StartTime == nil || req.EndTime == nil {
		return nil, fmt.Errorf("start_time and end_time are required")
	}

	resp, err := u.emailPayloadRepo.GetEmailListByTimeRange(ctx, *req.StartTime, *req.EndTime, req.Status, req.Limit)
	if err != nil {
		u.logger.Error().Err(err).Time("start", *req.StartTime).Time("end", *req.EndTime).Msg("Failed to get email list by time range")
		return nil, err
	}

	return resp, nil
}

// getWeekStart calculates the Monday of the specified ISO week and year
func getWeekStart(year, week int) time.Time {
	// January 4th is always in the first week of the year
	jan4 := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)

	// Find the Monday of week 1
	week1Monday := jan4.Add(-time.Duration((int(jan4.Weekday())+6)%7) * 24 * time.Hour)

	// Calculate the Monday of the requested week
	weekStart := week1Monday.Add(time.Duration(week-1) * 7 * 24 * time.Hour)

	return weekStart
}
