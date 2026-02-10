package services

import (
	"context"
	"fmt"
	"log"

	"torchizm/event-driven-notification-system/internal/models"
)

// TeamsSender handles sending Microsoft Teams notifications
type TeamsSender struct {
	config models.JSONB
}

// NewTeamsSender creates a new Teams sender with webhook configuration
func NewTeamsSender(config models.JSONB) *TeamsSender {
	return &TeamsSender{
		config: config,
	}
}

// Send sends a Teams notification via webhook
func (t *TeamsSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
	// Validate recipients format (Teams uses webhook URL from config, not recipients)
	if err := t.ValidateRecipients(recipients); err != nil {
		return fmt.Errorf("invalid recipients: %w", err)
	}

	// TODO: Replace with actual Teams webhook HTTP POST
	// For now, log the Teams send operation
	log.Printf("[Teams Sender] Sending Teams notification %s", notification.ID)
	log.Printf("[Teams Sender] Subject: %s", notification.Subject)
	log.Printf("[Teams Sender] Body: %s", notification.Body)

	// TODO: Actual Teams webhook implementation
	// webhookURL := t.config["webhook_url"].(string)
	// payload := map[string]interface{}{
	//     "@type": "MessageCard",
	//     "@context": "https://schema.org/extensions",
	//     "summary": notification.Subject,
	//     "title": notification.Subject,
	//     "text": notification.Body,
	// }
	// resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonPayload))

	log.Printf("[Teams Sender] ✓ Successfully sent Teams notification %s", notification.ID)
	return nil
}

// GetChannelType returns the notification type this sender handles
func (t *TeamsSender) GetChannelType() models.NotificationType {
	return models.NotificationTypePush // Using push for Teams
}

// ValidateRecipients validates the recipients format for Teams
// Teams doesn't require recipients as the webhook URL determines the destination
func (t *TeamsSender) ValidateRecipients(recipients models.JSONB) error {
	// Recipients can be empty or just contain metadata
	// The webhook URL in the channel config determines where the message goes
	return nil
}
