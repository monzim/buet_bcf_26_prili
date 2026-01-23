package handler

import (
	"net/http"

	"github.com/frostbyte/logistics/services/product/internal/domain"
	"github.com/frostbyte/logistics/services/product/internal/service"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/products", h.Create)
	r.GET("/products", h.GetAll)
	r.GET("/products/:id", h.GetByID)
	r.GET("/health", h.Health)
	r.HEAD("/health", h.Health)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req domain.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	product, err := h.svc.Create(&req)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, domain.ToProductResponse(product))
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	products, err := h.svc.GetAll()
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToProductResponses(products))
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	product, err := h.svc.GetByID(id)
	if err != nil {
		errors.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, domain.ToProductResponse(product))
}

func (h *ProductHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "product"})
}
