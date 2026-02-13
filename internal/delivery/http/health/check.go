package health

import (
	"context"
	"net/http"

	"github.com/Sejutacita/ms-email-watcher/internal/delivery/response"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Health godoc
// @Summary      Health Check
// @Description  Health check for service
// @Tags         health
// @Success      200  {object}  response.StandardResponse
// @Router       /readiness [get]
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) error {
	ctx, span := h.Tracer.Start(r.Context(), "health.handler.Check")
	defer span.End()

	mongoStatus := h.checkMongoDB()

	allHealthy := true
	for _, status := range mongoStatus {
		if !status {
			allHealthy = false
			break
		}
	}

	status := "ok"
	httpStatus := http.StatusOK
	if !allHealthy {
		status = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	return response.StandardSuccess(w, r.WithContext(ctx), httpStatus, "Service is healthy", map[string]interface{}{
		"status":  status,
		"mongodb": mongoStatus,
	})
}

func (h *HealthHandler) checkMongoDB() map[string]bool {
	result := make(map[string]bool)

	if h.MongoClient == nil || h.MongoClient.Clients == nil {
		result["jobRetargeting"] = false
		result["jobPortal"] = false
		result["profile"] = false
		return result
	}

	checkCtx, cancel := context.WithTimeout(context.Background(), 15*second)
	defer cancel()

	for name, client := range h.MongoClient.Clients {
		if client == nil {
			result[name] = false
			continue
		}

		err := client.Ping(checkCtx, readpref.Primary())
		if err != nil {
			err = client.Ping(context.Background(), readpref.Primary())
			if err != nil {
				h.Logger.Error().Err(err).Str("database", name).Msg("MongoDB health check failed")
				result[name] = false
			} else {
				result[name] = true
			}
		} else {
			result[name] = true
		}
	}

	if _, ok := result["job-retargeting"]; !ok {
		result["jobRetargeting"] = false
	}
	if _, ok := result["job-portal"]; !ok {
		result["jobPortal"] = false
	}
	if _, ok := result["profile"]; !ok {
		result["profile"] = false
	}

	return result
}

const second = 1
