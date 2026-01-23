package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StorageUnit struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LocationID     uuid.UUID `gorm:"type:uuid;not null" json:"locationId"`
	MinTemperature float64   `gorm:"type:decimal(5,2);not null" json:"minTemperature"`
	MaxTemperature float64   `gorm:"type:decimal(5,2);not null" json:"maxTemperature"`
	Capacity       int       `gorm:"not null" json:"capacity"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
	UpdatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
}

func (s *StorageUnit) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

type CreateStorageUnitRequest struct {
	LocationID     string  `json:"locationId" binding:"required"`
	MinTemperature float64 `json:"minTemperature"`
	MaxTemperature float64 `json:"maxTemperature"`
	Capacity       int     `json:"capacity" binding:"required"`
}

type StorageUnitResponse struct {
	ID             string  `json:"id"`
	LocationID     string  `json:"locationId"`
	MinTemperature float64 `json:"minTemperature"`
	MaxTemperature float64 `json:"maxTemperature"`
	Capacity       int     `json:"capacity"`
}

func ToStorageUnitResponse(s *StorageUnit) *StorageUnitResponse {
	return &StorageUnitResponse{
		ID:             s.ID.String(),
		LocationID:     s.LocationID.String(),
		MinTemperature: s.MinTemperature,
		MaxTemperature: s.MaxTemperature,
		Capacity:       s.Capacity,
	}
}

func ToStorageUnitResponses(units []StorageUnit) []StorageUnitResponse {
	result := make([]StorageUnitResponse, len(units))
	for i, s := range units {
		result[i] = *ToStorageUnitResponse(&s)
	}
	return result
}
