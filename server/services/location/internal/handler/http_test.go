package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frostbyte/logistics/services/location/internal/domain"
	"github.com/frostbyte/logistics/services/location/internal/repository"
	"github.com/frostbyte/logistics/services/location/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter() (*gin.Engine, *gorm.DB) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	// Create SQLite-compatible table manually
	db.Exec(`CREATE TABLE locations (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		city TEXT NOT NULL,
		created_at DATETIME,
		updated_at DATETIME
	)`)

	repo := repository.NewLocationRepository(db)
	svc := service.NewLocationService(repo, nil)
	h := NewLocationHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterRoutes(r)

	return r, db
}

func TestCreateLocation_Success(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"name": "Test Warehouse",
		"type": "WAREHOUSE",
		"city": "Dhaka",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/locations", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var response domain.LocationResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Name != "Test Warehouse" {
		t.Errorf("Expected name 'Test Warehouse', got '%s'", response.Name)
	}
	if response.Type != "WAREHOUSE" {
		t.Errorf("Expected type 'WAREHOUSE', got '%s'", response.Type)
	}
	if response.City != "Dhaka" {
		t.Errorf("Expected city 'Dhaka', got '%s'", response.City)
	}
	if response.ID == "" {
		t.Error("Expected non-empty ID")
	}
}

func TestCreateLocation_InvalidType(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"name": "Test Location",
		"type": "INVALID_TYPE",
		"city": "Dhaka",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/locations", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateLocation_MissingName(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"type": "WAREHOUSE",
		"city": "Dhaka",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/locations", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateLocation_MissingCity(t *testing.T) {
	r, _ := setupTestRouter()

	body := map[string]interface{}{
		"name": "Test Location",
		"type": "WAREHOUSE",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/locations", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateLocation_AllValidTypes(t *testing.T) {
	validTypes := []string{"PRODUCER", "WAREHOUSE", "RETAILER", "HOSPITAL"}

	for _, locType := range validTypes {
		r, _ := setupTestRouter()

		body := map[string]interface{}{
			"name": "Test " + locType,
			"type": locType,
			"city": "Dhaka",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/locations", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201 for type %s, got %d", locType, w.Code)
		}
	}
}

func TestGetLocations_Empty(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/locations", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.LocationResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 0 {
		t.Errorf("Expected empty array, got %d items", len(response))
	}
}

func TestGetLocations_WithData(t *testing.T) {
	r, db := setupTestRouter()

	db.Create(&domain.Location{Name: "Loc1", Type: "WAREHOUSE", City: "Dhaka"})
	db.Create(&domain.Location{Name: "Loc2", Type: "RETAILER", City: "Chittagong"})

	req, _ := http.NewRequest("GET", "/locations", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response []domain.LocationResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if len(response) != 2 {
		t.Errorf("Expected 2 items, got %d", len(response))
	}
}
