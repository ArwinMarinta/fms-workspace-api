package release

import (
	"errors"
	"log"
	"net/http"

	"fms-workspace-api/application/helpers"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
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

func handleError(
	c *gin.Context,
	err error,
) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		helpers.ErrorResponse(
			c,
			http.StatusNotFound,
			"Data not found",
			nil,
		)

	case errors.Is(err, ErrInvalidRequest),
		errors.Is(err, ErrDuplicateRepository),
		errors.Is(err, ErrTicketIdentityChanged):
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
			nil,
		)

	case errors.Is(err, gorm.ErrDuplicatedKey):
		helpers.ErrorResponse(
			c,
			http.StatusConflict,
			"Duplicate data",
			nil,
		)

	default:
		var pgError *pgconn.PgError

		if errors.As(err, &pgError) &&
			pgError.Code == "23505" {
			helpers.ErrorResponse(
				c,
				http.StatusConflict,
				"Duplicate data",
				nil,
			)

			return
		}

		log.Printf("Release API error: %v", err)

		helpers.ErrorResponse(
			c,
			http.StatusInternalServerError,
			"Internal server error",
			nil,
		)
	}
}

func getAuthenticatedUserID(
	c *gin.Context,
) (uuid.UUID, error) {
	value, exists := c.Get("user_id")

	if !exists {
		return uuid.Nil, errors.New(
			"unauthenticated",
		)
	}

	switch id := value.(type) {
	case uuid.UUID:
		if id == uuid.Nil {
			return uuid.Nil, errors.New(
				"invalid user ID",
			)
		}

		return id, nil

	case string:
		parsedID, err := uuid.Parse(id)

		if err != nil || parsedID == uuid.Nil {
			return uuid.Nil, errors.New(
				"invalid user ID",
			)
		}

		return parsedID, nil

	default:
		return uuid.Nil, errors.New(
			"invalid user ID",
		)
	}
}

func getReleaseID(
	c *gin.Context,
) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))

	if err != nil || id == uuid.Nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid release ID",
			nil,
		)

		return uuid.Nil, false
	}

	return id, true
}

// GET /releases
func (ctrl *Controller) FindAll(c *gin.Context) {
	var request ReleaseQuery

	if err := c.ShouldBindQuery(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid query parameters",
			err.Error(),
		)

		return
	}

	data, err := ctrl.service.FindAll(
		c.Request.Context(),
		request,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Release data retrieved successfully",
		data,
	)
}

// GET /releases/:id
func (ctrl *Controller) FindByID(c *gin.Context) {
	id, valid := getReleaseID(c)

	if !valid {
		return
	}

	data, err := ctrl.service.FindByID(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Release detail retrieved successfully",
		data,
	)
}

// POST /releases
func (ctrl *Controller) Create(c *gin.Context) {
	userID, err := getAuthenticatedUserID(c)

	if err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)

		return
	}

	var request CreateReleaseRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Validation failed",
			err.Error(),
		)

		return
	}

	data, err := ctrl.service.Create(
		c.Request.Context(),
		request,
		userID,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusCreated,
		"Release created successfully",
		gin.H{
			"total_created": len(data),
			"items":         data,
		},
	)
}

// PUT /releases/:id
func (ctrl *Controller) Update(c *gin.Context) {
	id, valid := getReleaseID(c)

	if !valid {
		return
	}

	var request UpdateReleaseRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Validation failed",
			err.Error(),
		)

		return
	}

	data, err := ctrl.service.Update(
		c.Request.Context(),
		id,
		request,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Release updated successfully",
		data,
	)
}

// DELETE /releases/:id
func (ctrl *Controller) Delete(c *gin.Context) {
	id, valid := getReleaseID(c)

	if !valid {
		return
	}

	err := ctrl.service.Delete(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Release deleted successfully",
		nil,
	)
}
