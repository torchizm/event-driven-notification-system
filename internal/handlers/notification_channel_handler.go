package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"torchizm/event-driven-notification-system/internal/models"
	"torchizm/event-driven-notification-system/internal/repositories"
	customerrors "torchizm/event-driven-notification-system/pkg/errors"
)

// NotificationChannelHandler handles notification channel-related HTTP requests
type NotificationChannelHandler struct {
	repo repositories.NotificationChannelRepository
}

// NewNotificationChannelHandler creates a new notification channel handler
func NewNotificationChannelHandler(repo repositories.NotificationChannelRepository) *NotificationChannelHandler {
	return &NotificationChannelHandler{repo: repo}
}

// ListChannels handles GET /api/channels
func (h *NotificationChannelHandler) ListChannels(c fiber.Ctx) error {
	channels, err := h.repo.GetActive(c.Context())
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to get channels",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(fiber.Map{
		"channels": channels,
	})
}

// CreateChannel handles POST /api/channels
func (h *NotificationChannelHandler) CreateChannel(c fiber.Ctx) error {
	var input models.CreateNotificationChannelInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if input.Name == "" || input.Type == "" || input.Provider == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing required fields",
		})
	}

	// Validate notification type
	if !input.Type.Valid() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification type",
		})
	}

	channel, err := h.repo.Create(c.Context(), input)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeValidation:
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": appErr.Message,
				})
			case customerrors.ErrorTypeConflict:
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{
					"error": appErr.Message,
				})
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to create channel",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(channel)
}

// GetChannel handles GET /api/channels/:id
func (h *NotificationChannelHandler) GetChannel(c fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid channel ID",
		})
	}

	channel, err := h.repo.GetByID(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeNotFound:
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"error": "Channel not found",
				})
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to get channel",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(channel)
}

// UpdateChannel handles PUT /api/channels/:id
func (h *NotificationChannelHandler) UpdateChannel(c fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid channel ID",
		})
	}

	var input models.UpdateNotificationChannelInput
	if err := c.Bind().JSON(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate notification type if provided
	if input.Type != nil && !input.Type.Valid() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification type",
		})
	}

	channel, err := h.repo.Update(c.Context(), id, input)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeNotFound:
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"error": "Channel not found",
				})
			case customerrors.ErrorTypeValidation:
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": appErr.Message,
				})
			case customerrors.ErrorTypeConflict:
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{
					"error": appErr.Message,
				})
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to update channel",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.JSON(channel)
}

// DeleteChannel handles DELETE /api/channels/:id
func (h *NotificationChannelHandler) DeleteChannel(c fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid channel ID",
		})
	}

	err = h.repo.Delete(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*customerrors.AppError); ok {
			switch appErr.Type {
			case customerrors.ErrorTypeNotFound:
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"error": "Channel not found",
				})
			case customerrors.ErrorTypeDatabase:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Failed to delete channel",
				})
			}
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
