package stats

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/delivery/response"
	"github.com/Sejutacita/ms-email-watcher/internal/dto"
	"github.com/Sejutacita/ms-email-watcher/internal/pkg/apperror"
	"github.com/Sejutacita/ms-email-watcher/internal/tracer"
	"github.com/Sejutacita/ms-email-watcher/internal/usecase"
	"github.com/rs/zerolog"
)

type handler struct {
	logger zerolog.Logger
	tracer tracer.Tracer
	uc     usecase.StatsUseCase
}

func NewStatsHandler(logger zerolog.Logger, tracer tracer.Tracer, uc usecase.StatsUseCase) *handler {
	return &handler{
		logger: logger,
		tracer: tracer,
		uc:     uc,
	}
}

// @Summary Get weekly recipients statistics
// @Description Returns the total number of unique recipients for the current week
// @Tags stats
// @Accept json
// @Produce json
// @Success 200 {object} dto.WeeklyRecipientsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/recipients/weekly [get]
func (h *handler) GetWeeklyRecipients(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	result, err := h.uc.GetWeeklyRecipients(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get weekly recipients")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get daily recipients statistics
// @Description Returns the recipient statistics for a specific date
// @Tags stats
// @Accept json
// @Produce json
// @Param date query string false "Date in YYYY-MM-DD format (defaults to today)"
// @Success 200 {object} dto.DailyRecipientsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/recipients/daily [get]
func (h *handler) GetDailyRecipients(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	date := r.URL.Query().Get("date")

	result, err := h.uc.GetDailyRecipients(ctx, date)
	if err != nil {
		h.logger.Error().Err(err).Str("date", date).Msg("Failed to get daily recipients")
		if err.Error() == "parsing time" {
			return apperror.ValidationError("Invalid date format. Use YYYY-MM-DD")
		}
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get today's email statistics
// @Description Returns email delivery statistics for today
// @Tags stats
// @Accept json
// @Produce json
// @Success 200 {object} dto.TodayEmailsResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/emails/today [get]
func (h *handler) GetTodayEmails(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	result, err := h.uc.GetTodayEmails(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get today's emails")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get last 30 days active users count
// @Description Returns the count of unique active users from usersessions collection in the last 30 days (from 30 days ago until now)
// @Tags stats
// @Accept json
// @Produce json
// @Success 200 {object} dto.Last30DaysActiveUsersResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/users/active-count [get]
func (h *handler) GetLast30DaysActiveUsers(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	result, err := h.uc.GetLast30DaysActiveUsers(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get last 30 days active users")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get today's session statistics
// @Description Returns aggregated session statistics for today from usersessioncount collection
// @Tags stats
// @Accept json
// @Produce json
// @Success 200 {object} dto.TodaySessionStatsResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/sessions/today [get]
func (h *handler) GetTodaySessionStats(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	result, err := h.uc.GetTodaySessionStats(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get today's session stats")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get weekly session statistics
// @Description Returns aggregated session statistics for current week from usersessioncount collection (Sunday 6:00 AM to next Sunday 6:00 AM)
// @Tags stats
// @Accept json
// @Produce json
// @Success 200 {object} dto.WeeklySessionStatsResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/sessions/weekly [get]
func (h *handler) GetWeeklySessionStats(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	result, err := h.uc.GetWeeklySessionStats(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get weekly session stats")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get today's email payload statistics
// @Description Returns email payload statistics for today from emailpayloads collection
// @Tags stats
// @Accept json
// @Produce json
// @Param status query string false "Filter by email status (sent, pending, failed)"
// @Success 200 {object} dto.EmailPayloadStatsResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/emails/payloads/today [get]
func (h *handler) GetTodayEmailPayloadStats(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	// Get status from query parameter
	status := r.URL.Query().Get("status")

	result, err := h.uc.GetTodayEmailPayloadStats(ctx, status)
	if err != nil {
		h.logger.Error().Err(err).Str("status", status).Msg("Failed to get today's email payload stats")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get total session count for debugging
// @Description Returns total count of all documents in usersessioncount collection
// @Tags stats
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/sessions/debug-total [get]
func (h *handler) GetTotalSessionCount(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	count, err := h.uc.GetTotalSessionCount(ctx)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get total session count")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", map[string]interface{}{
		"total_count": count,
	})
}

// @Summary Get today's email count
// @Description Returns the total count of emails sent today from emailpayloads collection with optional status filtering
// @Tags stats
// @Accept json
// @Produce json
// @Param status query string false "Filter by email status (sent, pending, failed). If not provided, counts all emails."
// @Success 200 {object} dto.TodayEmailCountResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/emails/count/today [get]
func (h *handler) GetTodayEmailCount(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	// Get status from query parameter
	status := r.URL.Query().Get("status")

	result, err := h.uc.GetTodayEmailCount(ctx, status)
	if err != nil {
		h.logger.Error().Err(err).Str("status", status).Msg("Failed to get today's email count")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get weekly email count
// @Description Returns the total count of emails sent this week from emailpayloads collection with optional status filtering
// @Tags stats
// @Accept json
// @Produce json
// @Param status query string false "Filter by email status (sent, pending, failed). If not provided, counts all emails."
// @Success 200 {object} dto.WeeklyEmailCountResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/emails/count/weekly [get]
func (h *handler) GetWeeklyEmailCount(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	// Get status from query parameter
	status := r.URL.Query().Get("status")

	result, err := h.uc.GetWeeklyEmailCount(ctx, status)
	if err != nil {
		h.logger.Error().Err(err).Str("status", status).Msg("Failed to get weekly email count")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get email payloads by week and email
// @Description Returns detailed email payloads for a specific email address within the current week from emailpayloads collection
// @Tags stats
// @Accept json
// @Produce json
// @Param email query string true "Email address to filter by"
// @Param status query string false "Filter by email status (sent, pending, failed). If not provided, returns all statuses."
// @Param limit query int false "Number of results per page (default: 10, max: 100)"
// @Param offset query int false "Number of results to skip (default: 0)"
// @Success 200 {object} dto.EmailPayloadListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/emails/list [get]
func (h *handler) GetEmailPayloadsByWeekAndEmail(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	// Check for week-based query parameters (new logic)
	weekStr := r.URL.Query().Get("week")
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")

	// Get email parameter for backward compatibility check
	email := r.URL.Query().Get("email")

	// If week/date/time parameters are present, use the new flexible endpoint
	if weekStr != "" || (startDateStr != "" && endDateStr != "") || (startTimeStr != "" && endTimeStr != "") {
		return h.getEmailListByFlexibleRange(w, r)
	}

	// Check for old date + hour range parameters (backward compatibility)
	date := r.URL.Query().Get("date")
	hourStr := r.URL.Query().Get("hour")
	startHourStr := r.URL.Query().Get("start_hour")
	endHourStr := r.URL.Query().Get("end_hour")

	// If date + hour parameters are present, use the hour range logic
	if date != "" && (hourStr != "" || (startHourStr != "" && endHourStr != "")) {
		return h.getEmailListByHourRange(w, r)
	}

	// If no new parameters but email is provided, use old behavior
	if email != "" {
		// Continue with old logic below
	} else {
		// Default: current week (when no parameters provided)
		return h.getEmailListByFlexibleRange(w, r)
	}

	// Get optional parameters
	status := r.URL.Query().Get("status")

	// Parse pagination parameters with defaults
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	offset := 0 // default
	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	result, err := h.uc.GetEmailPayloadsByWeekAndEmail(ctx, email, status, limit, offset)
	if err != nil {
		h.logger.Error().Err(err).Str("email", email).Str("status", status).Int("limit", limit).Int("offset", offset).Msg("Failed to get email payloads by week and email")
		return apperror.InternalError(err)
	}

	return response.StandardSuccessWithMeta(w, r, http.StatusOK, "Success", result, map[string]interface{}{
		"total":  result.Total,
		"limit":  result.Limit,
		"offset": result.Offset,
	})
}

// @Summary Get today email statistics
// @Description Returns comprehensive email statistics for today or specified date with hourly distribution
// @Tags stats
// @Accept json
// @Produce json
// @Param date query string false "Date in YYYY-MM-DD format (defaults to today)"
// @Success 200 {object} dto.TodayEmailStatisticsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/today [get]
func (h *handler) GetTodayStatistics(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	date := r.URL.Query().Get("date")

	result, err := h.uc.GetTodayStatistics(ctx, date)
	if err != nil {
		h.logger.Error().Err(err).Str("date", date).Msg("Failed to get today statistics")
		if err.Error() == "parsing time" {
			return apperror.ValidationError("Invalid date format. Use YYYY-MM-DD")
		}
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// getEmailListByHourRange handles the new email list by hour range logic
func (h *handler) getEmailListByHourRange(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	date := r.URL.Query().Get("date")
	hourStr := r.URL.Query().Get("hour")
	startHourStr := r.URL.Query().Get("start_hour")
	endHourStr := r.URL.Query().Get("end_hour")
	status := r.URL.Query().Get("status")
	limitStr := r.URL.Query().Get("limit")

	limit := 100 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	req := dto.EmailListRequest{
		Date:   date,
		Status: status,
		Limit:  limit,
	}

	if hourStr != "" {
		hour, err := strconv.Atoi(hourStr)
		if err != nil {
			return apperror.ValidationError("Invalid hour format")
		}
		req.Hour = &hour
	} else {
		startHour, err := strconv.Atoi(startHourStr)
		if err != nil {
			return apperror.ValidationError("Invalid start_hour format")
		}
		endHour, err := strconv.Atoi(endHourStr)
		if err != nil {
			return apperror.ValidationError("Invalid end_hour format")
		}
		req.StartHour = &startHour
		req.EndHour = &endHour
	}

	result, err := h.uc.GetEmailListByHourRange(ctx, req)
	if err != nil {
		h.logger.Error().Err(err).Str("date", date).Msg("Failed to get email list by hour range")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// getEmailListByFlexibleRange handles email list by week number, date range, or time range
func (h *handler) getEmailListByFlexibleRange(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	yearStr := r.URL.Query().Get("year")
	weekStr := r.URL.Query().Get("week")
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")
	status := r.URL.Query().Get("status")
	limitStr := r.URL.Query().Get("limit")

	limit := 100 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	var startTime, endTime time.Time
	var err error

	// Priority 1: Time range (most specific)
	if startTimeStr != "" && endTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			return apperror.ValidationError("Invalid start_time format. Use RFC3339 format (e.g., 2026-02-11T08:00:00Z)")
		}
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			return apperror.ValidationError("Invalid end_time format. Use RFC3339 format")
		}
	} else if startDateStr != "" && endDateStr != "" {
		// Priority 2: Date range
		startTime, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			return apperror.ValidationError("Invalid start_date format. Use YYYY-MM-DD")
		}
		endTime, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			return apperror.ValidationError("Invalid end_date format. Use YYYY-MM-DD")
		}
		endTime = endTime.Add(24 * time.Hour) // Include the full end date
	} else if weekStr != "" {
		// Priority 3: Week number (with optional year, defaults to current year)
		week, err := strconv.Atoi(weekStr)
		if err != nil {
			return apperror.ValidationError("Invalid week format")
		}

		year := time.Now().Year()
		if yearStr != "" {
			year, err = strconv.Atoi(yearStr)
			if err != nil {
				return apperror.ValidationError("Invalid year format")
			}
		}

		// Calculate week start (Monday) and end (Sunday)
		startTime = getWeekStart(year, week)
		endTime = startTime.Add(7 * 24 * time.Hour)
	} else {
		// Default: current week
		now := time.Now()
		_, currentWeek := now.ISOWeek()
		startTime = getWeekStart(now.Year(), currentWeek)
		endTime = startTime.Add(7 * 24 * time.Hour)
	}

	req := dto.EmailListRequest{
		StartTime: &startTime,
		EndTime:   &endTime,
		Status:    status,
		Limit:     limit,
	}

	result, err := h.uc.GetEmailListByTimeRange(ctx, req)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get email list by flexible range")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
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

// @Summary Get weekly email statistics
// @Description Returns comprehensive email statistics for a specific ISO week with daily distribution
// @Tags stats
// @Accept json
// @Produce json
// @Param year query int true "Year (e.g., 2026)"
// @Param week query int true "Week number (1-53)"
// @Success 200 {object} dto.WeeklyEmailStatisticsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /stats/weekly [get]
func (h *handler) GetWeeklyStatistics(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	yearStr := r.URL.Query().Get("year")
	weekStr := r.URL.Query().Get("week")

	if yearStr == "" || weekStr == "" {
		return apperror.ValidationError("Both year and week parameters are required")
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		return apperror.ValidationError("Invalid year format")
	}

	week, err := strconv.Atoi(weekStr)
	if err != nil {
		return apperror.ValidationError("Invalid week format")
	}

	result, err := h.uc.GetWeeklyStatistics(ctx, year, week)
	if err != nil {
		h.logger.Error().Err(err).Int("year", year).Int("week", week).Msg("Failed to get weekly statistics")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}
