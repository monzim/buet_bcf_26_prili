package handler

import (
	"net/http"

	"github.com/frostbyte/logistics/services/storage/internal/domain"
	"github.com/frostbyte/logistics/services/storage/internal/service"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/gin-gonic/gin"
)

type StorageHandler struct {
	svc *service.StorageService
}

func NewStorageHandler(svc *service.StorageService) *StorageHandler {
	return &StorageHandler{svc: svc}
}

func (h *StorageHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/storage-units", h.Create)
	r.GET("/storage-units", h.GetAll)
	r.GET("/storage-units/:id", h.GetByID)
	r.GET("/health", h.Health)
	r.HEAD("/health", h.Health)
}

func (h *StorageHandler) Create(c *gin.Context) {
	var req domain.CreateStorageUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	unit, err := h.svc.Create(&req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, domain.ToStorageUnitResponse(unit))
}

func (h *StorageHandler) GetAll(c *gin.Context) {
	units, err := h.svc.GetAll()
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToStorageUnitResponses(units))
}

func (h *StorageHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	unit, err := h.svc.GetByID(id)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToStorageUnitResponse(unit))
}

func (h *StorageHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "storage"})
}
