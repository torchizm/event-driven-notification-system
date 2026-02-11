package handlers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"

	"torchizm/event-driven-notification-system/internal/services"
)

var upgrader = websocket.FastHTTPUpgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(ctx *fasthttp.RequestCtx) bool {
		return true // Allow all origins for now
	},
}

// WebSocketHandler handles WebSocket connections for real-time updates
type WebSocketHandler struct {
	metricsService *services.MetricsService
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(metricsService *services.MetricsService) *WebSocketHandler {
	return &WebSocketHandler{
		metricsService: metricsService,
	}
}

// HandleNotificationUpdates handles WebSocket connections for notification status updates
func (h *WebSocketHandler) HandleNotificationUpdates(c fiber.Ctx) error {
	// Get notification ID from URL params
	notificationIDParam := c.Params("id")
	notificationID, err := uuid.Parse(notificationIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification ID",
		})
	}

	// Upgrade to WebSocket using fasthttp
	err = upgrader.Upgrade(c.RequestCtx(), func(conn *websocket.Conn) {
		defer conn.Close()

		log.Printf("[WebSocket] Client connected for notification: %s", notificationID)

		// Send initial status
		status, err := h.metricsService.GetNotificationStatus(context.Background(), notificationID)
		if err != nil {
			log.Printf("[WebSocket] Error getting initial status: %v", err)
		} else {
			conn.WriteJSON(map[string]interface{}{
				"type":   "initial_status",
				"status": status,
			})
		}

		// Subscribe to Redis pub/sub for this notification
		ctx := context.Background()
		pubsub := h.metricsService.SubscribeToUpdates(ctx, notificationID)
		defer pubsub.Close()

		// Create channel for receiving messages
		ch := pubsub.Channel()

		// Handle incoming messages and send to WebSocket
		for {
			select {
			case msg, ok := <-ch:
				if !ok {
					log.Printf("[WebSocket] Channel closed for notification: %s", notificationID)
					return
				}

				// Parse the update
				var update services.NotificationStatusUpdate
				if err := json.Unmarshal([]byte(msg.Payload), &update); err != nil {
					log.Printf("[WebSocket] Error parsing update: %v", err)
					continue
				}

				// Send update to WebSocket client
				if err := conn.WriteJSON(update); err != nil {
					log.Printf("[WebSocket] Error writing to client: %v", err)
					return
				}

				log.Printf("[WebSocket] Sent update to client: %s -> %s", notificationID, update.Status)

			case <-ctx.Done():
				log.Printf("[WebSocket] Context cancelled for notification: %s", notificationID)
				return
			}
		}
	})

	return err
}
