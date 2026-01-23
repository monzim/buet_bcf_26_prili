package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frostbyte/logistics/services/route/internal/domain"
	"github.com/frostbyte/logistics/services/route/internal/repository"
	"github.com/frostbyte/logistics/services/route/internal/service"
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

	db.Exec(`CREATE TABLE routes (
		id TEXT PRIMARY KEY,
		from_location_id TEXT NOT NULL,
		to_location_id TEXT NOT NULL,
		capacity INTEGER NOT NULL,
		min_shipment INTEGER NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	repo := repository.NewRouteRepository(db)
	svc := service.NewRouteService(repo, db, nil)
	h := NewRouteHandler(svc)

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

func TestCreateRoute_Success(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"fromLocationId": warehouseID,
		"toLocationId":   retailerID,
		"capacity":       250,
		"minShipment":    40,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	var response domain.RouteResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.FromLocationID != warehouseID {
		t.Errorf("Expected fromLocationId '%s', got '%s'", warehouseID, response.FromLocationID)
	}
	if response.ToLocationID != retailerID {
		t.Errorf("Expected toLocationId '%s', got '%s'", retailerID, response.ToLocationID)
	}
	if response.Capacity != 250 {
		t.Errorf("Expected capacity 250, got %d", response.Capacity)
	}
	if response.MinShipment != 40 {
		t.Errorf("Expected minShipment 40, got %d", response.MinShipment)
	}
	if response.ID == "" {
		t.Error("Expected non-empty ID")
	}
}

func TestCreateRoute_InvalidFromLocationId(t *testing.T) {
	r, db := setupTestRouter()
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"fromLocationId": "invalid-uuid",
		"toLocationId":   retailerID,
		"capacity":       250,
		"minShipment":    40,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateRoute_InvalidToLocationId(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")

	body := map[string]interface{}{
		"fromLocationId": warehouseID,
		"toLocationId":   "invalid-uuid",
		"capacity":       250,
		"minShipment":    40,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateRoute_FromLocationNotFound(t *testing.T) {
	r, db := setupTestRouter()
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"fromLocationId": uuid.New().String(),
		"toLocationId":   retailerID,
		"capacity":       250,
		"minShipment":    40,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestCreateRoute_ToLocationNotFound(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")

	body := map[string]interface{}{
		"fromLocationId": warehouseID,
		"toLocationId":   uuid.New().String(),
		"capacity":       250,
		"minShipment":    40,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestCreateRoute_InvalidCapacity(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"fromLocationId": warehouseID,
		"toLocationId":   retailerID,
		"capacity":       0,
		"minShipment":    40,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateRoute_InvalidMinShipment(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"fromLocationId": warehouseID,
		"toLocationId":   retailerID,
		"capacity":       250,
		"minShipment":    0,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateRoute_MinShipmentGreaterThanCapacity(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	body := map[string]interface{}{
		"fromLocationId": warehouseID,
		"toLocationId":   retailerID,
		"capacity":       100,
		"minShipment":    200,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/routes", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestGetRoutes_Empty(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/routes", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.RouteResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 0 {
		t.Errorf("Expected empty array, got %d items", len(response))
	}
}

func TestGetRoutes_WithData(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	fromUUID, _ := uuid.Parse(warehouseID)
	toUUID, _ := uuid.Parse(retailerID)
	db.Create(&domain.Route{FromLocationID: fromUUID, ToLocationID: toUUID, Capacity: 250, MinShipment: 40})
	db.Create(&domain.Route{FromLocationID: fromUUID, ToLocationID: toUUID, Capacity: 150, MinShipment: 20})

	req, _ := http.NewRequest("GET", "/routes", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.RouteResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 2 {
		t.Errorf("Expected 2 items, got %d", len(response))
	}
}

func TestGetRouteByID_Success(t *testing.T) {
	r, db := setupTestRouter()
	warehouseID := createTestLocation(db, "Test Warehouse", "WAREHOUSE")
	retailerID := createTestLocation(db, "Test Retailer", "RETAILER")

	fromUUID, _ := uuid.Parse(warehouseID)
	toUUID, _ := uuid.Parse(retailerID)
	route := &domain.Route{FromLocationID: fromUUID, ToLocationID: toUUID, Capacity: 250, MinShipment: 40}
	db.Create(route)

	req, _ := http.NewRequest("GET", "/routes/"+route.ID.String(), nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response domain.RouteResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Capacity != 250 {
		t.Errorf("Expected capacity 250, got %d", response.Capacity)
	}
}

func TestGetRouteByID_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/routes/00000000-0000-0000-0000-000000000000", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestGetRouteByID_InvalidID(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/routes/invalid-uuid", nil)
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
