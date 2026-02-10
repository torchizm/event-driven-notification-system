package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"torchizm/event-driven-notification-system/internal/models"
	"torchizm/event-driven-notification-system/internal/queue"
	"torchizm/event-driven-notification-system/internal/repositories"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
)

// NotificationHandler handles notification-related HTTP requests
type NotificationHandler struct {
	repo           repositories.NotificationRepository
	channelNcnRepo repositories.NotificationChannelNotificationRepository
	producer       *queue.Producer
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(
	repo repositories.NotificationRepository,
	channelNcnRepo repositories.NotificationChannelNotificationRepository,
	producer *queue.Producer,
) *NotificationHandler {
	return &NotificationHandler{
		repo:           repo,
		channelNcnRepo: channelNcnRepo,
		producer:       producer,
	}
}

// CreateNotification handles POST /api/notifications
func (h *NotificationHandler) CreateNotification(c fiber.Ctx) error {
	var input models.CreateNotificationInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if input.UserID == "" || input.Type == "" || input.Subject == "" || input.Body == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing required fields: user_id, type, subject, body",
		})
	}

	// Validate at least one channel is provided
	if len(input.Channels) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "At least one channel must be provided",
		})
	}

	// Validate notification type
	if !input.Type.Valid() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification type",
		})
	}

	// Create the notification record
	notification, err := h.repo.Create(c.Context(), input)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeValidation:
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": appErr.Message,
				})
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to create notification",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	// Create junction records for each channel
	for _, channelInput := range input.Channels {
		junctionInput := models.CreateNotificationChannelNotificationInput{
			NotificationID: notification.ID,
			ChannelID:      channelInput.ChannelID,
			Recipients:     channelInput.Recipients,
		}

		_, err := h.channelNcnRepo.Create(c.Context(), junctionInput)
		if err != nil {
			log.Printf("[Handler] ERROR: Failed to create junction record for channel %s: %v",
				channelInput.ChannelID, err)
			// Continue with other channels even if one fails
			// TODO: Consider rolling back the notification creation in production
		}
	}

	// Publish notification to RabbitMQ queue for asynchronous processing
	err = h.producer.PublishNotification(c.Context(), notification.ID, notification.Priority)
	if err != nil {
		log.Printf("[Handler] ERROR: Failed to publish notification %s to queue: %v",
			notification.ID, err)
		// Return error since the notification won't be processed
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to queue notification for processing",
		})
	}

	log.Printf("[Handler] Created notification %s with %d channels and published to queue",
		notification.ID, len(input.Channels))

	// Return 201 Created immediately (processing happens asynchronously)
	return c.Status(fiber.StatusCreated).JSON(notification)
}

// GetNotification handles GET /api/notifications/:id
func (h *NotificationHandler) GetNotification(c fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification ID",
		})
	}

	notification, err := h.repo.GetByID(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeNotFound:
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"error": "Notification not found",
				})
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to get notification",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(notification)
}

// GetUserNotifications handles GET /api/users/:userId/notifications
func (h *NotificationHandler) GetUserNotifications(c fiber.Ctx) error {
	userID := c.Params("userId")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "User ID is required",
		})
	}

	// Parse pagination parameters
	limit := 20
	offset := 0

	if limitParam := c.Query("limit"); limitParam != "" {
		if parsedLimit, err := strconv.Atoi(limitParam); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	if offsetParam := c.Query("offset"); offsetParam != "" {
		if parsedOffset, err := strconv.Atoi(offsetParam); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	notifications, err := h.repo.GetByUserID(c.Context(), userID, limit, offset)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to get user notifications",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(fiber.Map{
		"notifications": notifications,
		"limit":         limit,
		"offset":        offset,
	})
}
