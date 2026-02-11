package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"torchizm/event-driven-notification-system/internal/models"
)

// NotificationMessage represents the message published to RabbitMQ
type NotificationMessage struct {
	NotificationID uuid.UUID `json:"notification_id"`
	Priority       int       `json:"priority"`
}

// Producer handles publishing notification messages to RabbitMQ
type Producer struct {
	conn         *amqp.Connection
	channel      *amqp.Channel
	exchangeName string
	queueName    string
	routingKey   string
}

// ProducerConfig holds the configuration for the producer
type ProducerConfig struct {
	Connection   *amqp.Connection
	ExchangeName string
	QueueName    string
	RoutingKey   string
}

// NewProducer creates a new RabbitMQ producer
func NewProducer(config ProducerConfig) (*Producer, error) {
	// Create a channel
	channel, err := config.Connection.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	producer := &Producer{
		conn:         config.Connection,
		channel:      channel,
		exchangeName: config.ExchangeName,
		queueName:    config.QueueName,
		routingKey:   config.RoutingKey,
	}

	// Initialize exchange, queue, and binding
	if err := producer.setup(); err != nil {
		channel.Close()
		return nil, fmt.Errorf("failed to setup producer: %w", err)
	}

	log.Printf("[Producer] Initialized: exchange=%s, queue=%s, routing_key=%s",
		config.ExchangeName, config.QueueName, config.RoutingKey)

	return producer, nil
}

// setup declares the exchange, queue, and binding
func (p *Producer) setup() error {
	// Declare topic exchange
	err := p.channel.ExchangeDeclare(
		p.exchangeName, // name
		"topic",        // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue with priority support
	args := amqp.Table{
		"x-max-priority": int32(10), // Support priorities 0-10
	}

	_, err = p.channel.QueueDeclare(
		p.queueName, // name
		true,        // durable
		false,       // delete when unused
		false,       // exclusive
		false,       // no-wait
		args,        // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange
	err = p.channel.QueueBind(
		p.queueName,    // queue name
		p.routingKey,   // routing key
		p.exchangeName, // exchange
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	return nil
}

// PublishNotification publishes a notification message to the queue
func (p *Producer) PublishNotification(ctx context.Context, notificationID uuid.UUID, priority models.NotificationPriority) error {
	message := NotificationMessage{
		NotificationID: notificationID,
		Priority:       priorityToInt(priority),
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = p.channel.PublishWithContext(
		ctx,
		p.exchangeName, // exchange
		p.routingKey,   // routing key
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent, // Persistent messages
			ContentType:  "application/json",
			Body:         body,
			Priority:     uint8(message.Priority),
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	log.Printf("[Producer] Published notification %s with priority %d to queue %s",
		notificationID, message.Priority, p.queueName)

	return nil
}

// Close closes the producer channel
func (p *Producer) Close() error {
	if p.channel != nil {
		log.Printf("[Producer] Closing channel")
		return p.channel.Close()
	}
	return nil
}

// priorityToInt converts NotificationPriority to integer (0-10)
func priorityToInt(priority models.NotificationPriority) int {
	switch priority {
	case models.NotificationPriorityCritical:
		return 10
	case models.NotificationPriorityHigh:
		return 7
	case models.NotificationPriorityNormal:
		return 5
	case models.NotificationPriorityLow:
		return 2
	default:
		return 5
	}
}
