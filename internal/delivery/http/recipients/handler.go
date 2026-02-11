package recipients

import (
	"encoding/json"
	"net/http"
	"strconv"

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
	uc     usecase.RecipientUseCase
}

func NewRecipientsHandler(logger zerolog.Logger, tracer tracer.Tracer, uc usecase.RecipientUseCase) *handler {
	return &handler{
		logger: logger,
		tracer: tracer,
		uc:     uc,
	}
}

// @Summary Get recipients list
// @Description Returns a paginated list of email recipients with optional filtering
// @Tags recipients
// @Accept json
// @Produce json
// @Param date query string false "Date in YYYY-MM-DD format (defaults to today)"
// @Param status query string false "Email status filter (pending, sent, failed)"
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 20, max: 100)"
// @Success 200 {object} dto.RecipientsListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /recipients [get]
func (h *handler) GetRecipients(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	// Parse query parameters
	date := r.URL.Query().Get("date")
	status := r.URL.Query().Get("status")

	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 20

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	result, err := h.uc.GetRecipients(ctx, date, status, page, limit)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get recipients")
		if err.Error() == "parsing time" {
			return apperror.ValidationError("Invalid date format. Use YYYY-MM-DD")
		}
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Get email content by ID
// @Description Returns detailed email content and delivery information
// @Tags recipients
// @Accept json
// @Produce json
// @Param id path string true "Email ID"
// @Success 200 {object} dto.EmailContentResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /recipients/{id} [get]
func (h *handler) GetRecipientByID(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	emailID := r.URL.Query().Get("id")
	if emailID == "" {
		// Try to get from path parameter (would need router support)
		emailID = r.PathValue("id")
	}

	if emailID == "" {
		return apperror.ValidationError("Email ID is required")
	}

	result, err := h.uc.GetRecipientByID(ctx, emailID)
	if err != nil {
		h.logger.Error().Err(err).Str("emailID", emailID).Msg("Failed to get recipient by ID")
		return apperror.InternalError(err)
	}

	if result == nil {
		return response.StandardError(w, r, http.StatusNotFound, "Email not found", "NOT_FOUND", nil, "")
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Check delivery status
// @Description Returns delivery status for a specific recipient
// @Tags recipients
// @Accept json
// @Produce json
// @Param student_id query string false "Student ID"
// @Param email query string false "Recipient email"
// @Success 200 {object} dto.DeliveryStatusResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /delivery/check [get]
func (h *handler) GetDeliveryStatus(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	studentID := r.URL.Query().Get("student_id")
	email := r.URL.Query().Get("email")

	if studentID == "" && email == "" {
		return apperror.ValidationError("Either student_id or email parameter is required")
	}

	result, err := h.uc.GetDeliveryStatus(ctx, studentID, email)
	if err != nil {
		h.logger.Error().Err(err).
			Str("studentID", studentID).
			Str("email", email).
			Msg("Failed to get delivery status")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

// @Summary Batch validation
// @Description Validates multiple recipients in bulk
// @Tags recipients
// @Accept json
// @Produce json
// @Param request body dto.BatchValidationRequest true "Batch validation request"
// @Success 200 {object} dto.BatchValidationResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /validation/batch [post]
func (h *handler) BatchValidation(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	var req dto.BatchValidationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return apperror.ValidationError("Invalid request body format")
	}

	// Validate request
	if len(req.StudentIDs) == 0 && len(req.Emails) == 0 {
		return apperror.ValidationError("Either student_ids or emails must be provided")
	}

	result, err := h.uc.BatchValidation(ctx, req.StudentIDs, req.Emails)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to perform batch validation")
		return apperror.InternalError(err)
	}

	return response.StandardSuccess(w, r, http.StatusOK, "Success", result)
}

