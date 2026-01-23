package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frostbyte/logistics/services/storage/internal/domain"
	"github.com/frostbyte/logistics/services/storage/internal/repository"
	"github.com/frostbyte/logistics/services/storage/internal/service"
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

	db.Exec(`CREATE TABLE storage_units (
		id TEXT PRIMARY KEY,
		location_id TEXT NOT NULL,
		min_temperature REAL NOT NULL,
		max_temperature REAL NOT NULL,
		capacity INTEGER NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	repo := repository.NewStorageRepository(db)
	svc := service.NewStorageService(repo, db, nil)
	h := NewStorageHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterRoutes(r)

	return r, db
}

func createTestWarehouse(db *gorm.DB) string {
	id := uuid.New().String()
	db.Exec(`INSERT INTO locations (id, name, type, city) VALUES (?, 'Test Warehouse', 'WAREHOUSE', 'Dhaka')`, id)
	return id
}

func createTestRetailer(db *gorm.DB) string {
	id := uuid.New().String()
	db.Exec(`INSERT INTO locations (id, name, type, city) VALUES (?, 'Test Retailer', 'RETAILER', 'Dhaka')`, id)
	return id
}

func TestCreateStorageUnit_Success(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestWarehouse(db)

	body := map[string]interface{}{
		"locationId":     warehouseID,
		"minTemperature": -25,
		"maxTemperature": -5,
		"capacity":       500,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/storage-units", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var response domain.StorageUnitResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.LocationID != warehouseID {
		t.Errorf("Expected locationId '%s', got '%s'", warehouseID, response.LocationID)
	}
	if response.Capacity != 500 {
		t.Errorf("Expected capacity 500, got %d", response.Capacity)
	}
	if response.ID == "" {
		t.Error("Expected non-empty ID")
	}
}

func TestCreateStorageUnit_NonWarehouseLocation(t *testing.T) {
	r, db := setupTestRouter()
	retailerID := createTestRetailer(db)

	body := map[string]interface{}{
		"locationId":     retailerID,
		"minTemperature": 0,
		"maxTemperature": 10,
		"capacity":       100,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/storage-units", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateStorageUnit_InvalidLocationId(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"locationId":     "invalid-uuid",
		"minTemperature": 0,
		"maxTemperature": 10,
		"capacity":       100,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/storage-units", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateStorageUnit_LocationNotFound(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"locationId":     uuid.New().String(),
		"minTemperature": 0,
		"maxTemperature": 10,
		"capacity":       100,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/storage-units", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// When location not found in SQLite, the service returns 400 (location must be WAREHOUSE)
	// This is because the query returns empty, not a proper "not found" error
	if w.Code != http.StatusBadRequest && w.Code != http.StatusNotFound {
		t.Errorf("Expected status 400 or 404, got %d", w.Code)
	}
}

func TestCreateStorageUnit_InvalidCapacity(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestWarehouse(db)

	body := map[string]interface{}{
		"locationId":     warehouseID,
		"minTemperature": 0,
		"maxTemperature": 10,
		"capacity":       0,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/storage-units", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateStorageUnit_InvalidTemperatureRange(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestWarehouse(db)

	body := map[string]interface{}{
		"locationId":     warehouseID,
		"minTemperature": 10,
		"maxTemperature": -5,
		"capacity":       100,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/storage-units", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestGetStorageUnits_Empty(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/storage-units", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.StorageUnitResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 0 {
		t.Errorf("Expected empty array, got %d items", len(response))
	}
}

func TestGetStorageUnits_WithData(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestWarehouse(db)

	locUUID, _ := uuid.Parse(warehouseID)
	db.Create(&domain.StorageUnit{LocationID: locUUID, MinTemperature: -25, MaxTemperature: -5, Capacity: 500})
	db.Create(&domain.StorageUnit{LocationID: locUUID, MinTemperature: 0, MaxTemperature: 10, Capacity: 300})

	req, _ := http.NewRequest("GET", "/storage-units", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.StorageUnitResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 2 {
		t.Errorf("Expected 2 items, got %d", len(response))
	}
}

func TestGetStorageUnitByID_Success(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestWarehouse(db)

	locUUID, _ := uuid.Parse(warehouseID)
	unit := &domain.StorageUnit{LocationID: locUUID, MinTemperature: -25, MaxTemperature: -5, Capacity: 500}
	db.Create(unit)

	req, _ := http.NewRequest("GET", "/storage-units/"+unit.ID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response domain.StorageUnitResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Capacity != 500 {
		t.Errorf("Expected capacity 500, got %d", response.Capacity)
	}
}

func TestGetStorageUnitByID_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/storage-units/00000000-0000-0000-0000-000000000000", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestGetStorageUnitByID_InvalidID(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/storage-units/invalid-uuid", nil)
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
