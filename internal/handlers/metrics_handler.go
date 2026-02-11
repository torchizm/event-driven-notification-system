package handlers

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/rabbitmq/amqp091-go"

	"torchizm/event-driven-notification-system/internal/services"
)

// MetricsHandler handles metrics-related HTTP requests
type MetricsHandler struct {
	metricsService *services.MetricsService
	rabbitConn     *amqp091.Connection
}

// NewMetricsHandler creates a new metrics handler
func NewMetricsHandler(metricsService *services.MetricsService, rabbitConn *amqp091.Connection) *MetricsHandler {
	return &MetricsHandler{
		metricsService: metricsService,
		rabbitConn:     rabbitConn,
	}
}

// GetMetrics handles GET /api/metrics
// @Summary Get system metrics
// @Description Retrieve real-time system metrics including queue depth, success rates, latency, and throughput
// @Tags Monitoring
// @Produce json
// @Success 200 {object} services.Metrics "System metrics"
// @Failure 500 {object} object{error=string} "Failed to retrieve metrics"
// @Router /metrics [get]
func (h *MetricsHandler) GetMetrics(c fiber.Ctx) error {
	// Get queue depth from RabbitMQ
	queueDepth := 0

	// Open a channel to inspect the queue
	ch, err := h.rabbitConn.Channel()
	if err != nil {
		log.Printf("[Metrics] Error opening channel: %v", err)
	} else {
		defer ch.Close()

		// Inspect the queue (passive declaration to get message count)
		queue, err := ch.QueueInspect("notifications")
		if err != nil {
			log.Printf("[Metrics] Error inspecting queue: %v", err)
		} else {
			queueDepth = queue.Messages
		}
	}

	// Get metrics from service
	metrics, err := h.metricsService.GetMetrics(context.Background(), queueDepth)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve metrics",
		})
	}

	return c.JSON(metrics)
}
