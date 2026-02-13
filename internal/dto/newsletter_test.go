package dto

import (
	"testing"
	"time"
)

func TestEmailListRequest_SetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		req      EmailListRequest
		expected int
	}{
		{
			name:     "default limit should be 100",
			req:      EmailListRequest{},
			expected: 100,
		},
		{
			name:     "custom limit should be preserved",
			req:      EmailListRequest{Limit: 50},
			expected: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.req.SetDefaults()
			if tt.req.Limit != tt.expected {
				t.Errorf("expected limit %d, got %d", tt.expected, tt.req.Limit)
			}
		})
	}
}

func TestEmailListRequest_Validate(t *testing.T) {
	hour14 := 14
	hour16 := 16

	tests := []struct {
		name    string
		req     EmailListRequest
		wantErr bool
	}{
		{
			name: "valid single hour",
			req: EmailListRequest{
				Date: "2026-02-13",
				Hour: &hour14,
			},
			wantErr: false,
		},
		{
			name: "valid hour range",
			req: EmailListRequest{
				Date:      "2026-02-13",
				StartHour: &hour14,
				EndHour:   &hour16,
			},
			wantErr: false,
		},
		{
			name: "missing date",
			req: EmailListRequest{
				Hour: &hour14,
			},
			wantErr: true,
		},
		{
			name: "missing hour parameters",
			req: EmailListRequest{
				Date: "2026-02-13",
			},
			wantErr: true,
		},
		{
			name: "invalid hour - negative",
			req: EmailListRequest{
				Date: "2026-02-13",
				Hour: func() *int { h := -1; return &h }(),
			},
			wantErr: true,
		},
		{
			name: "invalid hour - too high",
			req: EmailListRequest{
				Date: "2026-02-13",
				Hour: func() *int { h := 24; return &h }(),
			},
			wantErr: true,
		},
		{
			name: "invalid range - start >= end",
			req: EmailListRequest{
				Date:      "2026-02-13",
				StartHour: &hour16,
				EndHour:   &hour14,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestHourlyStat(t *testing.T) {
	stat := HourlyStat{
		Hour:    14,
		Sent:    10,
		Pending: 2,
		Failed:  1,
	}

	if stat.Hour != 14 {
		t.Errorf("expected hour 14, got %d", stat.Hour)
	}
	if stat.Sent != 10 {
		t.Errorf("expected sent 10, got %d", stat.Sent)
	}
	if stat.Pending != 2 {
		t.Errorf("expected pending 2, got %d", stat.Pending)
	}
	if stat.Failed != 1 {
		t.Errorf("expected failed 1, got %d", stat.Failed)
	}
}

func TestTodayEmailStatisticsResponse(t *testing.T) {
	now := time.Now()
	resp := TodayEmailStatisticsResponse{
		Date:            now,
		TotalRecipients: 100,
		EmailsSent:      80,
		TotalSent:       90,
		Pending:         10,
		Failed:          20,
		DeliveryRate:    80.0,
		SuccessRate:     88.89,
		HourlyDistribution: []HourlyStat{
			{Hour: 0, Sent: 0, Pending: 0, Failed: 0},
			{Hour: 14, Sent: 10, Pending: 2, Failed: 1},
		},
	}

	if resp.TotalRecipients != 100 {
		t.Errorf("expected total_recipients 100, got %d", resp.TotalRecipients)
	}
	if len(resp.HourlyDistribution) != 2 {
		t.Errorf("expected 2 hourly stats, got %d", len(resp.HourlyDistribution))
	}
}
