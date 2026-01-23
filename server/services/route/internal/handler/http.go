package handler

import (
	"net/http"

	"github.com/frostbyte/logistics/services/route/internal/domain"
	"github.com/frostbyte/logistics/services/route/internal/service"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/gin-gonic/gin"
)

type RouteHandler struct {
	svc *service.RouteService
}

func NewRouteHandler(svc *service.RouteService) *RouteHandler {
	return &RouteHandler{svc: svc}
}

func (h *RouteHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/routes", h.Create)
	r.GET("/routes", h.GetAll)
	r.GET("/routes/:id", h.GetByID)
	r.GET("/health", h.Health)
	r.HEAD("/health", h.Health)
}

func (h *RouteHandler) Create(c *gin.Context) {
	var req domain.CreateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	route, err := h.svc.Create(&req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, domain.ToRouteResponse(route))
}

func (h *RouteHandler) GetAll(c *gin.Context) {
	routes, err := h.svc.GetAll()
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToRouteResponses(routes))
}

func (h *RouteHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	route, err := h.svc.GetByID(id)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToRouteResponse(route))
}

func (h *RouteHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "route"})
}
