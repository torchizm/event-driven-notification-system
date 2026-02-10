package services

import (
	"context"
	"fmt"
	"log"

	"torchizm/event-driven-notification-system/internal/models"
)

// EmailSender handles sending email notifications
type EmailSender struct {
	config models.JSONB
}

// NewEmailSender creates a new email sender with SMTP configuration
func NewEmailSender(config models.JSONB) *EmailSender {
	return &EmailSender{
		config: config,
	}
}

// Send sends an email notification to the specified email addresses
func (e *EmailSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
	// Validate recipients format
	if err := e.ValidateRecipients(recipients); err != nil {
		return fmt.Errorf("invalid recipients: %w", err)
	}

	emails, ok := recipients["emails"].([]interface{})
	if !ok {
		return fmt.Errorf("emails must be an array")
	}

	// TODO: Replace with actual SMTP library implementation
	// For now, log the email send operation
	log.Printf("[Email Sender] Sending email notification %s to %d recipients", notification.ID, len(emails))
	log.Printf("[Email Sender] Subject: %s", notification.Subject)
	log.Printf("[Email Sender] Body: %s", notification.Body)

	for _, email := range emails {
		emailStr, ok := email.(string)
		if !ok {
			return fmt.Errorf("invalid email format: %v", email)
		}
		log.Printf("[Email Sender] → Sending to: %s", emailStr)
		// TODO: Actual SMTP implementation here
		// smtpHost := e.config["smtp_host"].(string)
		// smtpPort := e.config["smtp_port"].(int)
		// auth := smtp.PlainAuth("", username, password, smtpHost)
		// err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{emailStr}, []byte(msg))
	}

	log.Printf("[Email Sender] ✓ Successfully sent email notification %s", notification.ID)
	return nil
}

// GetChannelType returns the notification type this sender handles
func (e *EmailSender) GetChannelType() models.NotificationType {
	return models.NotificationTypeEmail
}

// ValidateRecipients validates the recipients format for email
func (e *EmailSender) ValidateRecipients(recipients models.JSONB) error {
	if recipients == nil {
		return fmt.Errorf("recipients cannot be nil")
	}

	emails, ok := recipients["emails"]
	if !ok {
		return fmt.Errorf("recipients must contain 'emails' field")
	}

	emailArray, ok := emails.([]interface{})
	if !ok {
		return fmt.Errorf("'emails' must be an array")
	}

	if len(emailArray) == 0 {
		return fmt.Errorf("'emails' array cannot be empty")
	}

	// Validate each email is a string
	for i, email := range emailArray {
		if _, ok := email.(string); !ok {
			return fmt.Errorf("email at index %d must be a string", i)
		}
	}

	return nil
}
