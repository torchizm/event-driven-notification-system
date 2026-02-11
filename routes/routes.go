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
}
