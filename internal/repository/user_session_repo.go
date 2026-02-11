package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// READ-ONLY USER SESSION REPOSITORY INTERFACE
// This service is designed for QA testing and monitoring only.
// All operations are read-only and will NOT modify any database data.
type UserSessionRepository interface {
	// Get count of unique active users in the last 30 days from Sunday
	GetLast30DaysUserSessions(ctx context.Context, startDate, endDate time.Time) (int64, error)
}

type userSessionRepo struct {
	collection *mongo.Collection
}

func NewUserSessionRepo(db *mongo.Database) UserSessionRepository {
	if db == nil {
		return &userSessionRepo{
			collection: nil,
		}
	}
	return &userSessionRepo{
		collection: db.Collection("usersessions"),
	}
}

func (r *userSessionRepo) GetLast30DaysUserSessions(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	if r.collection == nil {
		return 0, fmt.Errorf("profile database not available")
	}

	// Pipeline to count unique users in the last 30 days
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"created_at": bson.M{
					"$gte": startDate,
					"$lte": endDate,
				},
			},
		},
		{
			"$group": bson.M{
				"_id": "$userId",
			},
		},
		{
			"$count": "totalActiveUsers",
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result []bson.M
	if err = cursor.All(ctx, &result); err != nil {
		return 0, err
	}

	if len(result) == 0 {
		return 0, nil
	}

	// Safe type conversion for count
	var count int64
	switch v := result[0]["totalActiveUsers"].(type) {
	case int64:
		count = v
	case int32:
		count = int64(v)
	case int:
		count = int64(v)
	default:
		return 0, fmt.Errorf("unexpected type for count: %T", v)
	}

	return count, nil
}
