package repositories

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"torchizm/event-driven-notification-system/internal/models"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
)

// NotificationRepository defines the interface for notification data access
type NotificationRepository interface {
	Create(ctx context.Context, input models.CreateNotificationInput) (*models.Notification, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Notification, error)
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*models.Notification, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, input models.UpdateNotificationStatusInput) error
	IncrementRetryCount(ctx context.Context, id uuid.UUID) error
	GetPendingNotifications(ctx context.Context, limit int) ([]*models.Notification, error)
	GetScheduledNotifications(ctx context.Context, limit int) ([]*models.Notification, error)
}

type notificationRepository struct {
	db *pgxpool.Pool
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *pgxpool.Pool) NotificationRepository {
	return &notificationRepository{db: db}
}

// Create creates a new notification
func (r *notificationRepository) Create(ctx context.Context, input models.CreateNotificationInput) (*models.Notification, error) {
	// Set defaults
	if input.Priority == "" {
		input.Priority = models.NotificationPriorityNormal
	}
	if input.MaxRetries == 0 {
		input.MaxRetries = 3
	}

	log.Printf("[Repository] Creating notification: user_id=%s, type=%s, priority=%s",
		input.UserID, input.Type, input.Priority)

	query := `
		INSERT INTO notifications (
			user_id, type, subject, body, metadata,
			status, priority, scheduled_at, max_retries
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, user_id, type, subject, body, metadata,
			status, priority, scheduled_at, sent_at, failed_at,
			retry_count, max_retries, error_message, external_id,
			created_at, updated_at
	`

	var notification models.Notification
	err := r.db.QueryRow(
		ctx,
		query,
		input.UserID,
		input.Type,
		input.Subject,
		input.Body,
		input.Metadata,
		models.NotificationStatusPending,
		input.Priority,
		input.ScheduledAt,
		input.MaxRetries,
	).Scan(
		&notification.ID,
		&notification.UserID,
		&notification.Type,
		&notification.Subject,
		&notification.Body,
		&notification.Metadata,
		&notification.Status,
		&notification.Priority,
		&notification.ScheduledAt,
		&notification.SentAt,
		&notification.FailedAt,
		&notification.RetryCount,
		&notification.MaxRetries,
		&notification.ErrorMessage,
		&notification.ExternalID,
		&notification.CreatedAt,
		&notification.UpdatedAt,
	)

	if err != nil {
		log.Printf("[Repository] ERROR creating notification: %v", err)
		return nil, customerrors.NewDatabaseError("failed to create notification", err)
	}

	log.Printf("[Repository] Successfully created notification: id=%s", notification.ID)
	return &notification, nil
}

// GetByID retrieves a notification by its ID
func (r *notificationRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Notification, error) {
	query := `
		SELECT id, user_id, type, subject, body, metadata,
			status, priority, scheduled_at, sent_at, failed_at,
			retry_count, max_retries, error_message, external_id,
			created_at, updated_at
		FROM notifications
		WHERE id = $1
	`

	var notification models.Notification
	err := r.db.QueryRow(ctx, query, id).Scan(
		&notification.ID,
		&notification.UserID,
		&notification.Type,
		&notification.Subject,
		&notification.Body,
		&notification.Metadata,
		&notification.Status,
		&notification.Priority,
		&notification.ScheduledAt,
		&notification.SentAt,
		&notification.FailedAt,
		&notification.RetryCount,
		&notification.MaxRetries,
		&notification.ErrorMessage,
		&notification.ExternalID,
		&notification.CreatedAt,
		&notification.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, customerrors.NewNotFoundError("notification not found", err)
		}
		return nil, customerrors.NewDatabaseError("failed to get notification", err)
	}

	return &notification, nil
}

// GetByUserID retrieves notifications for a specific user with pagination
func (r *notificationRepository) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*models.Notification, error) {
	query := `
		SELECT id, user_id, type, subject, body, metadata,
			status, priority, scheduled_at, sent_at, failed_at,
			retry_count, max_retries, error_message, external_id,
			created_at, updated_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to get user notifications", err)
	}
	defer rows.Close()

	var notifications []*models.Notification
	for rows.Next() {
		var notification models.Notification
		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.Type,
			&notification.Subject,
			&notification.Body,
			&notification.Metadata,
			&notification.Status,
			&notification.Priority,
			&notification.ScheduledAt,
			&notification.SentAt,
			&notification.FailedAt,
			&notification.RetryCount,
			&notification.MaxRetries,
			&notification.ErrorMessage,
			&notification.ExternalID,
			&notification.CreatedAt,
			&notification.UpdatedAt,
		)
		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan notification", err)
		}
		notifications = append(notifications, &notification)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating notifications", err)
	}

	return notifications, nil
}

// UpdateStatus updates the status of a notification
func (r *notificationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, input models.UpdateNotificationStatusInput) error {
	// Update status, error_message, and external_id
	query := `
		UPDATE notifications
		SET status = $1,
			error_message = $2,
			external_id = $3,
			updated_at = NOW()
		WHERE id = $4
	`

	result, err := r.db.Exec(ctx, query, string(input.Status), input.ErrorMessage, input.ExternalID, id)
	if err != nil {
		return customerrors.NewDatabaseError("failed to update notification status", err)
	}

	if result.RowsAffected() == 0 {
		return customerrors.NewNotFoundError("notification not found", nil)
	}

	// Update sent_at if status is 'sent'
	if input.Status == models.NotificationStatusSent {
		_, _ = r.db.Exec(ctx, "UPDATE notifications SET sent_at = NOW() WHERE id = $1 AND sent_at IS NULL", id)
	}

	// Update failed_at if status is 'failed'
	if input.Status == models.NotificationStatusFailed {
		_, _ = r.db.Exec(ctx, "UPDATE notifications SET failed_at = NOW() WHERE id = $1 AND failed_at IS NULL", id)
	}

	return nil
}

// IncrementRetryCount increments the retry count for a notification
func (r *notificationRepository) IncrementRetryCount(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE notifications
		SET retry_count = retry_count + 1,
			status = 'retrying'
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return customerrors.NewDatabaseError("failed to increment retry count", err)
	}

	if result.RowsAffected() == 0 {
		return customerrors.NewNotFoundError("notification not found", nil)
	}

	return nil
}

// GetPendingNotifications retrieves pending notifications ordered by priority and creation time
func (r *notificationRepository) GetPendingNotifications(ctx context.Context, limit int) ([]*models.Notification, error) {
	query := `
		SELECT id, user_id, type, subject, body, metadata,
			status, priority, scheduled_at, sent_at, failed_at,
			retry_count, max_retries, error_message, external_id,
			created_at, updated_at
		FROM notifications
		WHERE status IN ('pending', 'retrying')
			AND (scheduled_at IS NULL OR scheduled_at <= NOW())
		ORDER BY
			CASE priority
				WHEN 'critical' THEN 1
				WHEN 'high' THEN 2
				WHEN 'normal' THEN 3
				WHEN 'low' THEN 4
			END,
			created_at ASC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to get pending notifications", err)
	}
	defer rows.Close()

	var notifications []*models.Notification
	for rows.Next() {
		var notification models.Notification
		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.Type,
			&notification.Subject,
			&notification.Body,
			&notification.Metadata,
			&notification.Status,
			&notification.Priority,
			&notification.ScheduledAt,
			&notification.SentAt,
			&notification.FailedAt,
			&notification.RetryCount,
			&notification.MaxRetries,
			&notification.ErrorMessage,
			&notification.ExternalID,
			&notification.CreatedAt,
			&notification.UpdatedAt,
		)
		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan notification", err)
		}
		notifications = append(notifications, &notification)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating notifications", err)
	}

	return notifications, nil
}

// GetScheduledNotifications retrieves scheduled notifications that are ready to be sent
func (r *notificationRepository) GetScheduledNotifications(ctx context.Context, limit int) ([]*models.Notification, error) {
	query := `
		SELECT id, user_id, type, subject, body, metadata,
			status, priority, scheduled_at, sent_at, failed_at,
			retry_count, max_retries, error_message, external_id,
			created_at, updated_at
		FROM notifications
		WHERE status = 'pending'
			AND scheduled_at IS NOT NULL
			AND scheduled_at <= NOW()
		ORDER BY scheduled_at ASC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, customerrors.NewDatabaseError(fmt.Sprintf("failed to get scheduled notifications: %v", err), err)
	}
	defer rows.Close()

	var notifications []*models.Notification
	for rows.Next() {
		var notification models.Notification
		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.Type,
			&notification.Subject,
			&notification.Body,
			&notification.Metadata,
			&notification.Status,
			&notification.Priority,
			&notification.ScheduledAt,
			&notification.SentAt,
			&notification.FailedAt,
			&notification.RetryCount,
			&notification.MaxRetries,
			&notification.ErrorMessage,
			&notification.ExternalID,
			&notification.CreatedAt,
			&notification.UpdatedAt,
		)
		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan notification", err)
		}
		notifications = append(notifications, &notification)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating notifications", err)
	}

	return notifications, nil
}
