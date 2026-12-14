package feature_historical

import (
	"errors"
	"log"
	"net/http"
	"strconv"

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

	case errors.Is(err, ErrInvalidInput):
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
			nil,
		)

	case errors.Is(err, ErrVersionConflict):
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"message": "Documentation has been updated. Please reload the latest version.",
			"code":    "VERSION_CONFLICT",
		})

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

		log.Printf(
			"Feature Historical API error: %v",
			err,
		)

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

func getFeatureHistoricalID(
	c *gin.Context,
) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))

	if err != nil || id == uuid.Nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid feature historical ID",
			nil,
		)

		return uuid.Nil, false
	}

	return id, true
}

// GET /feature-historicals
func (ctrl *Controller) FindAll(c *gin.Context) {
	var request FindAllRequest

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
		"Feature historical retrieved successfully",
		data,
	)
}

// GET /feature-historicals/:id
func (ctrl *Controller) FindByID(c *gin.Context) {
	id, valid := getFeatureHistoricalID(c)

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
		"Feature historical detail retrieved successfully",
		data,
	)
}

// POST /feature-historicals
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

	var request CreateFeatureHistoricalRequest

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
		"Feature historical created successfully",
		data,
	)
}

// PATCH /feature-historicals/:id
func (ctrl *Controller) Update(c *gin.Context) {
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

	id, valid := getFeatureHistoricalID(c)

	if !valid {
		return
	}

	var request UpdateFeatureHistoricalRequest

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
		userID,
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Feature historical updated successfully",
		data,
	)
}

// GET /feature-historicals/:id/revisions
func (ctrl *Controller) FindRevisions(c *gin.Context) {
	id, valid := getFeatureHistoricalID(c)

	if !valid {
		return
	}

	data, err := ctrl.service.FindRevisions(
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
		"Feature revision history retrieved successfully",
		data,
	)
}

// GET /feature-historicals/:id/revisions/:version
func (ctrl *Controller) FindRevisionByVersion(c *gin.Context) {
	id, valid := getFeatureHistoricalID(c)

	if !valid {
		return
	}

	version, err := strconv.ParseUint(
		c.Param("version"),
		10,
		strconv.IntSize,
	)

	if err != nil || version == 0 {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid revision version",
			nil,
		)

		return
	}

	data, err := ctrl.service.FindRevisionByVersion(
		c.Request.Context(),
		id,
		uint(version),
	)

	if err != nil {
		handleError(c, err)
		return
	}

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Feature revision retrieved successfully",
		data,
	)
}

// POST /feature-historicals/:id/revisions
func (ctrl *Controller) CreateRevision(c *gin.Context) {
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

	id, valid := getFeatureHistoricalID(c)

	if !valid {
		return
	}

	var request CreateRevisionRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Validation failed",
			err.Error(),
		)

		return
	}

	data, err := ctrl.service.CreateRevision(
		c.Request.Context(),
		id,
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
		"Feature revision created successfully",
		data,
	)
}