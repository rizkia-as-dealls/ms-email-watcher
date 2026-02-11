package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// READ-ONLY SESSION COUNT REPOSITORY INTERFACE
// This service is designed for QA testing and monitoring only.
// All operations are read-only and will NOT modify any database data.
type SessionCountRepository interface {
	GetTodaySessionStats(ctx context.Context) (*SessionStatsAggregation, error)
	GetWeeklySessionStats(ctx context.Context, weekStart, weekEnd time.Time) (*SessionStatsAggregation, error)
	GetTotalSessionCount(ctx context.Context) (int64, error)
}

type SessionStatsAggregation struct {
	TotalCount              int64
	StudentCount            int64
	HasJobPreferenceCount   int64
	HasWorkExperienceCount  int64
	HasJobApplicationsCount int64
	RecordCount             int64
}

type sessionCountRepo struct {
	collection *mongo.Collection
}

func NewSessionCountRepo(db *mongo.Database) SessionCountRepository {
	if db == nil {
		return &sessionCountRepo{
			collection: nil,
		}
	}
	return &sessionCountRepo{
		collection: db.Collection("usersessioncount"),
	}
}

func (r *sessionCountRepo) GetTodaySessionStats(ctx context.Context) (*SessionStatsAggregation, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}

	now := time.Now()
	// Today's date range: from 00:00:00 to 23:59:59 today
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	todayEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, time.UTC)

	// Simplified pipeline: just match documents, do calculations in Go
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"createdAt": bson.M{
					"$gte": todayStart,
					"$lte": todayEnd,
				},
			},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// Define struct for document parsing
	type SessionCountDoc struct {
		TotalCount              int64 `bson:"totalCount"`
		StudentCount            int64 `bson:"studentCount"`
		HasJobPreferenceCount   int64 `bson:"hasJobPreferenceCount"`
		HasWorkExperienceCount  int64 `bson:"hasWorkExperienceCount"`
		HasJobApplicationsCount int64 `bson:"hasJobApplicationsCount"`
	}

	var documents []SessionCountDoc
	if err = cursor.All(ctx, &documents); err != nil {
		return nil, err
	}

	// Do calculations in Go
	aggregation := &SessionStatsAggregation{}
	aggregation.RecordCount = int64(len(documents))

	for _, doc := range documents {
		aggregation.TotalCount += doc.TotalCount
		aggregation.StudentCount += doc.StudentCount
		aggregation.HasJobPreferenceCount += doc.HasJobPreferenceCount
		aggregation.HasWorkExperienceCount += doc.HasWorkExperienceCount
		aggregation.HasJobApplicationsCount += doc.HasJobApplicationsCount
	}

	return aggregation, nil
}

func (r *sessionCountRepo) GetWeeklySessionStats(ctx context.Context, weekStart, weekEnd time.Time) (*SessionStatsAggregation, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}

	// Weekly pipeline with specific date range format
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"createdAt": bson.M{
					"$gte": weekStart,
					"$lt":  weekEnd,
				},
			},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// Define struct for document parsing
	type SessionCountDoc struct {
		TotalCount              int64 `bson:"totalCount"`
		StudentCount            int64 `bson:"studentCount"`
		HasJobPreferenceCount   int64 `bson:"hasJobPreferenceCount"`
		HasWorkExperienceCount  int64 `bson:"hasWorkExperienceCount"`
		HasJobApplicationsCount int64 `bson:"hasJobApplicationsCount"`
	}

	var documents []SessionCountDoc
	if err = cursor.All(ctx, &documents); err != nil {
		return nil, err
	}

	// Do calculations in Go
	aggregation := &SessionStatsAggregation{}
	aggregation.RecordCount = int64(len(documents))

	for _, doc := range documents {
		aggregation.TotalCount += doc.TotalCount
		aggregation.StudentCount += doc.StudentCount
		aggregation.HasJobPreferenceCount += doc.HasJobPreferenceCount
		aggregation.HasWorkExperienceCount += doc.HasWorkExperienceCount
		aggregation.HasJobApplicationsCount += doc.HasJobApplicationsCount
	}

	return aggregation, nil
}

func (r *sessionCountRepo) GetTotalSessionCount(ctx context.Context) (int64, error) {
	if r.collection == nil {
		return 0, fmt.Errorf("job retargeting database not available")
	}

	count, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return 0, err
	}

	return count, nil
}
