package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// READ-ONLY REPOSITORY INTERFACE
// This service is designed for QA testing and monitoring only.
// All operations are read-only and will NOT modify any database data.
type EmailPayloadRepository interface {
	// Read-only operations for QA testing and monitoring
	GetWeeklyRecipients(ctx context.Context, weekStart, weekEnd time.Time) (int64, error)
	GetDailyStats(ctx context.Context, dateStart, dateEnd time.Time) (sent, failed, pending int64, err error)
	GetTodayEmails(ctx context.Context) (sent, pending, failed int64, err error)
	GetRecipients(ctx context.Context, dateStart, dateEnd time.Time, status string, limit, offset int) ([]entity.EmailPayload, int64, error)
	GetEmailByID(ctx context.Context, emailID primitive.ObjectID) (*entity.EmailPayload, error)
	GetEmailByStudentID(ctx context.Context, studentID string, dateStart, dateEnd time.Time) (*entity.EmailPayload, error)
	BatchValidate(ctx context.Context, studentIDs []string, emails []string) ([]entity.EmailPayload, error)
	CountTodayEmails(ctx context.Context, status string) (int64, error)
	CountWeeklyEmails(ctx context.Context, status string) (int64, error)
	GetEmailPayloadsByWeekAndEmail(ctx context.Context, email, status string, weekStart, weekEnd time.Time, limit, offset int) ([]entity.EmailPayload, int64, error)
}

type emailPayloadRepo struct {
	collection *mongo.Collection
}

func NewEmailPayloadRepo(db *mongo.Database) EmailPayloadRepository {
	if db == nil {
		return &emailPayloadRepo{
			collection: nil,
		}
	}
	return &emailPayloadRepo{
		collection: db.Collection("emailpayloads"),
	}
}

func (r *emailPayloadRepo) GetWeeklyRecipients(ctx context.Context, weekStart, weekEnd time.Time) (int64, error) {
	if r.collection == nil {
		return 0, fmt.Errorf("job retargeting database not available")
	}
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"createdAt": bson.M{
					"$gte": weekStart,
					"$lt":  weekEnd,
				},
			},
		},
		{
			"$group": bson.M{
				"_id": "$studentId",
			},
		},
		{
			"$count": "totalRecipient",
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, fmt.Errorf("failed to aggregate emailpayloads: %w", err)
	}
	defer cursor.Close(ctx)

	var result []bson.M
	if err = cursor.All(ctx, &result); err != nil {
		return 0, fmt.Errorf("failed to decode aggregation results: %w", err)
	}

	if len(result) == 0 {
		return 0, nil
	}

	// Safe type conversion for count
	var totalRecipients int64
	switch v := result[0]["totalRecipients"].(type) {
	case int64:
		totalRecipients = v
	case int32:
		totalRecipients = int64(v)
	case int:
		totalRecipients = int64(v)
	default:
		return 0, fmt.Errorf("unexpected type for totalRecipients: %T", v)
	}

	return totalRecipients, nil
}

func (r *emailPayloadRepo) GetDailyStats(ctx context.Context, dateStart, dateEnd time.Time) (sent, failed, pending int64, err error) {
	if r.collection == nil {
		return 0, 0, 0, fmt.Errorf("job retargeting database not available")
	}
	pipeline := []bson.M{
		{
			"$match": bson.M{
				"createdAt": bson.M{
					"$gte": dateStart,
					"$lt":  dateEnd,
				},
			},
		},
		{
			"$group": bson.M{
				"_id":   "$status",
				"count": bson.M{"$sum": 1},
			},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to aggregate emailpayloads for daily stats: %w", err)
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		return 0, 0, 0, fmt.Errorf("failed to decode daily stats aggregation results: %w", err)
	}

	for _, result := range results {
		// Safe type conversion for status
		var status string
		switch v := result["_id"].(type) {
		case string:
			status = v
		default:
			continue // Skip if status is not a string
		}

		// Safe type conversion for count
		var count int64
		switch v := result["count"].(type) {
		case int64:
			count = v
		case int32:
			count = int64(v)
		case int:
			count = int64(v)
		default:
			continue // Skip if count is not a number
		}

		switch status {
		case "sent":
			sent = count
		case "failed":
			failed = count
		case "pending":
			pending = count
		}
	}

	return sent, failed, pending, nil
}

func (r *emailPayloadRepo) GetTodayEmails(ctx context.Context) (sent, pending, failed int64, err error) {
	if r.collection == nil {
		return 0, 0, 0, fmt.Errorf("job retargeting database not available")
	}
	now := time.Now()
	dateStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dateEnd := dateStart.Add(24 * time.Hour)

	sentDaily, failedDaily, pending, err := r.GetDailyStats(ctx, dateStart, dateEnd)
	return sentDaily, failedDaily, pending, err
}

func (r *emailPayloadRepo) GetRecipients(ctx context.Context, dateStart, dateEnd time.Time, status string, limit, offset int) ([]entity.EmailPayload, int64, error) {
	if r.collection == nil {
		return nil, 0, fmt.Errorf("job retargeting database not available")
	}
	filter := bson.M{
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
	}

	if status != "" {
		filter["status"] = status
	}

	// Get total count
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Get documents with pagination
	findOptions := options.Find()
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})
	findOptions.SetSkip(int64(offset))
	findOptions.SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var payloads []entity.EmailPayload
	if err = cursor.All(ctx, &payloads); err != nil {
		return nil, 0, err
	}

	return payloads, total, nil
}

func (r *emailPayloadRepo) GetEmailByID(ctx context.Context, emailID primitive.ObjectID) (*entity.EmailPayload, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}
	var payload entity.EmailPayload
	err := r.collection.FindOne(ctx, bson.M{"_id": emailID}).Decode(&payload)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &payload, nil
}

func (r *emailPayloadRepo) GetEmailByStudentID(ctx context.Context, studentID string, dateStart, dateEnd time.Time) (*entity.EmailPayload, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}
	filter := bson.M{
		"studentId": studentID,
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
	}

	var payload entity.EmailPayload
	err := r.collection.FindOne(ctx, filter).Decode(&payload)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &payload, nil
}

func (r *emailPayloadRepo) BatchValidate(ctx context.Context, studentIDs []string, emails []string) ([]entity.EmailPayload, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}
	filter := bson.M{}

	if len(studentIDs) > 0 {
		filter["studentId"] = bson.M{"$in": studentIDs}
	}

	if len(emails) > 0 {
		filter["payload.email"] = bson.M{"$in": emails}
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var payloads []entity.EmailPayload
	if err = cursor.All(ctx, &payloads); err != nil {
		return nil, err
	}

	return payloads, nil
}

func (r *emailPayloadRepo) CountTodayEmails(ctx context.Context, status string) (int64, error) {
	if r.collection == nil {
		return 0, fmt.Errorf("job retargeting database not available")
	}

	now := time.Now()
	dateStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dateEnd := dateStart.Add(24 * time.Hour)

	filter := bson.M{
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
	}

	if status != "" {
		filter["status"] = status
	}

	count, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count today's emails: %w", err)
	}

	return count, nil
}

func (r *emailPayloadRepo) CountWeeklyEmails(ctx context.Context, status string) (int64, error) {
	if r.collection == nil {
		return 0, fmt.Errorf("job retargeting database not available")
	}

	now := time.Now()
	// Current week: from Sunday 00:00:00 to now
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-int(now.Weekday()), 0, 0, 0, 0, now.Location())

	filter := bson.M{
		"createdAt": bson.M{
			"$gte": weekStart,
		},
	}

	if status != "" {
		filter["status"] = status
	}

	count, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count weekly emails: %w", err)
	}

	return count, nil
}

func (r *emailPayloadRepo) GetEmailPayloadsByWeekAndEmail(ctx context.Context, email, status string, weekStart, weekEnd time.Time, limit, offset int) ([]entity.EmailPayload, int64, error) {
	if r.collection == nil {
		return nil, 0, fmt.Errorf("job retargeting database not available")
	}

	filter := bson.M{
		"payload.email": email,
		"createdAt": bson.M{
			"$gte": weekStart,
			"$lt":  weekEnd,
		},
	}

	if status != "" {
		filter["status"] = status
	}

	// Get total count
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count email payloads: %w", err)
	}

	// Get documents with pagination
	findOptions := options.Find()
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})
	findOptions.SetSkip(int64(offset))
	findOptions.SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find email payloads: %w", err)
	}
	defer cursor.Close(ctx)

	var payloads []entity.EmailPayload
	if err = cursor.All(ctx, &payloads); err != nil {
		return nil, 0, fmt.Errorf("failed to decode email payloads: %w", err)
	}

	return payloads, total, nil
}
