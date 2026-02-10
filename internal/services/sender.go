package services

import (
	"context"
	"fmt"

	"torchizm/event-driven-notification-system/internal/models"
)

// NotificationSender defines the interface for sending notifications through different channels
type NotificationSender interface {
	// Send sends a notification to the specified recipients
	Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error

	// GetChannelType returns the notification type this sender handles
	GetChannelType() models.NotificationType

	// ValidateRecipients validates the recipients format for this sender
	ValidateRecipients(recipients models.JSONB) error
}

// SenderFactory manages the registration and retrieval of notification senders
type SenderFactory struct {
	senders map[models.NotificationType]NotificationSender
}

// NewSenderFactory creates a new sender factory
func NewSenderFactory() *SenderFactory {
	return &SenderFactory{
		senders: make(map[models.NotificationType]NotificationSender),
	}
}

// Register registers a sender for a specific notification type
func (sf *SenderFactory) Register(sender NotificationSender) {
	sf.senders[sender.GetChannelType()] = sender
}

// GetSender retrieves a sender for a specific notification type
func (sf *SenderFactory) GetSender(channelType models.NotificationType) (NotificationSender, error) {
	sender, exists := sf.senders[channelType]
	if !exists {
		return nil, fmt.Errorf("no sender registered for channel type: %s", channelType)
	}
	return sender, nil
}

// HasSender checks if a sender is registered for a notification type
func (sf *SenderFactory) HasSender(channelType models.NotificationType) bool {
	_, exists := sf.senders[channelType]
	return exists
}
