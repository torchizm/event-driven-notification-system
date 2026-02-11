package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"torchizm/event-driven-notification-system/internal/models"
	"torchizm/event-driven-notification-system/internal/repositories"
	"torchizm/event-driven-notification-system/internal/services"
)

// Consumer handles consuming and processing notification messages from RabbitMQ
type Consumer struct {
	conn           *amqp.Connection
	channel        *amqp.Channel
	queueName      string
	notifRepo      repositories.NotificationRepository
	channelNcnRepo repositories.NotificationChannelNotificationRepository
	senderFactory  *services.SenderFactory
	rateLimiter    *services.RateLimiter
	metricsService *services.MetricsService
}

// ConsumerConfig holds the configuration for the consumer
type ConsumerConfig struct {
	Connection         *amqp.Connection
	QueueName          string
	Prefetch           int
	NotificationRepo   repositories.NotificationRepository
	ChannelNcnRepo     repositories.NotificationChannelNotificationRepository
	SenderFactory      *services.SenderFactory
	RateLimiter        *services.RateLimiter
	MetricsService     *services.MetricsService
}

// NewConsumer creates a new RabbitMQ consumer
func NewConsumer(config ConsumerConfig) (*Consumer, error) {
	// Create a channel
	channel, err := config.Connection.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Set QoS (prefetch count)
	err = channel.Qos(
		config.Prefetch, // prefetch count
		0,               // prefetch size
		false,           // global
	)
	if err != nil {
		channel.Close()
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	consumer := &Consumer{
		conn:           config.Connection,
		channel:        channel,
		queueName:      config.QueueName,
		notifRepo:      config.NotificationRepo,
		channelNcnRepo: config.ChannelNcnRepo,
		senderFactory:  config.SenderFactory,
		rateLimiter:    config.RateLimiter,
		metricsService: config.MetricsService,
	}

	log.Printf("[Consumer] Initialized: queue=%s, prefetch=%d", config.QueueName, config.Prefetch)

	return consumer, nil
}

// Start begins consuming messages from the queue
func (c *Consumer) Start(ctx context.Context) error {
	msgs, err := c.channel.Consume(
		c.queueName, // queue
		"",          // consumer tag
		false,       // auto-ack (manual acknowledgment)
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	log.Printf("[Consumer] Started consuming from queue: %s", c.queueName)

	// Process messages in a loop
	for {
		select {
		case <-ctx.Done():
			log.Printf("[Consumer] Context cancelled, stopping consumer")
			return ctx.Err()

		case msg, ok := <-msgs:
			if !ok {
				log.Printf("[Consumer] Channel closed, stopping consumer")
				return fmt.Errorf("consumer channel closed")
			}

			// Process the message
			if err := c.processMessage(ctx, msg); err != nil {
				log.Printf("[Consumer] ERROR processing message: %v", err)
				// NACK the message with requeue
				msg.Nack(false, true)
			} else {
				// ACK the message
				msg.Ack(false)
			}
		}
	}
}

// processMessage processes a single notification message
func (c *Consumer) processMessage(ctx context.Context, msg amqp.Delivery) error {
	var message NotificationMessage
	if err := json.Unmarshal(msg.Body, &message); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	log.Printf("[Consumer] Processing notification: %s (priority: %d)", message.NotificationID, message.Priority)

	// Fetch notification from database
	notification, err := c.notifRepo.GetByID(ctx, message.NotificationID)
	if err != nil {
		return fmt.Errorf("failed to fetch notification: %w", err)
	}

	// Update notification status to 'processing'
	err = c.notifRepo.UpdateStatus(ctx, notification.ID, models.UpdateNotificationStatusInput{
		Status: models.NotificationStatusProcessing,
	})
	if err != nil {
		log.Printf("[Consumer] WARNING: failed to update status to processing: %v", err)
	}

	// Publish status update
	if c.metricsService != nil {
		c.metricsService.PublishStatusUpdate(ctx, services.NotificationStatusUpdate{
			NotificationID: notification.ID,
			Status:         string(models.NotificationStatusProcessing),
			Message:        "Notification is being processed",
			Timestamp:      time.Now(),
		})
	}

	// Fetch all pending channels for this notification
	channelNotifications, err := c.channelNcnRepo.GetPendingByNotificationID(ctx, notification.ID)
	if err != nil {
		return fmt.Errorf("failed to fetch notification channels: %w", err)
	}

	if len(channelNotifications) == 0 {
		log.Printf("[Consumer] No pending channels for notification %s, marking as sent", notification.ID)
		c.notifRepo.UpdateStatus(ctx, notification.ID, models.UpdateNotificationStatusInput{
			Status: models.NotificationStatusSent,
		})
		return nil
	}

	// Process each channel
	successCount := 0
	failCount := 0

	for _, channelNotif := range channelNotifications {
		if err := c.processChannel(ctx, notification, channelNotif); err != nil {
			log.Printf("[Consumer] Failed to send via channel %s: %v", channelNotif.Channel.Name, err)
			failCount++
		} else {
			log.Printf("[Consumer] Successfully sent via channel %s", channelNotif.Channel.Name)
			successCount++
		}
	}

	// Aggregate results and update overall notification status
	finalStatus := c.aggregateStatus(successCount, failCount)
	log.Printf("[Consumer] Notification %s processed: %d success, %d failed. Final status: %s",
		notification.ID, successCount, failCount, finalStatus)

	err = c.notifRepo.UpdateStatus(ctx, notification.ID, models.UpdateNotificationStatusInput{
		Status: finalStatus,
	})
	if err != nil {
		log.Printf("[Consumer] WARNING: failed to update final status: %v", err)
	}

	// Record metrics and publish final status update
	if c.metricsService != nil {
		if finalStatus == models.NotificationStatusSent {
			c.metricsService.RecordSent(ctx, notification.ID)
		} else if finalStatus == models.NotificationStatusFailed {
			c.metricsService.RecordFailed(ctx, notification.ID)
		}

		message := fmt.Sprintf("Processed: %d success, %d failed", successCount, failCount)
		c.metricsService.PublishStatusUpdate(ctx, services.NotificationStatusUpdate{
			NotificationID: notification.ID,
			Status:         string(finalStatus),
			Message:        message,
			Timestamp:      time.Now(),
		})
	}

	return nil
}

// processChannel processes a single channel for a notification
func (c *Consumer) processChannel(ctx context.Context, notification *models.Notification, channelNotif *models.NotificationChannelNotification) error {
	// Update channel status to 'sending'
	err := c.channelNcnRepo.UpdateStatus(ctx, channelNotif.ID, models.UpdateChannelStatusInput{
		Status: models.ChannelStatusSending,
	})
	if err != nil {
		log.Printf("[Consumer] WARNING: failed to update channel status to sending: %v", err)
	}

	// Create a sender with the channel's specific configuration
	sender, err := c.createSenderForChannel(channelNotif.Channel)
	if err != nil {
		// Update channel status to 'failed'
		errMsg := err.Error()
		c.channelNcnRepo.UpdateStatus(ctx, channelNotif.ID, models.UpdateChannelStatusInput{
			Status:       models.ChannelStatusFailed,
			ErrorMessage: &errMsg,
		})
		return fmt.Errorf("failed to create sender for channel type %s: %w", channelNotif.Channel.Type, err)
	}

	// Validate recipients
	if err := sender.ValidateRecipients(channelNotif.Recipients); err != nil {
		// Update channel status to 'failed'
		errMsg := fmt.Sprintf("invalid recipients: %v", err)
		c.channelNcnRepo.UpdateStatus(ctx, channelNotif.ID, models.UpdateChannelStatusInput{
			Status:       models.ChannelStatusFailed,
			ErrorMessage: &errMsg,
		})
		return fmt.Errorf("invalid recipients: %w", err)
	}

	// Apply rate limiting if configured for this channel
	if channelNotif.Channel.RateLimitPerSec > 0 {
		allowed, err := c.rateLimiter.Allow(ctx, channelNotif.Channel.ID, channelNotif.Channel.RateLimitPerSec)
		if err != nil {
			log.Printf("[Consumer] WARNING: rate limiter error for channel %s: %v", channelNotif.Channel.Name, err)
			// Continue anyway - rate limiter failure shouldn't block sending
		} else if !allowed {
			// Rate limit exceeded - log and return error to requeue
			log.Printf("[Consumer] Rate limit exceeded for channel %s (%d/sec), requeuing message",
				channelNotif.Channel.Name, channelNotif.Channel.RateLimitPerSec)
			return fmt.Errorf("rate limit exceeded for channel %s", channelNotif.Channel.Name)
		}
	}

	// Send the notification
	if err := sender.Send(ctx, notification, channelNotif.Recipients); err != nil {
		// Update channel status to 'failed'
		errMsg := err.Error()
		c.channelNcnRepo.UpdateStatus(ctx, channelNotif.ID, models.UpdateChannelStatusInput{
			Status:       models.ChannelStatusFailed,
			ErrorMessage: &errMsg,
		})
		c.channelNcnRepo.IncrementRetryCount(ctx, channelNotif.ID)
		return fmt.Errorf("failed to send: %w", err)
	}

	// Update channel status to 'sent'
	err = c.channelNcnRepo.UpdateStatus(ctx, channelNotif.ID, models.UpdateChannelStatusInput{
		Status: models.ChannelStatusSent,
	})
	if err != nil {
		log.Printf("[Consumer] WARNING: failed to update channel status to sent: %v", err)
	}

	return nil
}

// createSenderForChannel creates a sender instance with the channel's specific configuration
func (c *Consumer) createSenderForChannel(channel *models.NotificationChannel) (services.NotificationSender, error) {
	switch channel.Type {
	case models.NotificationTypeEmail:
		return services.NewEmailSender(channel.Config), nil
	case models.NotificationTypeSMS:
		return services.NewSMSSender(channel.Config), nil
	case models.NotificationTypeWebhook:
		return services.NewWebhookSender(channel.Config), nil
	default:
		return nil, fmt.Errorf("unsupported channel type: %s", channel.Type)
	}
}

// aggregateStatus determines the final notification status based on channel results
func (c *Consumer) aggregateStatus(successCount, failCount int) models.NotificationStatus {
	totalCount := successCount + failCount

	if successCount == totalCount {
		// All channels succeeded
		return models.NotificationStatusSent
	} else if failCount == totalCount {
		// All channels failed
		return models.NotificationStatusFailed
	} else {
		// Some succeeded, some failed
		return models.NotificationStatusPartiallySent
	}
}

// Close closes the consumer channel
func (c *Consumer) Close() error {
	if c.channel != nil {
		log.Printf("[Consumer] Closing channel")
		return c.channel.Close()
	}
	return nil
}
