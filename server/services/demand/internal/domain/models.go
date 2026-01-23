package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Demand struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LocationID  uuid.UUID `gorm:"type:uuid;not null" json:"locationId"`
	ProductID   uuid.UUID `gorm:"type:uuid;not null" json:"productId"`
	Date        string    `gorm:"type:date;not null" json:"date"`
	MinQuantity int       `gorm:"not null" json:"minQuantity"`
	MaxQuantity int       `gorm:"not null" json:"maxQuantity"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
}

func (d *Demand) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

type CreateDemandRequest struct {
	LocationID  string `json:"locationId" binding:"required"`
	ProductID   string `json:"productId" binding:"required"`
	Date        string `json:"date" binding:"required"`
	MinQuantity int    `json:"minQuantity" binding:"required"`
	MaxQuantity int    `json:"maxQuantity" binding:"required"`
}

type DemandResponse struct {
	ID          string `json:"id"`
	LocationID  string `json:"locationId"`
	ProductID   string `json:"productId"`
	Date        string `json:"date"`
	MinQuantity int    `json:"minQuantity"`
	MaxQuantity int    `json:"maxQuantity"`
}

func ToDemandResponse(d *Demand) *DemandResponse {
	return &DemandResponse{
		ID:          d.ID.String(),
		LocationID:  d.LocationID.String(),
		ProductID:   d.ProductID.String(),
		Date:        d.Date,
		MinQuantity: d.MinQuantity,
		MaxQuantity: d.MaxQuantity,
	}
}

func ToDemandResponses(demands []Demand) []DemandResponse {
	result := make([]DemandResponse, len(demands))
	for i, d := range demands {
		result[i] = *ToDemandResponse(&d)
	}
	return result
}
