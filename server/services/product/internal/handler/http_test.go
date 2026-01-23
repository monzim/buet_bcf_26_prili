package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frostbyte/logistics/services/product/internal/domain"
	"github.com/frostbyte/logistics/services/product/internal/repository"
	"github.com/frostbyte/logistics/services/product/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter() (*gin.Engine, *gorm.DB) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.Exec(`CREATE TABLE products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		min_temperature REAL NOT NULL,
		max_temperature REAL NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	repo := repository.NewProductRepository(db)
	svc := service.NewProductService(repo, nil)
	h := NewProductHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterRoutes(r)

	return r, db
}

func TestCreateProduct_Success(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"name":           "Frozen Vaccine",
		"minTemperature": -20,
		"maxTemperature": -10,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var response domain.ProductResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Name != "Frozen Vaccine" {
		t.Errorf("Expected name 'Frozen Vaccine', got '%s'", response.Name)
	}
	if response.MinTemperature != -20 {
		t.Errorf("Expected minTemperature -20, got %f", response.MinTemperature)
	}
	if response.MaxTemperature != -10 {
		t.Errorf("Expected maxTemperature -10, got %f", response.MaxTemperature)
	}
	if response.ID == "" {
		t.Error("Expected non-empty ID")
	}
}

func TestCreateProduct_MissingName(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"minTemperature": -20,
		"maxTemperature": -10,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateProduct_InvalidTemperatureRange(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"name":           "Invalid Product",
		"minTemperature": 10,
		"maxTemperature": -10,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestGetProducts_Empty(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/products", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.ProductResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 0 {
		t.Errorf("Expected empty array, got %d items", len(response))
	}
}

func TestGetProducts_WithData(t *testing.T) {
	r, db := setupTestRouter()

	db.Create(&domain.Product{Name: "Product1", MinTemperature: -20, MaxTemperature: -10})
	db.Create(&domain.Product{Name: "Product2", MinTemperature: 2, MaxTemperature: 6})

	req, _ := http.NewRequest("GET", "/products", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.ProductResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 2 {
		t.Errorf("Expected 2 items, got %d", len(response))
	}
}

func TestGetProductByID_Success(t *testing.T) {
	r, db := setupTestRouter()

	product := &domain.Product{Name: "Test Product", MinTemperature: 0, MaxTemperature: 10}
	db.Create(product)

	req, _ := http.NewRequest("GET", "/products/"+product.ID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response domain.ProductResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Name != "Test Product" {
		t.Errorf("Expected name 'Test Product', got '%s'", response.Name)
	}
}

func TestGetProductByID_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/products/00000000-0000-0000-0000-000000000000", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestGetProductByID_InvalidID(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/products/invalid-uuid", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHealth(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
