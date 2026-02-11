package stats

import (
	"net/http"
	"strconv"

	"github.com/Sejutacita/ms-email-watcher/internal/delivery/response"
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

	// Get required email parameter
	email := r.URL.Query().Get("email")
	if email == "" {
		return apperror.ValidationError("Email parameter is required")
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
