package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"torchizm/event-driven-notification-system/internal/config"
	"torchizm/event-driven-notification-system/internal/handlers"
	"torchizm/event-driven-notification-system/internal/queue"
	"torchizm/event-driven-notification-system/internal/repositories"
	"torchizm/event-driven-notification-system/internal/services"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
	"torchizm/event-driven-notification-system/routes"

	_ "torchizm/event-driven-notification-system/docs" // Import generated docs
)

// @title Event-Driven Notification System API
// @version 1.0
// @description Production-ready notification delivery system with multi-channel support, rate limiting, and real-time updates
// @description
// @description Features:
// @description - Multi-channel delivery (Email, SMS, Webhook)
// @description - Priority-based queue processing
// @description - Rate limiting per channel
// @description - Real-time metrics and monitoring
// @description - WebSocket live updates
// @description - Batch notification creation
// @description
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.email ismail.koc1@proton.me
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @BasePath /api
// @schemes http https
// @produce json
// @consumes json
func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file, using system environment variables")
	}

	// Initialize context
	ctx := context.Background()

	// Parse database configuration from environment variables
	dbConfig := config.DatabaseConfig{
		Host:              getEnv("DATABASE_HOST", "localhost"),
		Port:              getEnvAsInt("DATABASE_PORT", 5432),
		User:              getEnv("DATABASE_USER", "notification_user"),
		Password:          getEnv("DATABASE_PASSWORD", "notification_password"),
		DBName:            getEnv("DATABASE_NAME", "notification_db"),
		MaxConns:          int32(getEnvAsInt("DATABASE_MAX_CONNS", 25)),
		MinConns:          int32(getEnvAsInt("DATABASE_MIN_CONNS", 5)),
		MaxConnLifetime:   time.Duration(getEnvAsInt("DATABASE_MAX_CONN_LIFETIME", 3600)) * time.Second,
		MaxConnIdleTime:   time.Duration(getEnvAsInt("DATABASE_MAX_CONN_IDLE_TIME", 1800)) * time.Second,
		HealthCheckPeriod: time.Duration(getEnvAsInt("DATABASE_HEALTH_CHECK_PERIOD", 60)) * time.Second,
	}

	// Initialize database connection pool
	log.Println("Connecting to database...")
	db, err := config.NewDatabase(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established")

	// Initialize Redis connection
	log.Println("Connecting to Redis...")
	redisConfig := config.GetRedisConfigFromEnv(getEnv, getEnvAsInt)
	redisClient, err := config.NewRedis(ctx, redisConfig)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()
	log.Println("Redis connection established")

	// Initialize RabbitMQ connection
	log.Println("Connecting to RabbitMQ...")
	rabbitMQConfig := config.GetRabbitMQConfigFromEnv(getEnv, getEnvAsInt)
	rabbitMQConn, err := config.NewRabbitMQ(rabbitMQConfig)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitMQConn.Close()
	log.Println("RabbitMQ connection established")

	// Run migrations if enabled
	if getEnvAsBool("RUN_MIGRATIONS", true) {
		log.Println("Checking database migrations...")
		migrationsPath := getEnv("MIGRATIONS_PATH", "./migrations")
		databaseURL := fmt.Sprintf(
			"pgx5://%s:%s@%s:%d/%s?sslmode=disable",
			dbConfig.User,
			dbConfig.Password,
			dbConfig.Host,
			dbConfig.Port,
			dbConfig.DBName,
		)

		migrationInfo, err := config.RunMigrations(databaseURL, migrationsPath)
		if err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}

		if migrationInfo.Applied {
			log.Printf("Database migrations completed successfully")
		}

		if migrationInfo.Dirty {
			log.Printf("WARNING: Database schema is in a dirty state - manual intervention may be required")
		}
	}

	// Initialize repositories
	notificationRepo := repositories.NewNotificationRepository(db)
	channelRepo := repositories.NewNotificationChannelRepository(db)
	channelNcnRepo := repositories.NewNotificationChannelNotificationRepository(db)

	// Initialize sender factory and register senders
	senderFactory := services.NewSenderFactory()

	// Register SMS sender
	smsSender := services.NewSMSSender(nil) // TODO: Pass Twilio config when implementing
	senderFactory.Register(smsSender)

	// Register Email sender
	emailSender := services.NewEmailSender(nil) // TODO: Pass SMTP config when implementing
	senderFactory.Register(emailSender)

	// Register Webhook sender
	webhookSender := services.NewWebhookSender(nil)
	senderFactory.Register(webhookSender)

	log.Printf("Registered %d notification senders (SMS, Email, Webhook)", 3)

	// Initialize rate limiter
	rateLimiter := services.NewRateLimiter(redisClient)
	log.Println("Rate limiter initialized")

	// Initialize metrics service
	metricsService := services.NewMetricsService(redisClient)
	log.Println("Metrics service initialized")

	// Initialize RabbitMQ producer
	producerConfig := queue.ProducerConfig{
		Connection:   rabbitMQConn,
		ExchangeName: getEnv("RABBITMQ_EXCHANGE_NAME", "notifications.topic"),
		QueueName:    getEnv("RABBITMQ_QUEUE_NAME", "notifications"),
		RoutingKey:   getEnv("RABBITMQ_ROUTING_KEY", "notification.created"),
	}
	producer, err := queue.NewProducer(producerConfig)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ producer: %v", err)
	}
	defer producer.Close()
	log.Println("RabbitMQ producer initialized")

	// Initialize RabbitMQ consumer
	consumerConfig := queue.ConsumerConfig{
		Connection:       rabbitMQConn,
		QueueName:        getEnv("RABBITMQ_QUEUE_NAME", "notifications"),
		Prefetch:         getEnvAsInt("RABBITMQ_CONSUMER_PREFETCH", 1),
		NotificationRepo: notificationRepo,
		ChannelNcnRepo:   channelNcnRepo,
		SenderFactory:    senderFactory,
		RateLimiter:      rateLimiter,
		MetricsService:   metricsService,
	}
	consumer, err := queue.NewConsumer(consumerConfig)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ consumer: %v", err)
	}
	defer consumer.Close()
	log.Println("RabbitMQ consumer initialized")

	// Start consumer in background with cancellable context
	consumerCtx, consumerCancel := context.WithCancel(ctx)
	defer consumerCancel()

	go func() {
		log.Println("Starting RabbitMQ consumer...")
		if err := consumer.Start(consumerCtx); err != nil {
			if err != context.Canceled {
				log.Printf("Consumer error: %v", err)
			}
		}
		log.Println("RabbitMQ consumer stopped")
	}()

	// Initialize validator
	validator := services.NewNotificationValidator()
	log.Println("Notification validator initialized")

	// Initialize handlers
	notificationHandler := handlers.NewNotificationHandler(notificationRepo, channelNcnRepo, producer, validator, metricsService)
	channelHandler := handlers.NewNotificationChannelHandler(channelRepo)
	metricsHandler := handlers.NewMetricsHandler(metricsService, rabbitMQConn)
	websocketHandler := handlers.NewWebSocketHandler(metricsService)

	// Initialize Fiber app with custom error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
	})

	// Health check endpoint
	app.Get("/health", func(c fiber.Ctx) error {
		healthStatus := fiber.Map{
			"status": "healthy",
		}

		// Check database connection
		if err := db.Ping(ctx); err != nil {
			healthStatus["database"] = "disconnected"
			healthStatus["database_error"] = err.Error()
			healthStatus["status"] = "unhealthy"
		} else {
			healthStatus["database"] = "connected"
		}

		// Check Redis connection
		if err := redisClient.Ping(ctx).Err(); err != nil {
			healthStatus["redis"] = "disconnected"
			healthStatus["redis_error"] = err.Error()
			healthStatus["status"] = "unhealthy"
		} else {
			healthStatus["redis"] = "connected"
		}

		// Check RabbitMQ connection
		if rabbitMQConn.IsClosed() {
			healthStatus["rabbitmq"] = "disconnected"
			healthStatus["status"] = "unhealthy"
		} else {
			healthStatus["rabbitmq"] = "connected"
		}

		// Return appropriate status code
		if healthStatus["status"] == "unhealthy" {
			return c.Status(fiber.StatusServiceUnavailable).JSON(healthStatus)
		}

		return c.JSON(healthStatus)
	})

	// Setup API routes
	routes.SetupRoutes(app, notificationHandler, channelHandler, metricsHandler, websocketHandler)

	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Start server in goroutine
	port := getEnv("PORT", "3000")
	address := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Server starting on %s", address)

	go func() {
		if err := app.Listen(address); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("Shutting down gracefully...")

	// Cancel consumer context first
	consumerCancel()
	time.Sleep(2 * time.Second) // Give consumer time to finish current message

	// Shutdown Fiber app
	if err := app.Shutdown(); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}

// customErrorHandler handles Fiber errors and converts AppErrors to appropriate responses
func customErrorHandler(c fiber.Ctx, err error) error {
	// Default to 500 Internal Server Error
	code := fiber.StatusInternalServerError
	message := "Internal server error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// Check if it's an AppError
	if appErr, ok := err.(*customerrors.AppError); ok {
		switch appErr.Type {
		case customerrors.ErrorTypeNotFound:
			code = fiber.StatusNotFound
		case customerrors.ErrorTypeValidation:
			code = fiber.StatusBadRequest
		case customerrors.ErrorTypeBadRequest:
			code = fiber.StatusBadRequest
		case customerrors.ErrorTypeUnauthorized:
			code = fiber.StatusUnauthorized
		case customerrors.ErrorTypeForbidden:
			code = fiber.StatusForbidden
		case customerrors.ErrorTypeConflict:
			code = fiber.StatusConflict
		case customerrors.ErrorTypeDatabase:
			code = fiber.StatusInternalServerError
		case customerrors.ErrorTypeInternal:
			code = fiber.StatusInternalServerError
		}
		message = appErr.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt retrieves an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

// getEnvAsBool retrieves an environment variable as a boolean or returns a default value
func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}
