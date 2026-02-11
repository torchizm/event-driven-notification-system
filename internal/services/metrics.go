package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	// Redis keys for metrics
	metricsKeyPrefix         = "metrics:"
	metricsKeyTotalCreated   = metricsKeyPrefix + "total_created"
	metricsKeyTotalSent      = metricsKeyPrefix + "total_sent"
	metricsKeyTotalFailed    = metricsKeyPrefix + "total_failed"
	metricsKeyLatencySum     = metricsKeyPrefix + "latency_sum"
	metricsKeyLatencyCount   = metricsKeyPrefix + "latency_count"
	metricsKeyLastMinute     = metricsKeyPrefix + "last_minute"
	metricsKeyLastHour       = metricsKeyPrefix + "last_hour"
	notificationStatusPrefix = "notification:status:"
	notificationCreatedAtKey = "notification:created_at:"
)

// MetricsService tracks and provides notification metrics
type MetricsService struct {
	redis *redis.Client
}

// NewMetricsService creates a new metrics service
func NewMetricsService(redis *redis.Client) *MetricsService {
	return &MetricsService{redis: redis}
}

// Metrics represents current system metrics
type Metrics struct {
	TotalCreated     int64   `json:"total_created"`
	TotalSent        int64   `json:"total_sent"`
	TotalFailed      int64   `json:"total_failed"`
	SuccessRate      float64 `json:"success_rate"`
	AverageLatencyMs float64 `json:"average_latency_ms"`
	QueueDepth       int     `json:"queue_depth"`
	LastMinuteRate   float64 `json:"last_minute_rate"`
	LastHourRate     float64 `json:"last_hour_rate"`
	Timestamp        string  `json:"timestamp"`
}

// NotificationStatusUpdate represents a status update event
type NotificationStatusUpdate struct {
	NotificationID uuid.UUID `json:"notification_id"`
	Status         string    `json:"status"`
	Channel        string    `json:"channel,omitempty"`
	Message        string    `json:"message,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
}

// RecordCreated increments the total created counter
func (m *MetricsService) RecordCreated(ctx context.Context, notificationID uuid.UUID) error {
	pipe := m.redis.Pipeline()

	// Increment total created
	pipe.Incr(ctx, metricsKeyTotalCreated)

	// Store creation timestamp
	pipe.Set(ctx, notificationCreatedAtKey+notificationID.String(), time.Now().Unix(), 24*time.Hour)

	// Add to last minute and last hour sorted sets (score = timestamp)
	now := time.Now().Unix()
	pipe.ZAdd(ctx, metricsKeyLastMinute, redis.Z{Score: float64(now), Member: notificationID.String()})
	pipe.ZAdd(ctx, metricsKeyLastHour, redis.Z{Score: float64(now), Member: notificationID.String()})

	// Clean up old entries (older than 1 hour)
	oneHourAgo := now - 3600
	pipe.ZRemRangeByScore(ctx, metricsKeyLastMinute, "-inf", fmt.Sprintf("%d", now-60))
	pipe.ZRemRangeByScore(ctx, metricsKeyLastHour, "-inf", fmt.Sprintf("%d", oneHourAgo))

	_, err := pipe.Exec(ctx)
	return err
}

// RecordSent increments the total sent counter and records latency
func (m *MetricsService) RecordSent(ctx context.Context, notificationID uuid.UUID) error {
	pipe := m.redis.Pipeline()

	// Increment total sent
	pipe.Incr(ctx, metricsKeyTotalSent)

	// Calculate and record latency
	createdAtStr, err := m.redis.Get(ctx, notificationCreatedAtKey+notificationID.String()).Result()
	if err == nil {
		if createdAt, err := strconv.ParseInt(createdAtStr, 10, 64); err == nil {
			latencyMs := (time.Now().Unix() - createdAt) * 1000
			pipe.IncrBy(ctx, metricsKeyLatencySum, latencyMs)
			pipe.Incr(ctx, metricsKeyLatencyCount)
		}
	}

	_, err = pipe.Exec(ctx)
	return err
}

// RecordFailed increments the total failed counter
func (m *MetricsService) RecordFailed(ctx context.Context, notificationID uuid.UUID) error {
	return m.redis.Incr(ctx, metricsKeyTotalFailed).Err()
}

// GetMetrics retrieves current system metrics
func (m *MetricsService) GetMetrics(ctx context.Context, queueDepth int) (*Metrics, error) {
	pipe := m.redis.Pipeline()

	totalCreatedCmd := pipe.Get(ctx, metricsKeyTotalCreated)
	totalSentCmd := pipe.Get(ctx, metricsKeyTotalSent)
	totalFailedCmd := pipe.Get(ctx, metricsKeyTotalFailed)
	latencySumCmd := pipe.Get(ctx, metricsKeyLatencySum)
	latencyCountCmd := pipe.Get(ctx, metricsKeyLatencyCount)

	// Get counts for last minute and hour
	now := time.Now().Unix()
	lastMinuteCmd := pipe.ZCount(ctx, metricsKeyLastMinute, fmt.Sprintf("%d", now-60), fmt.Sprintf("%d", now))
	lastHourCmd := pipe.ZCount(ctx, metricsKeyLastHour, fmt.Sprintf("%d", now-3600), fmt.Sprintf("%d", now))

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		log.Printf("[Metrics] Error getting metrics: %v", err)
	}

	// Parse values with defaults
	totalCreated := parseInt64(totalCreatedCmd.Val())
	totalSent := parseInt64(totalSentCmd.Val())
	totalFailed := parseInt64(totalFailedCmd.Val())
	latencySum := parseInt64(latencySumCmd.Val())
	latencyCount := parseInt64(latencyCountCmd.Val())

	// Calculate rates
	var successRate float64
	totalProcessed := totalSent + totalFailed
	if totalProcessed > 0 {
		successRate = float64(totalSent) / float64(totalProcessed) * 100
	}

	var avgLatency float64
	if latencyCount > 0 {
		avgLatency = float64(latencySum) / float64(latencyCount)
	}

	lastMinuteCount, err := lastMinuteCmd.Result()
	if err != nil {
		log.Printf("[Metrics] Error getting last minute count: %v", err)
		lastMinuteCount = 0
	}

	lastHourCount, err := lastHourCmd.Result()
	if err != nil {
		log.Printf("[Metrics] Error getting last hour count: %v", err)
		lastHourCount = 0
	}

	return &Metrics{
		TotalCreated:     totalCreated,
		TotalSent:        totalSent,
		TotalFailed:      totalFailed,
		SuccessRate:      successRate,
		AverageLatencyMs: avgLatency,
		QueueDepth:       queueDepth,
		LastMinuteRate:   float64(lastMinuteCount) / 60.0, // per second
		LastHourRate:     float64(lastHourCount) / 3600.0, // per second
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// PublishStatusUpdate publishes a notification status update to Redis pub/sub
func (m *MetricsService) PublishStatusUpdate(ctx context.Context, update *NotificationStatusUpdate) error {
	// Store current status
	statusKey := notificationStatusPrefix + update.NotificationID.String()
	err := m.redis.Set(ctx, statusKey, update.Status, 24*time.Hour).Err()
	if err != nil {
		log.Printf("[Metrics] Error storing status: %v", err)
	}

	// Publish to pub/sub channel
	updateJSON, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("failed to marshal update: %w", err)
	}

	channel := "notification:updates:" + update.NotificationID.String()
	return m.redis.Publish(ctx, channel, updateJSON).Err()
}

// SubscribeToUpdates subscribes to status updates for a specific notification
func (m *MetricsService) SubscribeToUpdates(ctx context.Context, notificationID uuid.UUID) *redis.PubSub {
	channel := "notification:updates:" + notificationID.String()
	return m.redis.Subscribe(ctx, channel)
}

// GetNotificationStatus retrieves the current status of a notification
func (m *MetricsService) GetNotificationStatus(ctx context.Context, notificationID uuid.UUID) (string, error) {
	statusKey := notificationStatusPrefix + notificationID.String()
	status, err := m.redis.Get(ctx, statusKey).Result()
	if err == redis.Nil {
		return "pending", nil
	}
	return status, err
}

// Helper function to parse int64 with default
func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return val
}
