package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeEmail   NotificationType = "email"
	NotificationTypeSMS     NotificationType = "sms"
	NotificationTypePush    NotificationType = "push"
	NotificationTypeWebhook NotificationType = "webhook"
)

// Valid checks if the notification type is valid
func (nt NotificationType) Valid() bool {
	switch nt {
	case NotificationTypeEmail, NotificationTypeSMS, NotificationTypePush, NotificationTypeWebhook:
		return true
	}
	return false
}

// NotificationStatus represents the current status of a notification
type NotificationStatus string

const (
	NotificationStatusPending      NotificationStatus = "pending"
	NotificationStatusQueued       NotificationStatus = "queued"
	NotificationStatusProcessing   NotificationStatus = "processing"
	NotificationStatusSending      NotificationStatus = "sending"
	NotificationStatusSent         NotificationStatus = "sent"
	NotificationStatusPartiallySent NotificationStatus = "partially_sent"
	NotificationStatusFailed       NotificationStatus = "failed"
	NotificationStatusRetrying     NotificationStatus = "retrying"
	NotificationStatusCanceled     NotificationStatus = "canceled"
)

// Valid checks if the notification status is valid
func (ns NotificationStatus) Valid() bool {
	switch ns {
	case NotificationStatusPending, NotificationStatusQueued, NotificationStatusProcessing,
		NotificationStatusSending, NotificationStatusSent, NotificationStatusPartiallySent,
		NotificationStatusFailed, NotificationStatusRetrying, NotificationStatusCanceled:
		return true
	}
	return false
}

// NotificationPriority represents the priority level of a notification
type NotificationPriority string

const (
	NotificationPriorityLow      NotificationPriority = "low"
	NotificationPriorityNormal   NotificationPriority = "normal"
	NotificationPriorityHigh     NotificationPriority = "high"
	NotificationPriorityCritical NotificationPriority = "critical"
)

// JSONB is a custom type for PostgreSQL JSONB fields
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface for JSONB
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface for JSONB
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSONB value: %v", value)
	}

	result := make(JSONB)
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}

	*j = result
	return nil
}

// Notification represents a notification to be sent through channels
type Notification struct {
	ID           uuid.UUID            `json:"id"`
	BatchID      *uuid.UUID           `json:"batch_id,omitempty"`
	Type         NotificationType     `json:"type"`
	Subject      string               `json:"subject"`
	Body         string               `json:"body"`
	Metadata     JSONB                `json:"metadata,omitempty"`
	Status       NotificationStatus   `json:"status"`
	Priority     NotificationPriority `json:"priority"`
	ScheduledAt  *time.Time           `json:"scheduled_at,omitempty"`
	SentAt       *time.Time           `json:"sent_at,omitempty"`
	FailedAt     *time.Time           `json:"failed_at,omitempty"`
	RetryCount   int                  `json:"retry_count"`
	MaxRetries   int                  `json:"max_retries"`
	ErrorMessage *string              `json:"error_message,omitempty"`
	ExternalID   *string              `json:"external_id,omitempty"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	Channels     []NotificationChannel `json:"channels,omitempty"` // Loaded from junction table
}

// NotificationChannelInput represents the input for adding a channel to a notification
type NotificationChannelInput struct {
	ChannelID  uuid.UUID `json:"channel_id" validate:"required"`
	Recipients JSONB     `json:"recipients" validate:"required"`
}

// CreateNotificationInput represents the input for creating a new notification
type CreateNotificationInput struct {
	BatchID     *uuid.UUID                  `json:"batch_id,omitempty"`
	Type        NotificationType            `json:"type" validate:"required"`
	Subject     string                      `json:"subject" validate:"required"`
	Body        string                      `json:"body" validate:"required"`
	Metadata    JSONB                       `json:"metadata,omitempty"`
	Priority    NotificationPriority        `json:"priority"`
	ScheduledAt *time.Time                  `json:"scheduled_at,omitempty"`
	MaxRetries  int                         `json:"max_retries"`
	Channels    []NotificationChannelInput  `json:"channels" validate:"required,min=1"`
}

// CreateBatchNotificationInput represents the input for creating multiple notifications
type CreateBatchNotificationInput struct {
	Notifications []CreateNotificationInput `json:"notifications" validate:"required,min=1,max=1000"`
}

// BatchNotificationResponse represents the response for batch creation
type BatchNotificationResponse struct {
	TotalCreated int                `json:"total_created"`
	TotalQueued  int                `json:"total_queued"`
	IDs          []uuid.UUID        `json:"ids"`
	Errors       []BatchError       `json:"errors,omitempty"`
}

// BatchError represents an error for a specific notification in a batch
type BatchError struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

// ListNotificationsFilter represents filtering options for listing notifications
type ListNotificationsFilter struct {
	Status    *NotificationStatus `json:"status,omitempty"`
	Type      *NotificationType   `json:"type,omitempty"`
	ChannelID *uuid.UUID          `json:"channel_id,omitempty"`
	BatchID   *uuid.UUID          `json:"batch_id,omitempty"`
	StartDate *time.Time          `json:"start_date,omitempty"`
	EndDate   *time.Time          `json:"end_date,omitempty"`
	Limit     int                 `json:"limit"`
	Offset    int                 `json:"offset"`
}

// UpdateNotificationStatusInput represents the input for updating notification status
type UpdateNotificationStatusInput struct {
	Status       NotificationStatus `json:"status" validate:"required"`
	ErrorMessage *string            `json:"error_message,omitempty"`
	ExternalID   *string            `json:"external_id,omitempty"`
}
