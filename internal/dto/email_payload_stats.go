package dto

import (
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/entity"
)

type EmailPayloadStatsResponse struct {
	TotalCount   int64     `json:"total_count"`
	SentCount    int64     `json:"sent_count"`
	PendingCount int64     `json:"pending_count"`
	FailedCount  int64     `json:"failed_count"`
	RecordCount  int64     `json:"record_count"`
	Date         time.Time `json:"date"`
}

type TodayEmailCountResponse struct {
	Count int64     `json:"count"`
	Date  time.Time `json:"date"`
}

type WeeklyEmailCountResponse struct {
	Count     int64     `json:"count"`
	WeekStart time.Time `json:"week_start"`
	WeekEnd   time.Time `json:"week_end"`
}

type EmailPayloadListResponse struct {
	EmailPayloads []entity.EmailPayload `json:"email_payloads"`
	Total         int64                 `json:"total"`
	Limit         int                   `json:"limit"`
	Offset        int                   `json:"offset"`
	WeekStart     time.Time             `json:"week_start"`
	WeekEnd       time.Time             `json:"week_end"`
}
