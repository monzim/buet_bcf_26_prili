package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/frostbyte/logistics/services/validation/internal/handler"
	"github.com/frostbyte/logistics/services/validation/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupValidationTestRouter() (*gin.Engine, *gorm.DB) {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})

	db.Exec(`CREATE TABLE locations (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		city TEXT NOT NULL
	)`)
	db.Exec(`CREATE TABLE products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		min_temperature REAL NOT NULL,
		max_temperature REAL NOT NULL
	)`)
	db.Exec(`CREATE TABLE storage_units (
		id TEXT PRIMARY KEY,
		location_id TEXT NOT NULL,
		min_temperature REAL NOT NULL,
		max_temperature REAL NOT NULL,
		capacity INTEGER NOT NULL
	)`)
	db.Exec(`CREATE TABLE routes (
		id TEXT PRIMARY KEY,
		from_location_id TEXT NOT NULL,
		to_location_id TEXT NOT NULL,
		capacity INTEGER NOT NULL,
		min_shipment INTEGER NOT NULL
	)`)
	db.Exec(`CREATE TABLE demands (
		id TEXT PRIMARY KEY,
		location_id TEXT NOT NULL,
		product_id TEXT NOT NULL,
		date TEXT NOT NULL,
		min_quantity INTEGER NOT NULL,
		max_quantity INTEGER NOT NULL
	)`)

	svc := service.NewValidationService(db)
	h := handler.NewValidationHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterRoutes(r)

	return r, db
}

func TestNetworkValidate_NoDemands(t *testing.T) {
	r, _ := setupValidationTestRouter()

	body := map[string]interface{}{
		"date": "2026-01-16",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/network/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["feasible"] != true {
		t.Errorf("Expected feasible true, got %v", response["feasible"])
	}
}

func TestNetworkValidate_Feasible(t *testing.T) {
	r, db := setupValidationTestRouter()

	db.Exec(`INSERT INTO locations VALUES ('w1', 'Warehouse', 'WAREHOUSE', 'Dhaka')`)
	db.Exec(`INSERT INTO locations VALUES ('r1', 'Retailer', 'RETAILER', 'Dhaka')`)
	db.Exec(`INSERT INTO products VALUES ('p1', 'Milk', 2, 6)`)
	db.Exec(`INSERT INTO storage_units VALUES ('s1', 'w1', 0, 10, 500)`)
	db.Exec(`INSERT INTO routes VALUES ('rt1', 'w1', 'r1', 250, 40)`)
	db.Exec(`INSERT INTO demands VALUES ('d1', 'r1', 'p1', '2026-01-16', 70, 100)`)

	body := map[string]interface{}{
		"date": "2026-01-16",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/network/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["feasible"] != true {
		t.Errorf("Expected feasible true, got %v", response["feasible"])
	}
}

func TestNetworkValidate_MaxCapacityViolation(t *testing.T) {
	r, db := setupValidationTestRouter()

	db.Exec(`INSERT INTO locations VALUES ('w1', 'Warehouse', 'WAREHOUSE', 'Dhaka')`)
	db.Exec(`INSERT INTO locations VALUES ('r1', 'Retailer', 'RETAILER', 'Dhaka')`)
	db.Exec(`INSERT INTO products VALUES ('p1', 'Milk', 2, 6)`)
	db.Exec(`INSERT INTO storage_units VALUES ('s1', 'w1', 0, 10, 100)`)
	db.Exec(`INSERT INTO routes VALUES ('rt1', 'w1', 'r1', 50, 10)`)
	db.Exec(`INSERT INTO demands VALUES ('d1', 'r1', 'p1', '2026-01-17', 420, 460)`)

	body := map[string]interface{}{
		"date": "2026-01-17",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/network/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["feasible"] != false {
		t.Errorf("Expected feasible false, got %v", response["feasible"])
	}

	issues, ok := response["issues"].([]interface{})
	if !ok || len(issues) == 0 {
		t.Error("Expected issues array with MAX_CAPACITY_VIOLATION")
	} else {
		found := false
		for _, issue := range issues {
			if issue == "MAX_CAPACITY_VIOLATION" {
				found = true
				break
			}
		}
		if !found {
			t.Error("Expected MAX_CAPACITY_VIOLATION in issues")
		}
	}
}

func TestNetworkValidate_MinCapacityViolation(t *testing.T) {
	r, db := setupValidationTestRouter()

	db.Exec(`INSERT INTO locations VALUES ('w1', 'Warehouse', 'WAREHOUSE', 'Dhaka')`)
	db.Exec(`INSERT INTO locations VALUES ('h1', 'Hospital', 'HOSPITAL', 'Dhaka')`)
	db.Exec(`INSERT INTO products VALUES ('p1', 'Vaccine', -20, -10)`)
	db.Exec(`INSERT INTO storage_units VALUES ('s1', 'w1', -25, -5, 500)`)
	db.Exec(`INSERT INTO routes VALUES ('rt1', 'w1', 'h1', 80, 25)`)
	db.Exec(`INSERT INTO demands VALUES ('d1', 'h1', 'p1', '2026-01-19', 5, 10)`)

	body := map[string]interface{}{
		"date": "2026-01-19",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/network/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["feasible"] != false {
		t.Errorf("Expected feasible false, got %v", response["feasible"])
	}

	issues, ok := response["issues"].([]interface{})
	if !ok || len(issues) == 0 {
		t.Error("Expected issues array with MIN_CAPACITY_VIOLATION")
	} else {
		found := false
		for _, issue := range issues {
			if issue == "MIN_CAPACITY_VIOLATION" {
				found = true
				break
			}
		}
		if !found {
			t.Error("Expected MIN_CAPACITY_VIOLATION in issues")
		}
	}
}

func TestNetworkValidate_MissingDate(t *testing.T) {
	r, _ := setupValidationTestRouter()

	body := map[string]interface{}{}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/network/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestTempValidate_Valid(t *testing.T) {
	r, db := setupValidationTestRouter()

	db.Exec(`INSERT INTO locations VALUES ('w1', 'Warehouse', 'WAREHOUSE', 'Dhaka')`)
	db.Exec(`INSERT INTO locations VALUES ('r1', 'Retailer', 'RETAILER', 'Dhaka')`)
	db.Exec(`INSERT INTO products VALUES ('p1', 'Milk', 2, 6)`)
	db.Exec(`INSERT INTO storage_units VALUES ('s1', 'w1', 0, 10, 300)`)
	db.Exec(`INSERT INTO routes VALUES ('rt1', 'w1', 'r1', 250, 40)`)
	db.Exec(`INSERT INTO demands VALUES ('d1', 'r1', 'p1', '2026-01-14', 60, 120)`)

	body := map[string]interface{}{
		"date": "2026-01-14",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/temps/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["valid"] != true {
		t.Errorf("Expected valid true, got %v", response["valid"])
	}
}

func TestTempValidate_Invalid(t *testing.T) {
	r, db := setupValidationTestRouter()

	db.Exec(`INSERT INTO locations VALUES ('w1', 'Warehouse', 'WAREHOUSE', 'Dhaka')`)
	db.Exec(`INSERT INTO locations VALUES ('r1', 'Retailer', 'RETAILER', 'Dhaka')`)
	db.Exec(`INSERT INTO products VALUES ('p1', 'Frozen Meat', -20, -5)`)
	db.Exec(`INSERT INTO storage_units VALUES ('s1', 'w1', 1, 8, 250)`)
	db.Exec(`INSERT INTO routes VALUES ('rt1', 'w1', 'r1', 120, 30)`)
	db.Exec(`INSERT INTO demands VALUES ('d1', 'r1', 'p1', '2026-01-15', 30, 60)`)

	body := map[string]interface{}{
		"date": "2026-01-15",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/temps/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["valid"] != false {
		t.Errorf("Expected valid false, got %v", response["valid"])
	}
}
