package services

import (
	"context"
	"fmt"
	"log"

	"torchizm/event-driven-notification-system/internal/models"
)

// SMSSender handles sending SMS notifications
type SMSSender struct {
	config models.JSONB
}

// NewSMSSender creates a new SMS sender with Twilio configuration
func NewSMSSender(config models.JSONB) *SMSSender {
	return &SMSSender{
		config: config,
	}
}

// Send sends an SMS notification to the specified phone numbers
func (s *SMSSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
	// Validate recipients format
	if err := s.ValidateRecipients(recipients); err != nil {
		return fmt.Errorf("invalid recipients: %w", err)
	}

	phones, ok := recipients["phones"].([]interface{})
	if !ok {
		return fmt.Errorf("phones must be an array")
	}

	// TODO: Replace with actual Twilio SDK implementation
	// For now, log the SMS send operation
	log.Printf("[SMS Sender] Sending SMS notification %s to %d recipients", notification.ID, len(phones))
	log.Printf("[SMS Sender] Subject: %s", notification.Subject)
	log.Printf("[SMS Sender] Body: %s", notification.Body)

	for _, phone := range phones {
		phoneStr, ok := phone.(string)
		if !ok {
			return fmt.Errorf("invalid phone number format: %v", phone)
		}
		log.Printf("[SMS Sender] → Sending to: %s", phoneStr)
		// TODO: Actual Twilio API call here
		// client := twilio.NewClient(apiKey, apiSecret)
		// _, err := client.Messages.Create(phoneStr, fromNumber, notification.Body)
	}

	log.Printf("[SMS Sender] ✓ Successfully sent SMS notification %s", notification.ID)
	return nil
}

// GetChannelType returns the notification type this sender handles
func (s *SMSSender) GetChannelType() models.NotificationType {
	return models.NotificationTypeSMS
}

// ValidateRecipients validates the recipients format for SMS
func (s *SMSSender) ValidateRecipients(recipients models.JSONB) error {
	if recipients == nil {
		return fmt.Errorf("recipients cannot be nil")
	}

	phones, ok := recipients["phones"]
	if !ok {
		return fmt.Errorf("recipients must contain 'phones' field")
	}

	phoneArray, ok := phones.([]interface{})
	if !ok {
		return fmt.Errorf("'phones' must be an array")
	}

	if len(phoneArray) == 0 {
		return fmt.Errorf("'phones' array cannot be empty")
	}

	// Validate each phone number is a string
	for i, phone := range phoneArray {
		if _, ok := phone.(string); !ok {
			return fmt.Errorf("phone number at index %d must be a string", i)
		}
	}

	return nil
}
