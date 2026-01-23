package handler

import (
	"net/http"

	"github.com/frostbyte/logistics/services/demand/internal/domain"
	"github.com/frostbyte/logistics/services/demand/internal/service"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/gin-gonic/gin"
)

type DemandHandler struct {
	svc *service.DemandService
}

func NewDemandHandler(svc *service.DemandService) *DemandHandler {
	return &DemandHandler{svc: svc}
}

func (h *DemandHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/demands", h.Create)
	r.GET("/demands", h.GetAll)
	r.GET("/demands/:id", h.GetByID)
	r.GET("/health", h.Health)
	r.HEAD("/health", h.Health)
}

func (h *DemandHandler) Create(c *gin.Context) {
	var req domain.CreateDemandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	demand, err := h.svc.Create(&req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, domain.ToDemandResponse(demand))
}

func (h *DemandHandler) GetAll(c *gin.Context) {
	demands, err := h.svc.GetAll()
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToDemandResponses(demands))
}

func (h *DemandHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	demand, err := h.svc.GetByID(id)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToDemandResponse(demand))
}

func (h *DemandHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "demand"})
}
