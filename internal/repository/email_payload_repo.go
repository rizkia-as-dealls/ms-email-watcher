package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Sejutacita/ms-email-watcher/internal/dto"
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
	GetCompleteEmailStats(ctx context.Context, dateStart, dateEnd time.Time) (*dto.TodayEmailStatisticsResponse, error)
	GetEmailListByHourRange(ctx context.Context, date time.Time, startHour, endHour int, status string, limit int) (*dto.EmailListResponse, error)
	GetEmailListByTimeRange(ctx context.Context, startTime, endTime time.Time, status string, limit int) (*dto.EmailListResponse, error)
	GetWeeklyEmailStats(ctx context.Context, weekStart, weekEnd time.Time) (*dto.WeeklyEmailStatisticsResponse, error)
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

	// Simple aggregation with minimal stages for unique recipient count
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
			"$count": "totalRecipients",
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

	// Simple match queries and count in Go instead of aggregation

	// Count sent emails
	sentFilter := bson.M{
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
		"status": "sent",
	}
	sent, err = r.collection.CountDocuments(ctx, sentFilter)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to count sent emails: %w", err)
	}

	// Count failed emails
	failedFilter := bson.M{
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
		"status": "failed",
	}
	failed, err = r.collection.CountDocuments(ctx, failedFilter)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to count failed emails: %w", err)
	}

	// Count pending emails
	pendingFilter := bson.M{
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
		"status": "pending",
	}
	pending, err = r.collection.CountDocuments(ctx, pendingFilter)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to count pending emails: %w", err)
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

func (r *emailPayloadRepo) GetCompleteEmailStats(ctx context.Context, dateStart, dateEnd time.Time) (*dto.TodayEmailStatisticsResponse, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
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
			"$facet": bson.M{
				"total": []bson.M{
					{"$count": "count"},
				},
				"by_status": []bson.M{
					{
						"$group": bson.M{
							"_id":   "$status",
							"count": bson.M{"$sum": 1},
						},
					},
				},
				"hourly_distribution": []bson.M{
					{
						"$group": bson.M{
							"_id": bson.M{
								"hour":   bson.M{"$hour": "$createdAt"},
								"status": "$status",
							},
							"count": bson.M{"$sum": 1},
						},
					},
				},
			},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate email stats: %w", err)
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode aggregation results: %w", err)
	}

	if len(results) == 0 {
		return &dto.TodayEmailStatisticsResponse{
			Date:               dateStart,
			HourlyDistribution: generateEmptyHourlyDistribution(),
		}, nil
	}

	result := results[0]
	_ = extractCount(result, "total")

	// Handle type assertions safely
	byStatusRaw, ok := result["by_status"].(primitive.A)
	if !ok {
		byStatusRaw = primitive.A{}
	}

	hourlyDataRaw, ok := result["hourly_distribution"].(primitive.A)
	if !ok {
		hourlyDataRaw = primitive.A{}
	}

	var sent, pending, failed int64
	statusMap := make(map[string]int64)
	for _, s := range byStatusRaw {
		statusDoc := s.(bson.M)
		status := statusDoc["_id"].(string)
		count := statusDoc["count"].(int32)
		statusMap[status] = int64(count)
	}

	sent = statusMap["sent"]
	failed = statusMap["failed"]
	pending = statusMap["pending"]

	totalRecipients := sent + failed
	totalSent := sent + pending

	var deliveryRate, successRate float64
	if totalRecipients > 0 {
		deliveryRate = float64(sent) / float64(totalRecipients) * 100
	}
	if totalSent > 0 {
		successRate = float64(sent) / float64(totalSent) * 100
	}

	hourlyDistribution := processHourlyData(hourlyDataRaw)

	return &dto.TodayEmailStatisticsResponse{
		Date:               dateStart,
		TotalRecipients:    totalRecipients,
		EmailsSent:         sent,
		TotalSent:          totalSent,
		Pending:            pending,
		Failed:             failed,
		DeliveryRate:       deliveryRate,
		SuccessRate:        successRate,
		HourlyDistribution: hourlyDistribution,
	}, nil
}

func (r *emailPayloadRepo) GetEmailListByHourRange(ctx context.Context, date time.Time, startHour, endHour int, status string, limit int) (*dto.EmailListResponse, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}

	dateStart := time.Date(date.Year(), date.Month(), date.Day(), startHour, 0, 0, 0, date.Location())
	dateEnd := time.Date(date.Year(), date.Month(), date.Day(), endHour, 0, 0, 0, date.Location())

	filter := bson.M{
		"createdAt": bson.M{
			"$gte": dateStart,
			"$lt":  dateEnd,
		},
	}

	if status != "" {
		filter["status"] = status
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count emails: %w", err)
	}

	findOptions := options.Find()
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})
	findOptions.SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find emails: %w", err)
	}
	defer cursor.Close(ctx)

	var payloads []entity.EmailPayload
	if err = cursor.All(ctx, &payloads); err != nil {
		return nil, fmt.Errorf("failed to decode emails: %w", err)
	}

	emails := make([]dto.EmailSummary, 0, len(payloads))
	for _, p := range payloads {
		emails = append(emails, dto.EmailSummary{
			Email:  p.Payload.Email,
			Status: p.Status,
			SentAt: p.SentAt,
		})
	}

	hourRange := fmt.Sprintf("%02d:00-%02d:00", startHour, endHour)

	return &dto.EmailListResponse{
		Date:       date.Format("2006-01-02"),
		HourRange:  hourRange,
		TotalCount: total,
		Emails:     emails,
	}, nil
}

func (r *emailPayloadRepo) GetEmailListByTimeRange(ctx context.Context, startTime, endTime time.Time, status string, limit int) (*dto.EmailListResponse, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
	}

	filter := bson.M{
		"createdAt": bson.M{
			"$gte": startTime,
			"$lt":  endTime,
		},
	}

	if status != "" {
		filter["status"] = status
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count emails: %w", err)
	}

	findOptions := options.Find()
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})
	findOptions.SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find emails: %w", err)
	}
	defer cursor.Close(ctx)

	var payloads []entity.EmailPayload
	if err = cursor.All(ctx, &payloads); err != nil {
		return nil, fmt.Errorf("failed to decode emails: %w", err)
	}

	emails := make([]dto.EmailSummary, 0, len(payloads))
	for _, p := range payloads {
		emails = append(emails, dto.EmailSummary{
			Email:  p.Payload.Email,
			Status: p.Status,
			SentAt: p.SentAt,
		})
	}

	timeRange := fmt.Sprintf("%s - %s", startTime.Format("2006-01-02 15:04"), endTime.Format("2006-01-02 15:04"))

	return &dto.EmailListResponse{
		Date:       startTime.Format("2006-01-02"),
		HourRange:  timeRange,
		TotalCount: total,
		Emails:     emails,
	}, nil
}

func (r *emailPayloadRepo) GetWeeklyEmailStats(ctx context.Context, weekStart, weekEnd time.Time) (*dto.WeeklyEmailStatisticsResponse, error) {
	if r.collection == nil {
		return nil, fmt.Errorf("job retargeting database not available")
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
			"$facet": bson.M{
				"by_status": []bson.M{
					{
						"$group": bson.M{
							"_id":   "$status",
							"count": bson.M{"$sum": 1},
						},
					},
				},
				"daily_distribution": []bson.M{
					{
						"$group": bson.M{
							"_id": bson.M{
								"day":    bson.M{"$dayOfWeek": "$createdAt"},
								"status": "$status",
							},
							"count": bson.M{"$sum": 1},
						},
					},
				},
			},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate weekly email stats: %w", err)
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode aggregation results: %w", err)
	}

	if len(results) == 0 {
		return generateEmptyWeeklyStats(weekStart, weekEnd), nil
	}

	result := results[0]

	// Handle type assertions safely
	byStatusRaw, ok := result["by_status"].(primitive.A)
	if !ok {
		byStatusRaw = primitive.A{}
	}

	dailyDataRaw, ok := result["daily_distribution"].(primitive.A)
	if !ok {
		dailyDataRaw = primitive.A{}
	}

	var sent, pending, failed int64
	statusMap := make(map[string]int64)
	for _, s := range byStatusRaw {
		statusDoc := s.(bson.M)
		status := statusDoc["_id"].(string)
		count := statusDoc["count"].(int32)
		statusMap[status] = int64(count)
	}

	sent = statusMap["sent"]
	failed = statusMap["failed"]
	pending = statusMap["pending"]

	totalRecipients := sent + failed
	totalSent := sent + pending

	var deliveryRate, successRate float64
	if totalRecipients > 0 {
		deliveryRate = float64(sent) / float64(totalRecipients) * 100
	}
	if totalSent > 0 {
		successRate = float64(sent) / float64(totalSent) * 100
	}

	_, weekNum := weekStart.ISOWeek()
	dailyDistribution := processDailyData(dailyDataRaw, weekStart)

	return &dto.WeeklyEmailStatisticsResponse{
		Year:              weekStart.Year(),
		WeekNumber:        weekNum,
		WeekStart:         weekStart,
		WeekEnd:           weekEnd,
		TotalRecipients:   totalRecipients,
		EmailsSent:        sent,
		TotalSent:         totalSent,
		Pending:           pending,
		Failed:            failed,
		DeliveryRate:      deliveryRate,
		SuccessRate:       successRate,
		DailyDistribution: dailyDistribution,
	}, nil
}

func extractCount(result bson.M, key string) int64 {
	arr, ok := result[key].([]bson.M)
	if !ok || len(arr) == 0 {
		return 0
	}
	count, ok := arr[0]["count"].(int64)
	if !ok {
		return 0
	}
	return count
}

func processHourlyData(hourlyData primitive.A) []dto.HourlyStat {
	hourMap := make(map[int]map[string]int64)

	for _, h := range hourlyData {
		hourDoc := h.(bson.M)
		idDoc := hourDoc["_id"].(bson.M)
		hour := idDoc["hour"].(int32)
		status := idDoc["status"].(string)
		count := hourDoc["count"].(int32)

		if hourMap[int(hour)] == nil {
			hourMap[int(hour)] = map[string]int64{
				"sent":    0,
				"pending": 0,
				"failed":  0,
			}
		}
		hourMap[int(hour)][status] = int64(count)
	}

	result := make([]dto.HourlyStat, 24)
	for i := 0; i < 24; i++ {
		result[i] = dto.HourlyStat{
			Hour:    i,
			Sent:    hourMap[i]["sent"],
			Pending: hourMap[i]["pending"],
			Failed:  hourMap[i]["failed"],
		}
	}

	return result
}

func generateEmptyHourlyDistribution() []dto.HourlyStat {
	result := make([]dto.HourlyStat, 24)
	for i := 0; i < 24; i++ {
		result[i] = dto.HourlyStat{
			Hour:    i,
			Sent:    0,
			Pending: 0,
			Failed:  0,
		}
	}
	return result
}

func generateEmptyWeeklyStats(weekStart, weekEnd time.Time) *dto.WeeklyEmailStatisticsResponse {
	_, weekNum := weekStart.ISOWeek()
	return &dto.WeeklyEmailStatisticsResponse{
		Year:              weekStart.Year(),
		WeekNumber:        weekNum,
		WeekStart:         weekStart,
		WeekEnd:           weekEnd,
		TotalRecipients:   0,
		EmailsSent:        0,
		TotalSent:         0,
		Pending:           0,
		Failed:            0,
		DeliveryRate:      0,
		SuccessRate:       0,
		DailyDistribution: generateEmptyDailyDistribution(weekStart),
	}
}

func processDailyData(dailyData primitive.A, weekStart time.Time) []dto.DailyStat {
	// MongoDB $dayOfWeek returns: 1=Sunday, 2=Monday, ..., 7=Saturday
	// We want: 0=Monday, 1=Tuesday, ..., 6=Sunday (ISO format)
	dayMap := make(map[int]map[string]int64)

	for _, d := range dailyData {
		dailyDoc := d.(bson.M)
		idDoc := dailyDoc["_id"].(bson.M)
		mongoDay := idDoc["day"].(int32)
		status := idDoc["status"].(string)
		count := dailyDoc["count"].(int32)

		// Convert MongoDB day (1-7, Sunday=1) to ISO day (0-6, Monday=0)
		var isoDay int
		switch mongoDay {
		case 1: // Sunday
			isoDay = 6
		case 2: // Monday
			isoDay = 0
		case 3: // Tuesday
			isoDay = 1
		case 4: // Wednesday
			isoDay = 2
		case 5: // Thursday
			isoDay = 3
		case 6: // Friday
			isoDay = 4
		case 7: // Saturday
			isoDay = 5
		}

		if dayMap[isoDay] == nil {
			dayMap[isoDay] = map[string]int64{
				"sent":    0,
				"pending": 0,
				"failed":  0,
			}
		}
		dayMap[isoDay][status] = int64(count)
	}

	result := make([]dto.DailyStat, 7)
	for i := 0; i < 7; i++ {
		dayDate := weekStart.Add(time.Duration(i) * 24 * time.Hour)
		result[i] = dto.DailyStat{
			Day:     i,
			Date:    dayDate.Format("2006-01-02"),
			Sent:    dayMap[i]["sent"],
			Pending: dayMap[i]["pending"],
			Failed:  dayMap[i]["failed"],
		}
	}

	return result
}

func generateEmptyDailyDistribution(weekStart time.Time) []dto.DailyStat {
	result := make([]dto.DailyStat, 7)
	for i := 0; i < 7; i++ {
		dayDate := weekStart.Add(time.Duration(i) * 24 * time.Hour)
		result[i] = dto.DailyStat{
			Day:     i,
			Date:    dayDate.Format("2006-01-02"),
			Sent:    0,
			Pending: 0,
			Failed:  0,
		}
	}
	return result
}
