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
	api.Get("/notifications", notificationHandler.ListNotifications)

	// Batch notification routes
	batchNotifications := api.Group("/notifications/batch")
	batchNotifications.Post("/", notificationHandler.CreateBatchNotifications)
	batchNotifications.Get("/:batchId", notificationHandler.GetNotificationsByBatchID)

	// Routes with :id parameter - register all methods for the same path together
	notificationByID := api.Group("/notifications/:id")
	notificationByID.Get("/", notificationHandler.GetNotification)

	// Channel management routes
	api.Get("/channels", channelHandler.ListChannels)
	api.Post("/channels", channelHandler.CreateChannel)

	// Routes with :id parameter - register all methods for the same path together
	channelByID := api.Group("/channels/:id")
	channelByID.Get("/", channelHandler.GetChannel)
	channelByID.Put("/", channelHandler.UpdateChannel)
	channelByID.Patch("/", channelHandler.UpdateChannel)
	channelByID.Delete("/", channelHandler.DeleteChannel)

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

	// Swagger documentation - serve static files
	app.Get("/swagger/", func(c fiber.Ctx) error {
		// Redirect to index with trailing slash
		return c.Redirect().To("/swagger/index.html")
	})

	app.Get("/swagger/index.html", func(c fiber.Ctx) error {
		// Serve swagger UI HTML
		return c.Type("html").SendString(swaggerHTML)
	})

	app.Get("/swagger/swagger.json", func(c fiber.Ctx) error {
		return c.SendFile("./docs/swagger.json")
	})

	app.Get("/swagger/swagger.yaml", func(c fiber.Ctx) error {
		return c.SendFile("./docs/swagger.yaml")
	})
}

// swaggerHTML is the Swagger UI HTML template
const swaggerHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Notification System API - Swagger UI</title>
  <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css">
  <style>
    html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin:0; padding:0; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js"></script>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-standalone-preset.js"></script>
  <script>
    window.onload = function() {
      // Dynamically set the host and scheme based on current URL
      const currentScheme = window.location.protocol.replace(':', '');
      const currentHost = window.location.host;

      window.ui = SwaggerUIBundle({
        url: "/swagger/swagger.json",
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        plugins: [
          SwaggerUIBundle.plugins.DownloadUrl
        ],
        layout: "StandaloneLayout",
        // Override server URL to use current domain
        onComplete: function() {
          // Set the server URL to current domain
          const servers = [{
            url: currentScheme + '://' + currentHost + '/api',
            description: 'Current Server'
          }];
          window.ui.specActions.updateJsonSpec({
            ...window.ui.getState().getIn(['spec', 'json']).toJS(),
            servers: servers,
            host: currentHost,
            schemes: [currentScheme]
          });
        }
      });
    };
  </script>
</body>
</html>
`
