package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frostbyte/logistics/services/demand/internal/domain"
	"github.com/frostbyte/logistics/services/demand/internal/repository"
	"github.com/frostbyte/logistics/services/demand/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter() (*gin.Engine, *gorm.DB) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})

	db.Exec(`CREATE TABLE locations (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		city TEXT NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	db.Exec(`CREATE TABLE products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		min_temperature REAL NOT NULL,
		max_temperature REAL NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	db.Exec(`CREATE TABLE demands (
		id TEXT PRIMARY KEY,
		location_id TEXT NOT NULL,
		product_id TEXT NOT NULL,
		date TEXT NOT NULL,
		min_quantity INTEGER NOT NULL,
		max_quantity INTEGER NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	repo := repository.NewDemandRepository(db)
	svc := service.NewDemandService(repo, db, nil)
	h := NewDemandHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterRoutes(r)

	return r, db
}

func createTestLocation(db *gorm.DB, name, locType string) string {
	id := uuid.New().String()
	db.Exec(`INSERT INTO locations (id, name, type, city) VALUES (?, ?, ?, 'Dhaka')`, id, name, locType)
	return id
}

func createTestProduct(db *gorm.DB, name string, minTemp, maxTemp float64) string {
	id := uuid.New().String()
	db.Exec(`INSERT INTO products (id, name, min_temperature, max_temperature) VALUES (?, ?, ?, ?)`, id, name, minTemp, maxTemp)
	return id
}

func TestCreateDemand_Success(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   productID,
		"date":        "2026-01-14",
		"minQuantity": 60,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var response domain.DemandResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.LocationID != locationID {
		t.Errorf("Expected locationId '%s', got '%s'", locationID, response.LocationID)
	}
	if response.ProductID != productID {
		t.Errorf("Expected productId '%s', got '%s'", productID, response.ProductID)
	}
	if response.Date != "2026-01-14" {
		t.Errorf("Expected date '2026-01-14', got '%s'", response.Date)
	}
	if response.MinQuantity != 60 {
		t.Errorf("Expected minQuantity 60, got %d", response.MinQuantity)
	}
	if response.MaxQuantity != 120 {
		t.Errorf("Expected maxQuantity 120, got %d", response.MaxQuantity)
	}
	if response.ID == "" {
		t.Error("Expected non-empty ID")
	}
}

func TestCreateDemand_InvalidLocationId(t *testing.T) {
	r, db := setupTestRouter()
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  "invalid-uuid",
		"productId":   productID,
		"date":        "2026-01-14",
		"minQuantity": 60,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateDemand_InvalidProductId(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   "invalid-uuid",
		"date":        "2026-01-14",
		"minQuantity": 60,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateDemand_LocationNotFound(t *testing.T) {
	r, db := setupTestRouter()
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  uuid.New().String(),
		"productId":   productID,
		"date":        "2026-01-14",
		"minQuantity": 60,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestCreateDemand_ProductNotFound(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   uuid.New().String(),
		"date":        "2026-01-14",
		"minQuantity": 60,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestCreateDemand_InvalidDateFormat(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   productID,
		"date":        "14-01-2026",
		"minQuantity": 60,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateDemand_InvalidMinQuantity(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   productID,
		"date":        "2026-01-14",
		"minQuantity": 0,
		"maxQuantity": 120,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateDemand_InvalidMaxQuantity(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   productID,
		"date":        "2026-01-14",
		"minQuantity": 60,
		"maxQuantity": 0,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateDemand_MinGreaterThanMax(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	body := map[string]interface{}{
		"locationId":  locationID,
		"productId":   productID,
		"date":        "2026-01-14",
		"minQuantity": 200,
		"maxQuantity": 100,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/demands", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestGetDemands_Empty(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/demands", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.DemandResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 0 {
		t.Errorf("Expected empty array, got %d items", len(response))
	}
}

func TestGetDemands_WithData(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	locUUID, _ := uuid.Parse(locationID)
	prodUUID, _ := uuid.Parse(productID)
	db.Create(&domain.Demand{LocationID: locUUID, ProductID: prodUUID, Date: "2026-01-14", MinQuantity: 60, MaxQuantity: 120})
	db.Create(&domain.Demand{LocationID: locUUID, ProductID: prodUUID, Date: "2026-01-15", MinQuantity: 70, MaxQuantity: 100})

	req, _ := http.NewRequest("GET", "/demands", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.DemandResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 2 {
		t.Errorf("Expected 2 items, got %d", len(response))
	}
}

func TestGetDemandByID_Success(t *testing.T) {
	r, db := setupTestRouter()
	locationID := createTestLocation(db, "Test Retailer", "RETAILER")
	productID := createTestProduct(db, "Fresh Milk", 2, 6)

	locUUID, _ := uuid.Parse(locationID)
	prodUUID, _ := uuid.Parse(productID)
	demand := &domain.Demand{LocationID: locUUID, ProductID: prodUUID, Date: "2026-01-14", MinQuantity: 60, MaxQuantity: 120}
	db.Create(demand)

	req, _ := http.NewRequest("GET", "/demands/"+demand.ID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response domain.DemandResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Date != "2026-01-14" {
		t.Errorf("Expected date '2026-01-14', got '%s'", response.Date)
	}
}

func TestGetDemandByID_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/demands/00000000-0000-0000-0000-000000000000", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestGetDemandByID_InvalidID(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/demands/invalid-uuid", nil)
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
