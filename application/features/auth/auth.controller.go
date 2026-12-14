package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"fms-workspace-api/application/helpers"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Controller struct {
	service *Service
}

func NewController(
	service *Service,
) *Controller {
	return &Controller{
		service: service,
	}
}

// POST /api/v1/auth/register
func (h *Controller) Register(c *gin.Context) {
	var request RegisterRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Validation failed",
			err.Error(),
		)

		return
	}

	result, err := h.service.Register(
		c.Request.Context(),
		request,
	)

	if err != nil {
		h.handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusCreated,
		"User registered successfully",
		result,
	)
}

// POST /api/v1/auth/login
func (h *Controller) Login(c *gin.Context) {
	var request LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Validation failed",
			err.Error(),
		)

		return
	}

	result, err := h.service.Login(
		c.Request.Context(),
		request,
	)

	if err != nil {
		h.handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Login successfully",
		result,
	)
}

// GET /api/v1/auth/me
func (h *Controller) Me(c *gin.Context) {
	value, exists := c.Get("user_id")

	if !exists {
		h.handleError(
			c,
			ErrUnauthorized,
		)

		return
	}

	userID, valid := value.(uuid.UUID)

	if !valid {
		h.handleError(
			c,
			ErrUnauthorized,
		)

		return
	}

	result, err := h.service.Me(
		c.Request.Context(),
		userID,
	)

	if err != nil {
		h.handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"User retrieved successfully",
		result,
	)
}

func (h *Controller) handleError(
	c *gin.Context,
	err error,
) {
	status := http.StatusInternalServerError

	message := "Internal server error"

	switch {
	case errors.Is(err, ErrUserExists):
		status = http.StatusConflict
		message = err.Error()

	case errors.Is(err, ErrInvalidRegistration):
		status = http.StatusBadRequest
		message = err.Error()

	case errors.Is(err, ErrInvalidCredentials):
		status = http.StatusUnauthorized
		message = err.Error()

	case errors.Is(err, ErrUnauthorized):
		status = http.StatusUnauthorized
		message = err.Error()

	case errors.Is(err, ErrRegistrationDisabled):
		status = http.StatusForbidden
		message = err.Error()

	default:
		slog.Error(
			"Authentication operation failed",
			"error", err,
		)
	}

	helpers.ErrorResponse(
		c,
		status,
		message,
		nil,
	)
}
