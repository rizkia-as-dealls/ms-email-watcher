package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// READ-ONLY EMAIL PAYLOAD REPOSITORY INTERFACE
// This service is designed for QA testing and monitoring only.
// All operations are read-only and will NOT modify any database data.
type EmailPayloadStatsRepository interface {
	GetTodayEmailStats(ctx context.Context, status string) (*EmailPayloadStatsAggregation, error)
}

type EmailPayloadStatsAggregation struct {
	TotalCount   int64
	SentCount    int64
	PendingCount int64
	FailedCount  int64
	RecordCount  int64
}

type emailPayloadStatsRepo struct {
	collection *mongo.Collection
}

func NewEmailPayloadStatsRepo(db *mongo.Database) EmailPayloadStatsRepository {
	if db == nil {
		return &emailPayloadStatsRepo{
			collection: nil,
		}
	}
	return &emailPayloadStatsRepo{
		collection: db.Collection("emailpayloads"),
	}
}

func (r *emailPayloadStatsRepo) GetTodayEmailStats(ctx context.Context, status string) (*EmailPayloadStatsAggregation, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}

	now := time.Now()
	// Today's date range: from 00:00:00 to 23:59:59 today
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	todayEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, time.UTC)

	// Define struct for document parsing
	type EmailPayloadDoc struct {
		Status string `bson:"status"`
	}

	// Build match filter based on status parameter
	matchFilter := bson.M{
		"createdAt": bson.M{
			"$gte": todayStart,
			"$lt":  todayEnd,
		},
	}

	// Add status filter if provided
	if status != "" {
		matchFilter["status"] = status
	}

	// Simplified pipeline: just match documents, do calculations in Go
	pipeline := []bson.M{
		{"$match": matchFilter},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var documents []EmailPayloadDoc
	if err = cursor.All(ctx, &documents); err != nil {
		return nil, err
	}

	// Do calculations in Go
	aggregation := &EmailPayloadStatsAggregation{}
	aggregation.RecordCount = int64(len(documents))

	for _, doc := range documents {
		switch doc.Status {
		case "sent":
			aggregation.SentCount++
		case "pending":
			aggregation.PendingCount++
		case "failed":
			aggregation.FailedCount++
		}
		aggregation.TotalCount++
	}

	return aggregation, nil
}
