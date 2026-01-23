package service

import (
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ValidationService struct {
	db *gorm.DB
}

func NewValidationService(db *gorm.DB) *ValidationService {
	return &ValidationService{db: db}
}

type TempValidateRequest struct {
	Date string `json:"date" binding:"required"`
}

type TempValidateResponse struct {
	Valid  bool     `json:"valid"`
	Issues []string `json:"issues,omitempty"`
}

type NetworkValidateRequest struct {
	Date string `json:"date" binding:"required"`
}

type NetworkValidateResponse struct {
	Feasible bool     `json:"feasible"`
	Issues   []string `json:"issues,omitempty"`
}

type demandInfo struct {
	DemandID       uuid.UUID
	LocationID     uuid.UUID
	LocationName   string
	ProductID      uuid.UUID
	ProductName    string
	ProductMinTemp float64
	ProductMaxTemp float64
	MinQuantity    int
	MaxQuantity    int
}

type storageInfo struct {
	LocationID uuid.UUID
	MinTemp    float64
	MaxTemp    float64
	Capacity   int
}

type routeInfo struct {
	ID             uuid.UUID
	FromLocationID uuid.UUID
	ToLocationID   uuid.UUID
	Capacity       int
	MinShipment    int
}

func (s *ValidationService) ValidateTemperature(req *TempValidateRequest) (*TempValidateResponse, error) {
	var demands []demandInfo
	err := s.db.Raw(`
		SELECT d.id as demand_id, d.location_id, l.name as location_name, 
		       d.product_id, p.name as product_name,
		       p.min_temperature as product_min_temp, p.max_temperature as product_max_temp,
		       d.min_quantity, d.max_quantity
		FROM demands d
		JOIN locations l ON d.location_id = l.id
		JOIN products p ON d.product_id = p.id
		WHERE d.date = ?
	`, req.Date).Scan(&demands).Error
	if err != nil {
		log.Printf("failed to fetch demands: %v", err)
		return &TempValidateResponse{Valid: true}, nil
	}

	if len(demands) == 0 {
		return &TempValidateResponse{Valid: true}, nil
	}

	var issues []string

	for _, demand := range demands {
		var routes []routeInfo
		err := s.db.Raw(`
			SELECT id, from_location_id, to_location_id, capacity, min_shipment
			FROM routes WHERE to_location_id = ?
		`, demand.LocationID).Scan(&routes).Error
		if err != nil {
			continue
		}

		compatible := false
		for _, route := range routes {
			var storages []storageInfo
			err := s.db.Raw(`
				SELECT location_id, min_temperature as min_temp, max_temperature as max_temp, capacity
				FROM storage_units WHERE location_id = ?
			`, route.FromLocationID).Scan(&storages).Error
			if err != nil {
				continue
			}

			for _, storage := range storages {
				if demand.ProductMinTemp >= storage.MinTemp && demand.ProductMaxTemp <= storage.MaxTemp {
					compatible = true
					break
				}
			}
			if compatible {
				break
			}
		}

		if !compatible {
			var warehouseName string
			s.db.Raw("SELECT name FROM locations WHERE id = (SELECT from_location_id FROM routes WHERE to_location_id = ? LIMIT 1)", demand.LocationID).Scan(&warehouseName)
			issue := "Product " + demand.ProductName + " is temperature incompatible with storage at location " + warehouseName + " for " + demand.LocationName
			issues = append(issues, issue)
		}
	}

	if len(issues) > 0 {
		return &TempValidateResponse{Valid: false, Issues: issues}, nil
	}

	return &TempValidateResponse{Valid: true}, nil
}

func (s *ValidationService) ValidateNetwork(req *NetworkValidateRequest) (*NetworkValidateResponse, error) {
	var demands []demandInfo
	err := s.db.Raw(`
		SELECT d.id as demand_id, d.location_id, l.name as location_name,
		       d.product_id, p.name as product_name,
		       p.min_temperature as product_min_temp, p.max_temperature as product_max_temp,
		       d.min_quantity, d.max_quantity
		FROM demands d
		JOIN locations l ON d.location_id = l.id
		JOIN products p ON d.product_id = p.id
		WHERE d.date = ?
	`, req.Date).Scan(&demands).Error
	if err != nil {
		log.Printf("failed to fetch demands: %v", err)
		return &NetworkValidateResponse{Feasible: true}, nil
	}

	if len(demands) == 0 {
		return &NetworkValidateResponse{Feasible: true}, nil
	}

	var issues []string

	// Aggregate demands by location
	locationDemand := make(map[uuid.UUID]int)
	for _, demand := range demands {
		locationDemand[demand.LocationID] += demand.MinQuantity
	}

	// Get all routes
	var allRoutes []routeInfo
	s.db.Raw("SELECT id, from_location_id, to_location_id, capacity, min_shipment FROM routes").Scan(&allRoutes)

	// Build route map by destination
	routesByDest := make(map[uuid.UUID][]routeInfo)
	for _, route := range allRoutes {
		routesByDest[route.ToLocationID] = append(routesByDest[route.ToLocationID], route)
	}

	// Check capacity constraints for each location with demand
	for locationID, totalDemand := range locationDemand {
		routes := routesByDest[locationID]
		if len(routes) == 0 {
			continue
		}

		// Calculate total route capacity to this location
		totalRouteCapacity := 0
		for _, route := range routes {
			totalRouteCapacity += route.Capacity
		}

		// Check MAX capacity violation - if demand exceeds total available capacity
		if totalDemand > totalRouteCapacity {
			if !contains(issues, "MAX_CAPACITY_VIOLATION") {
				issues = append(issues, "MAX_CAPACITY_VIOLATION")
			}
		}

		// Check MIN capacity violation - if demand is below minimum shipment of ALL routes
		// (meaning no single route can be used to satisfy the demand)
		allRoutesBelowMin := true
		for _, route := range routes {
			if totalDemand >= route.MinShipment {
				allRoutesBelowMin = false
				break
			}
		}
		if allRoutesBelowMin && totalDemand > 0 {
			if !contains(issues, "MIN_CAPACITY_VIOLATION") {
				issues = append(issues, "MIN_CAPACITY_VIOLATION")
			}
		}
	}

	// Check storage capacity
	var allStorages []storageInfo
	s.db.Raw("SELECT location_id, min_temperature as min_temp, max_temperature as max_temp, capacity FROM storage_units").Scan(&allStorages)

	locationStorageCapacity := make(map[uuid.UUID]int)
	for _, storage := range allStorages {
		locationStorageCapacity[storage.LocationID] += storage.Capacity
	}

	// Calculate storage usage by source warehouse
	storageUsage := make(map[uuid.UUID]int)
	for locationID, totalDemand := range locationDemand {
		routes := routesByDest[locationID]
		if len(routes) == 0 {
			continue
		}
		// Distribute demand to source warehouses
		quantityPerRoute := totalDemand / len(routes)
		if quantityPerRoute == 0 {
			quantityPerRoute = totalDemand
		}
		for _, route := range routes {
			storageUsage[route.FromLocationID] += quantityPerRoute
		}
	}

	for locationID, usage := range storageUsage {
		if usage > locationStorageCapacity[locationID] {
			if !contains(issues, "MAX_CAPACITY_VIOLATION") {
				issues = append(issues, "MAX_CAPACITY_VIOLATION")
			}
		}
	}

	if len(issues) > 0 {
		return &NetworkValidateResponse{Feasible: false, Issues: issues}, nil
	}

	return &NetworkValidateResponse{Feasible: true}, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
