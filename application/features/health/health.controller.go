package health

import (
	"net/http"

	"fms-workspace-api/application/helpers"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (h *Controller) Check(c *gin.Context) {
	data := h.service.Check()

	helpers.SuccessResponse(
		c,
		http.StatusOK,
		"Application is running",
		data,
	)
}
