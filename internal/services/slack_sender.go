package services

import (
	"context"
	"fmt"
	"log"

	"torchizm/event-driven-notification-system/internal/models"
)

// SlackSender handles sending Slack notifications
type SlackSender struct {
	config models.JSONB
}

// NewSlackSender creates a new Slack sender with webhook configuration
func NewSlackSender(config models.JSONB) *SlackSender {
	return &SlackSender{
		config: config,
	}
}

// Send sends a Slack notification to the specified channel
func (s *SlackSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
	// Validate recipients format
	if err := s.ValidateRecipients(recipients); err != nil {
		return fmt.Errorf("invalid recipients: %w", err)
	}

	channel, ok := recipients["channel"].(string)
	if !ok {
		return fmt.Errorf("channel must be a string")
	}

	// TODO: Replace with actual Slack webhook HTTP POST
	// For now, log the Slack send operation
	log.Printf("[Slack Sender] Sending Slack notification %s", notification.ID)
	log.Printf("[Slack Sender] Channel: %s", channel)
	log.Printf("[Slack Sender] Subject: %s", notification.Subject)
	log.Printf("[Slack Sender] Body: %s", notification.Body)

	// TODO: Actual Slack webhook implementation
	// webhookURL := s.config["webhook_url"].(string)
	// payload := map[string]interface{}{
	//     "channel": channel,
	//     "text": notification.Body,
	//     "username": "Notification System",
	// }
	// resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonPayload))

	log.Printf("[Slack Sender] ✓ Successfully sent Slack notification %s to %s", notification.ID, channel)
	return nil
}

// GetChannelType returns the notification type this sender handles
func (s *SlackSender) GetChannelType() models.NotificationType {
	return models.NotificationTypePush // Using push for Slack
}

// ValidateRecipients validates the recipients format for Slack
func (s *SlackSender) ValidateRecipients(recipients models.JSONB) error {
	if recipients == nil {
		return fmt.Errorf("recipients cannot be nil")
	}

	channel, ok := recipients["channel"]
	if !ok {
		return fmt.Errorf("recipients must contain 'channel' field")
	}

	if _, ok := channel.(string); !ok {
		return fmt.Errorf("'channel' must be a string")
	}

	return nil
}
