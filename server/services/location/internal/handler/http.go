package handler

import (
	"net/http"

	"github.com/frostbyte/logistics/services/location/internal/domain"
	"github.com/frostbyte/logistics/services/location/internal/service"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/gin-gonic/gin"
)

type LocationHandler struct {
	svc *service.LocationService
}

func NewLocationHandler(svc *service.LocationService) *LocationHandler {
	return &LocationHandler{svc: svc}
}

func (h *LocationHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/locations", h.Create)
	r.GET("/locations", h.GetAll)
	r.GET("/locations/:id", h.GetByID)
	r.GET("/health", h.Health)
	r.HEAD("/health", h.Health)
}

func (h *LocationHandler) Create(c *gin.Context) {
	var req domain.CreateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	location, err := h.svc.Create(&req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, domain.ToLocationResponse(location))
}

func (h *LocationHandler) GetAll(c *gin.Context) {
	locations, err := h.svc.GetAll()
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToLocationResponses(locations))
}

func (h *LocationHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	location, err := h.svc.GetByID(id)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToLocationResponse(location))
}

func (h *LocationHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "location"})
}
