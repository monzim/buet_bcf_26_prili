package repository

import (
	"github.com/frostbyte/logistics/services/location/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LocationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) *LocationRepository {
	return &LocationRepository{db: db}
}

func (r *LocationRepository) Create(location *domain.Location) error {
	return r.db.Create(location).Error
}

func (r *LocationRepository) FindAll() ([]domain.Location, error) {
	var locations []domain.Location
	err := r.db.Find(&locations).Error
	return locations, err
}

func (r *LocationRepository) FindByID(id uuid.UUID) (*domain.Location, error) {
	var location domain.Location
	err := r.db.First(&location, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

func (r *LocationRepository) FindByType(locationType domain.LocationType) ([]domain.Location, error) {
	var locations []domain.Location
	err := r.db.Where("type = ?", locationType).Find(&locations).Error
	return locations, err
}

func (r *LocationRepository) Update(location *domain.Location) error {
	return r.db.Save(location).Error
}

func (r *LocationRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&domain.Location{}, "id = ?", id).Error
}
