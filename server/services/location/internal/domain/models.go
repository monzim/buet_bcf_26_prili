package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LocationType string

const (
	LocationTypeProducer  LocationType = "PRODUCER"
	LocationTypeWarehouse LocationType = "WAREHOUSE"
	LocationTypeRetailer  LocationType = "RETAILER"
	LocationTypeHospital  LocationType = "HOSPITAL"
)

func (lt LocationType) IsValid() bool {
	switch lt {
	case LocationTypeProducer, LocationTypeWarehouse, LocationTypeRetailer, LocationTypeHospital:
		return true
	}
	return false
}

type Location struct {
	ID        uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string       `gorm:"type:varchar(255);not null" json:"name"`
	Type      LocationType `gorm:"type:varchar(50);not null" json:"type"`
	City      string       `gorm:"type:varchar(255);not null" json:"city"`
	CreatedAt time.Time    `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
	UpdatedAt time.Time    `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
}

func (l *Location) BeforeCreate(tx *gorm.DB) error {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	return nil
}

type CreateLocationRequest struct {
	Name string `json:"name" binding:"required"`
	Type string `json:"type" binding:"required"`
	City string `json:"city" binding:"required"`
}

type LocationResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	City string `json:"city"`
}

func ToLocationResponse(l *Location) *LocationResponse {
	return &LocationResponse{
		ID:   l.ID.String(),
		Name: l.Name,
		Type: string(l.Type),
		City: l.City,
	}
}

func ToLocationResponses(locations []Location) []LocationResponse {
	result := make([]LocationResponse, len(locations))
	for i, l := range locations {
		result[i] = *ToLocationResponse(&l)
	}
	return result
}
