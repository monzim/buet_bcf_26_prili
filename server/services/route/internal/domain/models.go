package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Route struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FromLocationID uuid.UUID `gorm:"type:uuid;not null" json:"fromLocationId"`
	ToLocationID   uuid.UUID `gorm:"type:uuid;not null" json:"toLocationId"`
	Capacity       int       `gorm:"not null" json:"capacity"`
	MinShipment    int       `gorm:"not null" json:"minShipment"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
	UpdatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"-"`
}

func (r *Route) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

type CreateRouteRequest struct {
	FromLocationID string `json:"fromLocationId" binding:"required"`
	ToLocationID   string `json:"toLocationId" binding:"required"`
	Capacity       int    `json:"capacity" binding:"required"`
	MinShipment    int    `json:"minShipment" binding:"required"`
}

type RouteResponse struct {
	ID             string `json:"id"`
	FromLocationID string `json:"fromLocationId"`
	ToLocationID   string `json:"toLocationId"`
	Capacity       int    `json:"capacity"`
	MinShipment    int    `json:"minShipment"`
}

func ToRouteResponse(r *Route) *RouteResponse {
	return &RouteResponse{
		ID:             r.ID.String(),
		FromLocationID: r.FromLocationID.String(),
		ToLocationID:   r.ToLocationID.String(),
		Capacity:       r.Capacity,
		MinShipment:    r.MinShipment,
	}
}

func ToRouteResponses(routes []Route) []RouteResponse {
	result := make([]RouteResponse, len(routes))
	for i, r := range routes {
		result[i] = *ToRouteResponse(&r)
	}
	return result
}
