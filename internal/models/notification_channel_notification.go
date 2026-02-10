package models

import (
	"time"

	"github.com/google/uuid"
)

// ChannelStatus represents the status of a notification for a specific channel
type ChannelStatus string

const (
	ChannelStatusPending  ChannelStatus = "pending"
	ChannelStatusSending  ChannelStatus = "sending"
	ChannelStatusSent     ChannelStatus = "sent"
	ChannelStatusFailed   ChannelStatus = "failed"
	ChannelStatusRetrying ChannelStatus = "retrying"
)

// Valid checks if the channel status is valid
func (cs ChannelStatus) Valid() bool {
	switch cs {
	case ChannelStatusPending, ChannelStatusSending, ChannelStatusSent,
		ChannelStatusFailed, ChannelStatusRetrying:
		return true
	}
	return false
}

// NotificationChannelNotification represents the junction table between notifications and channels
type NotificationChannelNotification struct {
	ID             uuid.UUID     `json:"id"`
	NotificationID uuid.UUID     `json:"notification_id"`
	ChannelID      uuid.UUID     `json:"channel_id"`
	Recipients     JSONB         `json:"recipients"`
	Status         ChannelStatus `json:"status"`
	SentAt         *time.Time    `json:"sent_at,omitempty"`
	FailedAt       *time.Time    `json:"failed_at,omitempty"`
	ErrorMessage   string        `json:"error_message,omitempty"`
	RetryCount     int           `json:"retry_count"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`

	// Loaded relationships
	Channel *NotificationChannel `json:"channel,omitempty"`
}

// CreateNotificationChannelNotificationInput represents the input for creating a junction record
type CreateNotificationChannelNotificationInput struct {
	NotificationID uuid.UUID `json:"notification_id" validate:"required"`
	ChannelID      uuid.UUID `json:"channel_id" validate:"required"`
	Recipients     JSONB     `json:"recipients" validate:"required"`
}

// UpdateChannelStatusInput represents the input for updating channel-specific status
type UpdateChannelStatusInput struct {
	Status       ChannelStatus `json:"status" validate:"required"`
	ErrorMessage string        `json:"error_message,omitempty"`
}
