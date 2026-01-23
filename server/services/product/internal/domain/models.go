package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name           string    `gorm:"type:varchar(255);not null" json:"name"`
	MinTemperature float64   `gorm:"type:decimal(5,2);not null" json:"minTemperature"`
	MaxTemperature float64   `gorm:"type:decimal(5,2);not null" json:"maxTemperature"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
	UpdatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type CreateProductRequest struct {
	Name           string  `json:"name" binding:"required"`
	MinTemperature float64 `json:"minTemperature"`
	MaxTemperature float64 `json:"maxTemperature"`
}

type ProductResponse struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	MinTemperature float64 `json:"minTemperature"`
	MaxTemperature float64 `json:"maxTemperature"`
}

func ToProductResponse(p *Product) *ProductResponse {
	return &ProductResponse{
		ID:             p.ID.String(),
		Name:           p.Name,
		MinTemperature: p.MinTemperature,
		MaxTemperature: p.MaxTemperature,
	}
}

func ToProductResponses(products []Product) []ProductResponse {
	result := make([]ProductResponse, len(products))
	for i, p := range products {
		result[i] = *ToProductResponse(&p)
	}
	return result
}
