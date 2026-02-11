package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"torchizm/event-driven-notification-system/internal/models"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
)

// NotificationChannelRepository defines the interface for notification channel data access
type NotificationChannelRepository interface {
	Create(ctx context.Context, input models.CreateNotificationChannelInput) (*models.NotificationChannel, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.NotificationChannel, error)
	GetByType(ctx context.Context, notificationType models.NotificationType) ([]*models.NotificationChannel, error)
	GetDefault(ctx context.Context, notificationType models.NotificationType) (*models.NotificationChannel, error)
	GetActive(ctx context.Context) ([]*models.NotificationChannel, error)
	Update(ctx context.Context, id uuid.UUID, input models.UpdateNotificationChannelInput) (*models.NotificationChannel, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type notificationChannelRepository struct {
	db *pgxpool.Pool
}

// NewNotificationChannelRepository creates a new notification channel repository
func NewNotificationChannelRepository(db *pgxpool.Pool) NotificationChannelRepository {
	return &notificationChannelRepository{db: db}
}

// Create creates a new notification channel
func (r *notificationChannelRepository) Create(ctx context.Context, input models.CreateNotificationChannelInput) (*models.NotificationChannel, error) {
	// Set defaults
	if input.Priority == 0 {
		input.Priority = 100
	}
	if input.RateLimitPerMin == 0 {
		input.RateLimitPerMin = 60
	}
	if input.MaxRetries == 0 {
		input.MaxRetries = 3
	}
	if input.RetryDelayMs == 0 {
		input.RetryDelayMs = 1000
	}

	query := `
		INSERT INTO notification_channels (
			name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms,
			created_at, updated_at
	`

	var channel models.NotificationChannel
	err := r.db.QueryRow(
		ctx,
		query,
		input.Name,
		input.Type,
		input.Provider,
		input.Config,
		input.IsActive,
		input.IsDefault,
		input.Priority,
		input.RateLimitPerMin,
		input.RateLimitPerSec,
		input.MaxRetries,
		input.RetryDelayMs,
	).Scan(
		&channel.ID,
		&channel.Name,
		&channel.Type,
		&channel.Provider,
		&channel.Config,
		&channel.IsActive,
		&channel.IsDefault,
		&channel.Priority,
		&channel.RateLimitPerMin,
		&channel.RateLimitPerSec,
		&channel.MaxRetries,
		&channel.RetryDelayMs,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)

	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to create notification channel", err)
	}

	return &channel, nil
}

// GetByID retrieves a notification channel by its ID
func (r *notificationChannelRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.NotificationChannel, error) {
	query := `
		SELECT id, name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms,
			created_at, updated_at
		FROM notification_channels
		WHERE id = $1
	`

	var channel models.NotificationChannel
	err := r.db.QueryRow(ctx, query, id).Scan(
		&channel.ID,
		&channel.Name,
		&channel.Type,
		&channel.Provider,
		&channel.Config,
		&channel.IsActive,
		&channel.IsDefault,
		&channel.Priority,
		&channel.RateLimitPerMin,
		&channel.RateLimitPerSec,
		&channel.MaxRetries,
		&channel.RetryDelayMs,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, customerrors.NewNotFoundError("notification channel not found", err)
		}
		return nil, customerrors.NewDatabaseError("failed to get notification channel", err)
	}

	return &channel, nil
}

// GetByType retrieves all active channels of a specific type
func (r *notificationChannelRepository) GetByType(ctx context.Context, notificationType models.NotificationType) ([]*models.NotificationChannel, error) {
	query := `
		SELECT id, name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms,
			created_at, updated_at
		FROM notification_channels
		WHERE type = $1 AND is_active = true
		ORDER BY priority ASC, created_at ASC
	`

	rows, err := r.db.Query(ctx, query, notificationType)
	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to get notification channels by type", err)
	}
	defer rows.Close()

	var channels []*models.NotificationChannel
	for rows.Next() {
		var channel models.NotificationChannel
		err := rows.Scan(
			&channel.ID,
			&channel.Name,
			&channel.Type,
			&channel.Provider,
			&channel.Config,
			&channel.IsActive,
			&channel.IsDefault,
			&channel.Priority,
			&channel.RateLimitPerMin,
			&channel.RateLimitPerSec,
			&channel.MaxRetries,
			&channel.RetryDelayMs,
			&channel.CreatedAt,
			&channel.UpdatedAt,
		)
		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan notification channel", err)
		}
		channels = append(channels, &channel)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating notification channels", err)
	}

	return channels, nil
}

// GetDefault retrieves the default channel for a specific notification type
func (r *notificationChannelRepository) GetDefault(ctx context.Context, notificationType models.NotificationType) (*models.NotificationChannel, error) {
	query := `
		SELECT id, name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms,
			created_at, updated_at
		FROM notification_channels
		WHERE type = $1 AND is_default = true AND is_active = true
		LIMIT 1
	`

	var channel models.NotificationChannel
	err := r.db.QueryRow(ctx, query, notificationType).Scan(
		&channel.ID,
		&channel.Name,
		&channel.Type,
		&channel.Provider,
		&channel.Config,
		&channel.IsActive,
		&channel.IsDefault,
		&channel.Priority,
		&channel.RateLimitPerMin,
		&channel.RateLimitPerSec,
		&channel.MaxRetries,
		&channel.RetryDelayMs,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, customerrors.NewNotFoundError("default notification channel not found", err)
		}
		return nil, customerrors.NewDatabaseError("failed to get default notification channel", err)
	}

	return &channel, nil
}

// GetActive retrieves all active notification channels
func (r *notificationChannelRepository) GetActive(ctx context.Context) ([]*models.NotificationChannel, error) {
	query := `
		SELECT id, name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms,
			created_at, updated_at
		FROM notification_channels
		WHERE is_active = true
		ORDER BY type ASC, priority ASC, created_at ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, customerrors.NewDatabaseError("failed to get active notification channels", err)
	}
	defer rows.Close()

	var channels []*models.NotificationChannel
	for rows.Next() {
		var channel models.NotificationChannel
		err := rows.Scan(
			&channel.ID,
			&channel.Name,
			&channel.Type,
			&channel.Provider,
			&channel.Config,
			&channel.IsActive,
			&channel.IsDefault,
			&channel.Priority,
			&channel.RateLimitPerMin,
			&channel.RateLimitPerSec,
			&channel.MaxRetries,
			&channel.RetryDelayMs,
			&channel.CreatedAt,
			&channel.UpdatedAt,
		)
		if err != nil {
			return nil, customerrors.NewDatabaseError("failed to scan notification channel", err)
		}
		channels = append(channels, &channel)
	}

	if err := rows.Err(); err != nil {
		return nil, customerrors.NewDatabaseError("error iterating notification channels", err)
	}

	return channels, nil
}

// Update updates a notification channel
func (r *notificationChannelRepository) Update(ctx context.Context, id uuid.UUID, input models.UpdateNotificationChannelInput) (*models.NotificationChannel, error) {
	// Build dynamic update query based on provided fields
	query := `
		UPDATE notification_channels
		SET name = COALESCE($1, name),
			type = COALESCE($2, type),
			provider = COALESCE($3, provider),
			config = COALESCE($4, config),
			is_active = COALESCE($5, is_active),
			is_default = COALESCE($6, is_default),
			priority = COALESCE($7, priority),
			rate_limit_per_min = COALESCE($8, rate_limit_per_min),
			rate_limit_per_sec = COALESCE($9, rate_limit_per_sec),
			max_retries = COALESCE($10, max_retries),
			retry_delay_ms = COALESCE($11, retry_delay_ms)
		WHERE id = $12
		RETURNING id, name, type, provider, config, is_active, is_default,
			priority, rate_limit_per_min, rate_limit_per_sec, max_retries, retry_delay_ms,
			created_at, updated_at
	`

	var channel models.NotificationChannel
	err := r.db.QueryRow(
		ctx,
		query,
		input.Name,
		input.Type,
		input.Provider,
		input.Config,
		input.IsActive,
		input.IsDefault,
		input.Priority,
		input.RateLimitPerMin,
		input.RateLimitPerSec,
		input.MaxRetries,
		input.RetryDelayMs,
		id,
	).Scan(
		&channel.ID,
		&channel.Name,
		&channel.Type,
		&channel.Provider,
		&channel.Config,
		&channel.IsActive,
		&channel.IsDefault,
		&channel.Priority,
		&channel.RateLimitPerMin,
		&channel.RateLimitPerSec,
		&channel.MaxRetries,
		&channel.RetryDelayMs,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, customerrors.NewNotFoundError("notification channel not found", err)
		}
		return nil, customerrors.NewDatabaseError("failed to update notification channel", err)
	}

	return &channel, nil
}

// Delete deletes a notification channel
func (r *notificationChannelRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM notification_channels WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return customerrors.NewDatabaseError("failed to delete notification channel", err)
	}

	if result.RowsAffected() == 0 {
		return customerrors.NewNotFoundError("notification channel not found", nil)
	}

	return nil
}
