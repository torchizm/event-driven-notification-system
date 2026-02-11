package routes

import (
	"github.com/gofiber/fiber/v3"

	"torchizm/event-driven-notification-system/internal/handlers"
)

// SetupRoutes configures all application routes
func SetupRoutes(
	app *fiber.App,
	notificationHandler *handlers.NotificationHandler,
	channelHandler *handlers.NotificationChannelHandler,
	metricsHandler *handlers.MetricsHandler,
	websocketHandler *handlers.WebSocketHandler,
) {
	// API group
	api := app.Group("/api")

	// Notification routes
	api.Post("/notifications", notificationHandler.CreateNotification)
	api.Post("/notifications/batch", notificationHandler.CreateBatchNotifications)    // Create batch (must be before :id)
	api.Get("/notifications", notificationHandler.ListNotifications)                   // List with filters
	api.Get("/notifications/batch/:batchId", notificationHandler.GetNotificationsByBatchID) // Get by batch ID (must be before :id)
	api.Get("/notifications/:id", notificationHandler.GetNotification)                // Get by ID

	// Channel management routes
	api.Get("/channels", channelHandler.ListChannels)
	api.Post("/channels", channelHandler.CreateChannel)
	api.Get("/channels/:id", channelHandler.GetChannel)
	api.Put("/channels/:id", channelHandler.UpdateChannel)
	api.Delete("/channels/:id", channelHandler.DeleteChannel)

	// Metrics route
	api.Get("/metrics", metricsHandler.GetMetrics)

	// WebSocket route for real-time notification updates
	app.Get("/ws/notifications/:id", websocketHandler.HandleNotificationUpdates)

	// Serve WebSocket demo page
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendFile("./web/websocket-demo.html")
	})
	app.Get("/demo", func(c fiber.Ctx) error {
		return c.SendFile("./web/websocket-demo.html")
	})
}
