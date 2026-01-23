package repository

import (
	"github.com/frostbyte/logistics/services/route/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RouteRepository struct {
	db *gorm.DB
}

func NewRouteRepository(db *gorm.DB) *RouteRepository {
	return &RouteRepository{db: db}
}

func (r *RouteRepository) Create(route *domain.Route) error {
	return r.db.Create(route).Error
}

func (r *RouteRepository) FindAll() ([]domain.Route, error) {
	var routes []domain.Route
	err := r.db.Find(&routes).Error
	return routes, err
}

func (r *RouteRepository) FindByID(id uuid.UUID) (*domain.Route, error) {
	var route domain.Route
	err := r.db.First(&route, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *RouteRepository) FindByFromLocationID(locationID uuid.UUID) ([]domain.Route, error) {
	var routes []domain.Route
	err := r.db.Where("from_location_id = ?", locationID).Find(&routes).Error
	return routes, err
}

func (r *RouteRepository) FindByToLocationID(locationID uuid.UUID) ([]domain.Route, error) {
	var routes []domain.Route
	err := r.db.Where("to_location_id = ?", locationID).Find(&routes).Error
	return routes, err
}
