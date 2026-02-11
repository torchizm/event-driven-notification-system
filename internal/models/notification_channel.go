package models

import (
	"time"

	"github.com/google/uuid"
)

// NotificationChannel represents a channel through which notifications can be sent
type NotificationChannel struct {
	ID              uuid.UUID        `json:"id"`
	Name            string           `json:"name"`
	Type            NotificationType `json:"type"`
	Provider        string           `json:"provider"`
	Config          JSONB            `json:"config"`
	IsActive        bool             `json:"is_active"`
	IsDefault       bool             `json:"is_default"`
	Priority        int              `json:"priority"`
	RateLimitPerMin int              `json:"rate_limit_per_min"`
	RateLimitPerSec int              `json:"rate_limit_per_sec"` // Max messages per second (token bucket)
	MaxRetries      int              `json:"max_retries"`
	RetryDelayMs    int              `json:"retry_delay_ms"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// CreateNotificationChannelInput represents the input for creating a new notification channel
type CreateNotificationChannelInput struct {
	Name            string           `json:"name" validate:"required"`
	Type            NotificationType `json:"type" validate:"required"`
	Provider        string           `json:"provider" validate:"required"`
	Config          JSONB            `json:"config" validate:"required"`
	IsActive        bool             `json:"is_active"`
	IsDefault       bool             `json:"is_default"`
	Priority        int              `json:"priority"`
	RateLimitPerMin int              `json:"rate_limit_per_min"`
	RateLimitPerSec int              `json:"rate_limit_per_sec"` // Max messages per second (0 = unlimited)
	MaxRetries      int              `json:"max_retries"`
	RetryDelayMs    int              `json:"retry_delay_ms"`
}

// UpdateNotificationChannelInput represents the input for updating a notification channel
type UpdateNotificationChannelInput struct {
	Name            *string           `json:"name,omitempty"`
	Type            *NotificationType `json:"type,omitempty"`
	Provider        *string           `json:"provider,omitempty"`
	Config          JSONB             `json:"config,omitempty"`
	IsActive        *bool             `json:"is_active,omitempty"`
	IsDefault       *bool             `json:"is_default,omitempty"`
	Priority        *int              `json:"priority,omitempty"`
	RateLimitPerMin *int              `json:"rate_limit_per_min,omitempty"`
	RateLimitPerSec *int              `json:"rate_limit_per_sec,omitempty"`
	MaxRetries      *int              `json:"max_retries,omitempty"`
	RetryDelayMs    *int              `json:"retry_delay_ms,omitempty"`
}
