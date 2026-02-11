package handlers

import (
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"torchizm/event-driven-notification-system/internal/models"
	"torchizm/event-driven-notification-system/internal/queue"
	"torchizm/event-driven-notification-system/internal/repositories"
	"torchizm/event-driven-notification-system/internal/services"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
)

// NotificationHandler handles notification-related HTTP requests
type NotificationHandler struct {
	repo           repositories.NotificationRepository
	channelNcnRepo repositories.NotificationChannelNotificationRepository
	producer       *queue.Producer
	validator      *services.NotificationValidator
	metricsService *services.MetricsService
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(
	repo repositories.NotificationRepository,
	channelNcnRepo repositories.NotificationChannelNotificationRepository,
	producer *queue.Producer,
	validator *services.NotificationValidator,
	metricsService *services.MetricsService,
) *NotificationHandler {
	return &NotificationHandler{
		repo:           repo,
		channelNcnRepo: channelNcnRepo,
		producer:       producer,
		validator:      validator,
		metricsService: metricsService,
	}
}

// CreateNotification handles POST /api/notifications
// @Summary Create a new notification
// @Description Create a single notification and queue it for asynchronous processing through configured channels
// @Tags Notifications
// @Accept json
// @Produce json
// @Param notification body models.CreateNotificationInput true "Notification details"
// @Success 201 {object} models.Notification "Notification created successfully"
// @Failure 400 {object} object{error=string} "Invalid request body or validation error"
// @Failure 500 {object} object{error=string} "Internal server error"
// @Router /notifications [post]
func (h *NotificationHandler) CreateNotification(c fiber.Ctx) error {
	var input models.CreateNotificationInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate input using validator
	if err := h.validator.ValidateCreateInput(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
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

	// Record metrics
	if err := h.metricsService.RecordCreated(c.Context(), notification.ID); err != nil {
		log.Printf("[Handler] WARNING: Failed to record metrics: %v", err)
	}

	log.Printf("[Handler] Created notification %s with %d channels and published to queue",
		notification.ID, len(input.Channels))

	// Return 201 Created immediately (processing happens asynchronously)
	return c.Status(fiber.StatusCreated).JSON(notification)
}

// CreateBatchNotifications handles POST /api/notifications/batch
// @Summary Create multiple notifications in batch
// @Description Create 1-1000 notifications in a single request with partial success support
// @Tags Notifications
// @Accept json
// @Produce json
// @Param batch body models.CreateBatchNotificationInput true "Batch of notifications (1-1000)"
// @Success 201 {object} models.BatchNotificationResponse "All notifications created successfully"
// @Success 207 {object} models.BatchNotificationResponse "Partial success - some notifications failed"
// @Failure 400 {object} object{error=string,max=int,requested=int} "Too many notifications in batch"
// @Router /notifications/batch [post]
func (h *NotificationHandler) CreateBatchNotifications(c fiber.Ctx) error {
	var input models.CreateBatchNotificationInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate batch size
	if len(input.Notifications) < services.MinNotificationsPerBatch {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "At least one notification is required",
		})
	}
	if len(input.Notifications) > services.MaxNotificationsPerBatch {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":     "Too many notifications in batch",
			"max":       services.MaxNotificationsPerBatch,
			"requested": len(input.Notifications),
		})
	}

	log.Printf("[Handler] Creating batch of %d notifications", len(input.Notifications))

	response := models.BatchNotificationResponse{
		IDs:    make([]uuid.UUID, 0, len(input.Notifications)),
		Errors: make([]models.BatchError, 0),
	}

	// Process each notification
	for i, notifInput := range input.Notifications {
		// Validate the notification
		if err := h.validator.ValidateCreateInput(notifInput); err != nil {
			response.Errors = append(response.Errors, models.BatchError{
				Index:   i,
				Message: err.Error(),
			})
			continue
		}

		// Create the notification record
		notification, err := h.repo.Create(c.Context(), notifInput)
		if err != nil {
			log.Printf("[Handler] ERROR: Failed to create notification at index %d: %v", i, err)
			response.Errors = append(response.Errors, models.BatchError{
				Index:   i,
				Message: "Failed to create notification",
			})
			continue
		}

		// Create junction records for each channel
		for _, channelInput := range notifInput.Channels {
			junctionInput := models.CreateNotificationChannelNotificationInput{
				NotificationID: notification.ID,
				ChannelID:      channelInput.ChannelID,
				Recipients:     channelInput.Recipients,
			}

			_, err := h.channelNcnRepo.Create(c.Context(), junctionInput)
			if err != nil {
				log.Printf("[Handler] ERROR: Failed to create junction record for notification %s, channel %s: %v",
					notification.ID, channelInput.ChannelID, err)
				// Continue with other channels even if one fails
			}
		}

		// Publish notification to RabbitMQ queue
		err = h.producer.PublishNotification(c.Context(), notification.ID, notification.Priority)
		if err != nil {
			log.Printf("[Handler] ERROR: Failed to publish notification %s to queue: %v",
				notification.ID, err)
			response.Errors = append(response.Errors, models.BatchError{
				Index:   i,
				Message: "Failed to queue notification for processing",
			})
			continue
		}

		// Record metrics
		if err := h.metricsService.RecordCreated(c.Context(), notification.ID); err != nil {
			log.Printf("[Handler] WARNING: Failed to record metrics for batch notification: %v", err)
		}

		// Success - add to response
		response.IDs = append(response.IDs, notification.ID)
		response.TotalCreated++
		response.TotalQueued++
	}

	log.Printf("[Handler] Batch creation completed: %d created, %d errors",
		response.TotalCreated, len(response.Errors))

	// Return 201 Created with results
	statusCode := fiber.StatusCreated
	if response.TotalCreated == 0 {
		statusCode = fiber.StatusBadRequest // All failed
	} else if len(response.Errors) > 0 {
		statusCode = fiber.StatusMultiStatus // Partial success (207)
	}

	return c.Status(statusCode).JSON(response)
}

// GetNotification handles GET /api/notifications/:id
// @Summary Get a notification by ID
// @Description Retrieve a single notification by its UUID
// @Tags Notifications
// @Produce json
// @Param id path string true "Notification ID (UUID)"
// @Success 200 {object} models.Notification "Notification found"
// @Failure 400 {object} object{error=string} "Invalid notification ID format"
// @Failure 404 {object} object{error=string} "Notification not found"
// @Failure 500 {object} object{error=string} "Internal server error"
// @Router /notifications/{id} [get]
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


// GetNotificationsByBatchID handles GET /api/notifications/batch/:batchId
// @Summary Get notifications by batch ID
// @Description Retrieve all notifications created in a specific batch
// @Tags Notifications
// @Produce json
// @Param batchId path string true "Batch ID (UUID)"
// @Success 200 {object} object{batch_id=string,count=int,notifications=[]models.Notification} "Batch notifications"
// @Failure 400 {object} object{error=string} "Invalid batch ID format"
// @Failure 500 {object} object{error=string} "Internal server error"
// @Router /notifications/batch/{batchId} [get]
func (h *NotificationHandler) GetNotificationsByBatchID(c fiber.Ctx) error {
	batchIDParam := c.Params("batchId")
	batchID, err := uuid.Parse(batchIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid batch ID",
		})
	}

	notifications, err := h.repo.GetByBatchID(c.Context(), batchID)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to get notifications by batch ID",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(fiber.Map{
		"batch_id":      batchID,
		"count":         len(notifications),
		"notifications": notifications,
	})
}

// ListNotifications handles GET /api/notifications with filtering and pagination
// @Summary List notifications with filters
// @Description Get paginated list of notifications with optional filtering by status, type, and priority
// @Tags Notifications
// @Produce json
// @Param status query string false "Filter by status (pending, processing, sent, failed, partially_sent, retrying, canceled)"
// @Param type query string false "Filter by type (email, sms, webhook)"
// @Param priority query string false "Filter by priority (low, normal, high, critical)"
// @Param limit query int false "Number of results per page (default: 20, max: 100)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Success 200 {object} object{notifications=[]models.Notification,total=int,limit=int,offset=int} "List of notifications with pagination"
// @Failure 400 {object} object{error=string} "Invalid query parameters"
// @Failure 500 {object} object{error=string} "Internal server error"
// @Router /notifications [get]
func (h *NotificationHandler) ListNotifications(c fiber.Ctx) error {
	filter := models.ListNotificationsFilter{
		Limit:  20,  // default
		Offset: 0,   // default
	}

	// Parse query parameters
	if status := c.Query("status"); status != "" {
		s := models.NotificationStatus(status)
		filter.Status = &s
	}

	if notifType := c.Query("type"); notifType != "" {
		t := models.NotificationType(notifType)
		filter.Type = &t
	}

	if channelID := c.Query("channel_id"); channelID != "" {
		if id, err := uuid.Parse(channelID); err == nil {
			filter.ChannelID = &id
		}
	}

	if batchID := c.Query("batch_id"); batchID != "" {
		if id, err := uuid.Parse(batchID); err == nil {
			filter.BatchID = &id
		}
	}

	if startDate := c.Query("start_date"); startDate != "" {
		if t, err := time.Parse(time.RFC3339, startDate); err == nil {
			filter.StartDate = &t
		}
	}

	if endDate := c.Query("end_date"); endDate != "" {
		if t, err := time.Parse(time.RFC3339, endDate); err == nil {
			filter.EndDate = &t
		}
	}

	if limitParam := c.Query("limit"); limitParam != "" {
		if parsedLimit, err := strconv.Atoi(limitParam); err == nil && parsedLimit > 0 {
			filter.Limit = parsedLimit
		}
	}

	if offsetParam := c.Query("offset"); offsetParam != "" {
		if parsedOffset, err := strconv.Atoi(offsetParam); err == nil && parsedOffset >= 0 {
			filter.Offset = parsedOffset
		}
	}

	notifications, total, err := h.repo.ListWithFilters(c.Context(), filter)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to list notifications",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(fiber.Map{
		"notifications": notifications,
		"total":         total,
		"limit":         filter.Limit,
		"offset":        filter.Offset,
		"has_more":      (filter.Offset + filter.Limit) < total,
	})
}
