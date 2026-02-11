package services

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"torchizm/event-driven-notification-system/internal/models"
)

// Validation limits
const (
	// Notification limits
	MaxSubjectLength     = 500
	MaxBodyLength        = 5000
	MaxChannelsPerNotif  = 10
	MaxRecipientsPerChan = 100

	// Batch limits
	MaxNotificationsPerBatch = 1000
	MinNotificationsPerBatch = 1

	// Recipient limits
	MaxEmailLength = 254 // RFC 5321
	MaxPhoneLength = 20
	MaxURLLength   = 2048
)

// Email regex (RFC 5322 simplified)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// E.164 phone format regex (international format)
var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)

// NotificationValidator validates notification inputs
type NotificationValidator struct{}

// NewNotificationValidator creates a new validator
func NewNotificationValidator() *NotificationValidator {
	return &NotificationValidator{}
}

// ValidateCreateInput validates a single notification creation input
func (v *NotificationValidator) ValidateCreateInput(input *models.CreateNotificationInput) error {
	// Validate type
	if !input.Type.Valid() {
		return fmt.Errorf("invalid notification type: %s (must be email, sms, push, or webhook)", input.Type)
	}

	// Validate subject
	if strings.TrimSpace(input.Subject) == "" {
		return fmt.Errorf("subject is required and cannot be empty")
	}
	if len(input.Subject) > MaxSubjectLength {
		return fmt.Errorf("subject exceeds maximum length of %d characters (got %d)", MaxSubjectLength, len(input.Subject))
	}

	// Validate body
	if strings.TrimSpace(input.Body) == "" {
		return fmt.Errorf("body is required and cannot be empty")
	}
	if len(input.Body) > MaxBodyLength {
		return fmt.Errorf("body exceeds maximum length of %d characters (got %d)", MaxBodyLength, len(input.Body))
	}

	// Validate channels
	if len(input.Channels) == 0 {
		return fmt.Errorf("at least one channel is required")
	}
	if len(input.Channels) > MaxChannelsPerNotif {
		return fmt.Errorf("too many channels (max %d, got %d)", MaxChannelsPerNotif, len(input.Channels))
	}

	// Validate each channel's recipients
	for i, channel := range input.Channels {
		if err := v.ValidateChannelRecipients(input.Type, channel.Recipients); err != nil {
			return fmt.Errorf("channel %d: %w", i+1, err)
		}
	}

	// Validate priority (if provided)
	if input.Priority != "" {
		validPriorities := []models.NotificationPriority{
			models.NotificationPriorityLow,
			models.NotificationPriorityNormal,
			models.NotificationPriorityHigh,
			models.NotificationPriorityCritical,
		}
		valid := false
		for _, p := range validPriorities {
			if input.Priority == p {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid priority: %s (must be low, normal, high, or critical)", input.Priority)
		}
	}

	return nil
}

// ValidateChannelRecipients validates recipients based on notification type
func (v *NotificationValidator) ValidateChannelRecipients(notifType models.NotificationType, recipients models.JSONB) error {
	if recipients == nil {
		return fmt.Errorf("recipients cannot be null")
	}

	switch notifType {
	case models.NotificationTypeEmail:
		return v.validateEmailRecipients(recipients)
	case models.NotificationTypeSMS:
		return v.validateSMSRecipients(recipients)
	case models.NotificationTypeWebhook:
		return v.validateWebhookRecipients(recipients)
	case models.NotificationTypePush:
		return v.validatePushRecipients(recipients)
	default:
		return fmt.Errorf("unknown notification type: %s", notifType)
	}
}

// validateEmailRecipients validates email recipients
func (v *NotificationValidator) validateEmailRecipients(recipients models.JSONB) error {
	emails, ok := recipients["emails"].([]interface{})
	if !ok {
		return fmt.Errorf("emails field must be an array")
	}

	if len(emails) == 0 {
		return fmt.Errorf("at least one email address is required")
	}

	if len(emails) > MaxRecipientsPerChan {
		return fmt.Errorf("too many recipients (max %d, got %d)", MaxRecipientsPerChan, len(emails))
	}

	for i, email := range emails {
		emailStr, ok := email.(string)
		if !ok {
			return fmt.Errorf("email %d must be a string", i+1)
		}

		emailStr = strings.TrimSpace(emailStr)
		if emailStr == "" {
			return fmt.Errorf("email %d cannot be empty", i+1)
		}

		if len(emailStr) > MaxEmailLength {
			return fmt.Errorf("email %d exceeds maximum length of %d characters", i+1, MaxEmailLength)
		}

		if !emailRegex.MatchString(emailStr) {
			return fmt.Errorf("email %d has invalid format: %s", i+1, emailStr)
		}
	}

	return nil
}

// validateSMSRecipients validates SMS phone numbers
func (v *NotificationValidator) validateSMSRecipients(recipients models.JSONB) error {
	phones, ok := recipients["phones"].([]interface{})
	if !ok {
		return fmt.Errorf("phones field must be an array")
	}

	if len(phones) == 0 {
		return fmt.Errorf("at least one phone number is required")
	}

	if len(phones) > MaxRecipientsPerChan {
		return fmt.Errorf("too many recipients (max %d, got %d)", MaxRecipientsPerChan, len(phones))
	}

	for i, phone := range phones {
		phoneStr, ok := phone.(string)
		if !ok {
			return fmt.Errorf("phone %d must be a string", i+1)
		}

		phoneStr = strings.TrimSpace(phoneStr)
		if phoneStr == "" {
			return fmt.Errorf("phone %d cannot be empty", i+1)
		}

		if len(phoneStr) > MaxPhoneLength {
			return fmt.Errorf("phone %d exceeds maximum length of %d characters", i+1, MaxPhoneLength)
		}

		if !phoneRegex.MatchString(phoneStr) {
			return fmt.Errorf("phone %d has invalid format (must be E.164 format, e.g., +1234567890): %s", i+1, phoneStr)
		}
	}

	return nil
}

// validateWebhookRecipients validates webhook URL
func (v *NotificationValidator) validateWebhookRecipients(recipients models.JSONB) error {
	urlStr, ok := recipients["url"].(string)
	if !ok {
		return fmt.Errorf("url field must be a string")
	}

	urlStr = strings.TrimSpace(urlStr)
	if urlStr == "" {
		return fmt.Errorf("url cannot be empty")
	}

	if len(urlStr) > MaxURLLength {
		return fmt.Errorf("url exceeds maximum length of %d characters", MaxURLLength)
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid url format: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("url must use http or https scheme")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("url must have a valid host")
	}

	return nil
}

// validatePushRecipients validates push notification recipients
func (v *NotificationValidator) validatePushRecipients(recipients models.JSONB) error {
	tokens, ok := recipients["tokens"].([]interface{})
	if !ok {
		return fmt.Errorf("tokens field must be an array")
	}

	if len(tokens) == 0 {
		return fmt.Errorf("at least one push token is required")
	}

	if len(tokens) > MaxRecipientsPerChan {
		return fmt.Errorf("too many recipients (max %d, got %d)", MaxRecipientsPerChan, len(tokens))
	}

	for i, token := range tokens {
		tokenStr, ok := token.(string)
		if !ok {
			return fmt.Errorf("token %d must be a string", i+1)
		}

		tokenStr = strings.TrimSpace(tokenStr)
		if tokenStr == "" {
			return fmt.Errorf("token %d cannot be empty", i+1)
		}

		// Push tokens can be quite long (Firebase tokens are ~150+ chars)
		if len(tokenStr) > 500 {
			return fmt.Errorf("token %d exceeds maximum length of 500 characters", i+1)
		}
	}

	return nil
}
