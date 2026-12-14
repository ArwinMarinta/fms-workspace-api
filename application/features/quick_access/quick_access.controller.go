package quick_access

import (
	"errors"
	"log"
	"net/http"

	"fms-workspace-api/application/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		helpers.ErrorResponse(
			c, http.StatusNotFound,
			"Quick access tool not found", nil,
		)

	case errors.Is(err, ErrInvalidRequest):
		helpers.ErrorResponse(
			c, http.StatusBadRequest,
			err.Error(), nil,
		)

	default:
		log.Printf("Quick Access API error: %v", err)

		helpers.ErrorResponse(
			c, http.StatusInternalServerError,
			"Internal server error", nil,
		)
	}
}

func (ctrl *Controller) FindAll(c *gin.Context) {
	var request Query

	if err := c.ShouldBindQuery(&request); err != nil {
		helpers.ErrorResponse(
			c, http.StatusBadRequest,
			"Invalid query parameters", err.Error(),
		)
		return
	}

	data, err := ctrl.service.FindAll(
		c.Request.Context(), request,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c, http.StatusOK,
		"Quick access tools retrieved successfully", data,
	)
}

func (ctrl *Controller) FindByID(c *gin.Context) {
	id, valid := helpers.GetUUIDParam(c, "id")

	if !valid {
		return
	}

	data, err := ctrl.service.FindByID(
		c.Request.Context(), id,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c, http.StatusOK,
		"Quick access detail retrieved successfully", data,
	)
}

func (ctrl *Controller) Create(c *gin.Context) {
	userID, err := helpers.GetAuthenticatedUserID(c)

	if err != nil {
		helpers.ErrorResponse(
			c, http.StatusUnauthorized,
			"Unauthorized", nil,
		)
		return
	}

	var request CreateRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c, http.StatusBadRequest,
			"Validation failed", err.Error(),
		)
		return
	}

	data, err := ctrl.service.Create(
		c.Request.Context(), request, userID,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c, http.StatusCreated,
		"Quick access tool created successfully", data,
	)
}

func (ctrl *Controller) Update(c *gin.Context) {
	id, valid := helpers.GetUUIDParam(c, "id")

	if !valid {
		return
	}

	var request UpdateRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c, http.StatusBadRequest,
			"Validation failed", err.Error(),
		)
		return
	}

	data, err := ctrl.service.Update(
		c.Request.Context(), id, request,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c, http.StatusOK,
		"Quick access tool updated successfully", data,
	)
}

func (ctrl *Controller) UpdateFavorite(c *gin.Context) {
	id, valid := helpers.GetUUIDParam(c, "id")

	if !valid {
		return
	}

	var request FavoriteRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c, http.StatusBadRequest,
			"Validation failed", err.Error(),
		)
		return
	}

	data, err := ctrl.service.UpdateFavorite(
		c.Request.Context(), id, request,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c, http.StatusOK,
		"Quick access favorite updated successfully", data,
	)
}

func (ctrl *Controller) Delete(c *gin.Context) {
	id, valid := helpers.GetUUIDParam(c, "id")

	if !valid {
		return
	}

	err := ctrl.service.Delete(
		c.Request.Context(), id,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c, http.StatusOK,
		"Quick access tool deleted successfully", nil,
	)
}
