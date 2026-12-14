package weekly_storage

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

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		helpers.ErrorResponse(
			c,
			http.StatusNotFound,
			"Weekly storage not found",
			nil,
		)

	case errors.Is(err, ErrDuplicateWeek),
		errors.Is(err, gorm.ErrDuplicatedKey):
		helpers.ErrorResponse(
			c,
			http.StatusConflict,
			"Weekly storage already exists",
			nil,
		)

	case errors.Is(err, ErrInvalidRequest),
		errors.Is(err, ErrDuplicateStorage),
		errors.Is(err, ErrWeekChanged):
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
			nil,
		)

	default:
		var pgError *pgconn.PgError

		if errors.As(err, &pgError) && pgError.Code == "23505" {
			helpers.ErrorResponse(
				c,
				http.StatusConflict,
				"Duplicate weekly storage data",
				nil,
			)

			return
		}

		log.Printf("Weekly Storage API error: %v", err)

		helpers.ErrorResponse(
			c,
			http.StatusInternalServerError,
			"Internal server error",
			nil,
		)
	}
}

func getStorageID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))

	if err != nil || id == uuid.Nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid weekly storage ID",
			nil,
		)

		return uuid.Nil, false
	}

	return id, true
}

func getAuthenticatedUserID(c *gin.Context) (uuid.UUID, error) {
	value, exists := c.Get("user_id")

	if !exists {
		return uuid.Nil, errors.New("unauthenticated")
	}

	switch id := value.(type) {
	case uuid.UUID:
		if id == uuid.Nil {
			return uuid.Nil, errors.New("invalid user ID")
		}

		return id, nil

	case string:
		parsedID, err := uuid.Parse(id)

		if err != nil || parsedID == uuid.Nil {
			return uuid.Nil, errors.New("invalid user ID")
		}

		return parsedID, nil

	default:
		return uuid.Nil, errors.New("invalid user ID")
	}
}

// GET /weekly-storages
func (ctrl *Controller) FindAll(c *gin.Context) {
	var request WeeklyStorageQuery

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
		"Weekly storage retrieved successfully",
		data,
	)
}

// GET /weekly-storages/:id
func (ctrl *Controller) FindByID(c *gin.Context) {
	id, valid := getStorageID(c)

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
		"Weekly storage detail retrieved successfully",
		data,
	)
}

// GET /weekly-storages/latest
func (ctrl *Controller) FindLatest(c *gin.Context) {
	data, err := ctrl.service.FindLatest(
		c.Request.Context(),
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Latest weekly storage retrieved successfully",
		data,
	)
}

// POST /weekly-storages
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

	var request CreateWeeklyStorageRequest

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
		"Weekly storage created successfully",
		data,
	)
}

// PUT /weekly-storages/:id
func (ctrl *Controller) Update(c *gin.Context) {
	id, valid := getStorageID(c)

	if !valid {
		return
	}

	var request UpdateWeeklyStorageRequest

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
		"Weekly storage updated successfully",
		data,
	)
}

// DELETE /weekly-storages/:id
func (ctrl *Controller) Delete(c *gin.Context) {
	id, valid := getStorageID(c)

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
		"Weekly storage deleted successfully",
		nil,
	)
}

// GET /weekly-storages/trends
func (ctrl *Controller) FindTrends(c *gin.Context) {
	var request StorageTrendQuery

	if err := c.ShouldBindQuery(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid query parameters",
			err.Error(),
		)

		return
	}

	data, err := ctrl.service.FindTrends(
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
		"Storage trends retrieved successfully",
		data,
	)
}
