package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"torchizm/event-driven-notification-system/internal/models"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
)

// NotificationChannelNotificationRepository defines the interface for junction table data access
type NotificationChannelNotificationRepository interface {
	Create(ctx context.Context, input models.CreateNotificationChannelNotificationInput) (*models.NotificationChannelNotification, error)
	GetByNotificationID(ctx context.Context, notificationID uuid.UUID) ([]*models.NotificationChannelNotification, error)
	GetPendingByNotificationID(ctx context.Context, notificationID uuid.UUID) ([]*models.NotificationChannelNotification, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, input models.UpdateChannelStatusInput) error
	IncrementRetryCount(ctx context.Context, id uuid.UUID) error
}

type notificationChannelNotificationRepository struct {
	db *pgxpool.Pool
}

// NewNotificationChannelNotificationRepository creates a new junction table repository
func NewNotificationChannelNotificationRepository(db *pgxpool.Pool) NotificationChannelNotificationRepository {
	return &notificationChannelNotificationRepository{db: db}
}

// Create creates a new junction record linking a notification to a channel
func (r *notificationChannelNotificationRepository) Create(ctx context.Context, input models.CreateNotificationChannelNotificationInput) (*models.NotificationChannelNotification, error) {
	query := `
		INSERT INTO notification_channels_notifications (
			notification_id, channel_id, recipients, status
		) VALUES ($1, $2, $3, $4)
		RETURNING id, notification_id, channel_id, recipients, status,
		          sent_at, failed_at, error_message, retry_count,
		          created_at, updated_at
	`

	var ncn models.NotificationChannelNotification
	err := r.db.QueryRow(ctx, query,
		input.NotificationID,
		input.ChannelID,
		input.Recipients,
		models.ChannelStatusPending,
	).Scan(
		&ncn.ID,
		&ncn.NotificationID,
		&ncn.ChannelID,
		&ncn.Recipients,
		&ncn.Status,
		&ncn.SentAt,
		&ncn.FailedAt,
		&ncn.ErrorMessage,
		&ncn.RetryCount,
		&ncn.CreatedAt,
		&ncn.UpdatedAt,
	)

	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to create notification channel junction", err)
	}

	return &ncn, nil
}

// GetByNotificationID retrieves all channel records for a notification (with channel details)
func (r *notificationChannelNotificationRepository) GetByNotificationID(ctx context.Context, notificationID uuid.UUID) ([]*models.NotificationChannelNotification, error) {
	query := `
		SELECT
			ncn.id, ncn.notification_id, ncn.channel_id, ncn.recipients, ncn.status,
			ncn.sent_at, ncn.failed_at, ncn.error_message, ncn.retry_count,
			ncn.created_at, ncn.updated_at,
			nc.id, nc.name, nc.type, nc.provider, nc.config, nc.is_active,
			nc.is_default, nc.priority, nc.rate_limit_per_min, nc.rate_limit_per_sec,
			nc.max_retries, nc.retry_delay_ms, nc.created_at, nc.updated_at
		FROM notification_channels_notifications ncn
		JOIN notification_channels nc ON ncn.channel_id = nc.id
		WHERE ncn.notification_id = $1
		ORDER BY nc.priority ASC, ncn.created_at ASC
	`

	rows, err := r.db.Query(ctx, query, notificationID)
	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to get notification channels", err)
	}
	defer rows.Close()

	var results []*models.NotificationChannelNotification
	for rows.Next() {
		var ncn models.NotificationChannelNotification
		var nc models.NotificationChannel

		err := rows.Scan(
			&ncn.ID,
			&ncn.NotificationID,
			&ncn.ChannelID,
			&ncn.Recipients,
			&ncn.Status,
			&ncn.SentAt,
			&ncn.FailedAt,
			&ncn.ErrorMessage,
			&ncn.RetryCount,
			&ncn.CreatedAt,
			&ncn.UpdatedAt,
			&nc.ID,
			&nc.Name,
			&nc.Type,
			&nc.Provider,
			&nc.Config,
			&nc.IsActive,
			&nc.IsDefault,
			&nc.Priority,
			&nc.RateLimitPerMin,
			&nc.RateLimitPerSec,
			&nc.MaxRetries,
			&nc.RetryDelayMs,
			&nc.CreatedAt,
			&nc.UpdatedAt,
		)

		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan notification channel", err)
		}

		ncn.Channel = &nc
		results = append(results, &ncn)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating notification channels", err)
	}

	return results, nil
}

// GetPendingByNotificationID retrieves only pending channel records for a notification
func (r *notificationChannelNotificationRepository) GetPendingByNotificationID(ctx context.Context, notificationID uuid.UUID) ([]*models.NotificationChannelNotification, error) {
	query := `
		SELECT
			ncn.id, ncn.notification_id, ncn.channel_id, ncn.recipients, ncn.status,
			ncn.sent_at, ncn.failed_at, ncn.error_message, ncn.retry_count,
			ncn.created_at, ncn.updated_at,
			nc.id, nc.name, nc.type, nc.provider, nc.config, nc.is_active,
			nc.is_default, nc.priority, nc.rate_limit_per_min, nc.rate_limit_per_sec,
			nc.max_retries, nc.retry_delay_ms, nc.created_at, nc.updated_at
		FROM notification_channels_notifications ncn
		JOIN notification_channels nc ON ncn.channel_id = nc.id
		WHERE ncn.notification_id = $1 AND ncn.status = $2
		ORDER BY nc.priority ASC, ncn.created_at ASC
	`

	rows, err := r.db.Query(ctx, query, notificationID, models.ChannelStatusPending)
	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to get pending notification channels", err)
	}
	defer rows.Close()

	var results []*models.NotificationChannelNotification
	for rows.Next() {
		var ncn models.NotificationChannelNotification
		var nc models.NotificationChannel

		err := rows.Scan(
			&ncn.ID,
			&ncn.NotificationID,
			&ncn.ChannelID,
			&ncn.Recipients,
			&ncn.Status,
			&ncn.SentAt,
			&ncn.FailedAt,
			&ncn.ErrorMessage,
			&ncn.RetryCount,
			&ncn.CreatedAt,
			&ncn.UpdatedAt,
			&nc.ID,
			&nc.Name,
			&nc.Type,
			&nc.Provider,
			&nc.Config,
			&nc.IsActive,
			&nc.IsDefault,
			&nc.Priority,
			&nc.RateLimitPerMin,
			&nc.RateLimitPerSec,
			&nc.MaxRetries,
			&nc.RetryDelayMs,
			&nc.CreatedAt,
			&nc.UpdatedAt,
		)

		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan pending notification channel", err)
		}

		ncn.Channel = &nc
		results = append(results, &ncn)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating pending notification channels", err)
	}

	return results, nil
}

// UpdateStatus updates the status of a channel-specific notification
func (r *notificationChannelNotificationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, input models.UpdateChannelStatusInput) error {
	var query string
	var args []interface{}

	switch input.Status {
	case models.ChannelStatusSent:
		query = `
			UPDATE notification_channels_notifications
			SET status = $1, sent_at = NOW(), updated_at = NOW()
			WHERE id = $2
		`
		args = []interface{}{input.Status, id}

	case models.ChannelStatusFailed:
		query = `
			UPDATE notification_channels_notifications
			SET status = $1, failed_at = NOW(), error_message = $2, updated_at = NOW()
			WHERE id = $3
		`
		args = []interface{}{input.Status, input.ErrorMessage, id}

	default:
		query = `
			UPDATE notification_channels_notifications
			SET status = $1, updated_at = NOW()
			WHERE id = $2
		`
		args = []interface{}{input.Status, id}
	}

	cmdTag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return customerrors.NewDatabaseError("failed to update notification channel status", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return customerrors.NewNotFoundError(fmt.Sprintf("notification channel with id %s not found", id), nil)
	}

	return nil
}

// IncrementRetryCount increments the retry count for a channel-specific notification
func (r *notificationChannelNotificationRepository) IncrementRetryCount(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE notification_channels_notifications
		SET retry_count = retry_count + 1, updated_at = NOW()
		WHERE id = $1
	`

	cmdTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return customerrors.NewDatabaseError("failed to increment retry count", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return customerrors.NewNotFoundError(fmt.Sprintf("notification channel with id %s not found", id), nil)
	}

	return nil
}
