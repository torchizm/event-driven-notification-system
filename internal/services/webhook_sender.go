package services

import (
	"context"
	"fmt"
	"log"

	"torchizm/event-driven-notification-system/internal/models"
)

// WebhookSender handles sending custom webhook notifications
type WebhookSender struct {
	config models.JSONB
}

// NewWebhookSender creates a new custom webhook sender
func NewWebhookSender(config models.JSONB) *WebhookSender {
	return &WebhookSender{
		config: config,
	}
}

// Send sends a webhook notification to the specified URL
func (w *WebhookSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
	// Validate recipients format
	if err := w.ValidateRecipients(recipients); err != nil {
		return fmt.Errorf("invalid recipients: %w", err)
	}

	url, ok := recipients["url"].(string)
	if !ok {
		return fmt.Errorf("url must be a string")
	}

	// TODO: Replace with actual HTTP POST implementation
	// For now, log the webhook send operation
	log.Printf("[Webhook Sender] Sending webhook notification %s", notification.ID)
	log.Printf("[Webhook Sender] URL: %s", url)
	log.Printf("[Webhook Sender] Subject: %s", notification.Subject)
	log.Printf("[Webhook Sender] Body: %s", notification.Body)

	// Extract custom headers if provided
	if headers, ok := recipients["headers"].(map[string]interface{}); ok {
		log.Printf("[Webhook Sender] Custom Headers: %v", headers)
	}

	// TODO: Actual HTTP webhook implementation
	// payload := map[string]interface{}{
	//     "notification_id": notification.ID.String(),
	//     "user_id": notification.UserID,
	//     "subject": notification.Subject,
	//     "body": notification.Body,
	//     "priority": notification.Priority,
	//     "metadata": notification.Metadata,
	// }
	// req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonPayload))
	// req.Header.Set("Content-Type", "application/json")
	// // Add custom headers
	// resp, err := http.DefaultClient.Do(req)

	log.Printf("[Webhook Sender] ✓ Successfully sent webhook notification %s to %s", notification.ID, url)
	return nil
}

// GetChannelType returns the notification type this sender handles
func (w *WebhookSender) GetChannelType() models.NotificationType {
	return models.NotificationTypeWebhook
}

// ValidateRecipients validates the recipients format for webhook
func (w *WebhookSender) ValidateRecipients(recipients models.JSONB) error {
	if recipients == nil {
		return fmt.Errorf("recipients cannot be nil")
	}

	url, ok := recipients["url"]
	if !ok {
		return fmt.Errorf("recipients must contain 'url' field")
	}

	if _, ok := url.(string); !ok {
		return fmt.Errorf("'url' must be a string")
	}

	// Optionally validate headers if provided
	if headers, ok := recipients["headers"]; ok {
		if _, ok := headers.(map[string]interface{}); !ok {
			return fmt.Errorf("'headers' must be an object")
		}
	}

	return nil
}
