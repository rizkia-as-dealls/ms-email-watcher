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

	// Simple match query and distinct count in Go instead of aggregation
	filter := bson.M{
		"created_at": bson.M{
			"$gte": startDate,
			"$lte": endDate,
		},
	}

	// Get distinct user IDs to count unique users
	userIDs, err := r.collection.Distinct(ctx, "userId", filter)
	if err != nil {
		return 0, fmt.Errorf("failed to get distinct user IDs: %w", err)
	}

	return int64(len(userIDs)), nil
}
