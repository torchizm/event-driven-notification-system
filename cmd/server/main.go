package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"torchizm/event-driven-notification-system/internal/config"
	"torchizm/event-driven-notification-system/internal/handlers"
	"torchizm/event-driven-notification-system/internal/repositories"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
	"torchizm/event-driven-notification-system/routes"
)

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
		Host:               getEnv("DATABASE_HOST", "localhost"),
		Port:               getEnvAsInt("DATABASE_PORT", 5432),
		User:               getEnv("DATABASE_USER", "notification_user"),
		Password:           getEnv("DATABASE_PASSWORD", "notification_password"),
		DBName:             getEnv("DATABASE_NAME", "notification_db"),
		MaxConns:           int32(getEnvAsInt("DATABASE_MAX_CONNS", 25)),
		MinConns:           int32(getEnvAsInt("DATABASE_MIN_CONNS", 5)),
		MaxConnLifetime:    time.Duration(getEnvAsInt("DATABASE_MAX_CONN_LIFETIME", 3600)) * time.Second,
		MaxConnIdleTime:    time.Duration(getEnvAsInt("DATABASE_MAX_CONN_IDLE_TIME", 1800)) * time.Second,
		HealthCheckPeriod:  time.Duration(getEnvAsInt("DATABASE_HEALTH_CHECK_PERIOD", 60)) * time.Second,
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
		log.Println("Running database migrations...")
		migrationsPath := getEnv("MIGRATIONS_PATH", "./migrations")
		databaseURL := fmt.Sprintf(
			"pgx5://%s:%s@%s:%d/%s?sslmode=disable",
			dbConfig.User,
			dbConfig.Password,
			dbConfig.Host,
			dbConfig.Port,
			dbConfig.DBName,
		)

		if err := config.RunMigrations(databaseURL, migrationsPath); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		log.Println("Database migrations completed")
	}

	// Initialize repositories
	notificationRepo := repositories.NewNotificationRepository(db)
	channelRepo := repositories.NewNotificationChannelRepository(db)

	// Initialize handlers
	notificationHandler := handlers.NewNotificationHandler(notificationRepo)
	channelHandler := handlers.NewNotificationChannelHandler(channelRepo)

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
	routes.SetupRoutes(app, notificationHandler, channelHandler)

	// Start server
	port := getEnv("PORT", "3000")
	address := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Server starting on %s", address)
	log.Fatal(app.Listen(address))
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
