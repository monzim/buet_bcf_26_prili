package handler

import (
	"net/http"

	"github.com/frostbyte/logistics/services/validation/internal/service"
	"github.com/gin-gonic/gin"
)

type ValidationHandler struct {
	svc *service.ValidationService
}

func NewValidationHandler(svc *service.ValidationService) *ValidationHandler {
	return &ValidationHandler{svc: svc}
}

func (h *ValidationHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/temps/validate", h.ValidateTemperature)
	r.POST("/network/validate", h.ValidateNetwork)
	r.GET("/health", h.Health)
	r.HEAD("/health", h.Health)
}

func (h *ValidationHandler) ValidateTemperature(c *gin.Context) {
	var req service.TempValidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := h.svc.ValidateTemperature(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "validation failed"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *ValidationHandler) ValidateNetwork(c *gin.Context) {
	var req service.NetworkValidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := h.svc.ValidateNetwork(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "validation failed"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *ValidationHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "validation"})
}
