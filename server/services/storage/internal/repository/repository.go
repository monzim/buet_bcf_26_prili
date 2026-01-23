package repository

import (
	"github.com/frostbyte/logistics/services/storage/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StorageRepository struct {
	db *gorm.DB
}

func NewStorageRepository(db *gorm.DB) *StorageRepository {
	return &StorageRepository{db: db}
}

func (r *StorageRepository) Create(unit *domain.StorageUnit) error {
	return r.db.Create(unit).Error
}

func (r *StorageRepository) FindAll() ([]domain.StorageUnit, error) {
	var units []domain.StorageUnit
	err := r.db.Find(&units).Error
	return units, err
}

func (r *StorageRepository) FindByID(id uuid.UUID) (*domain.StorageUnit, error) {
	var unit domain.StorageUnit
	err := r.db.First(&unit, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &unit, nil
}

func (r *StorageRepository) FindByLocationID(locationID uuid.UUID) ([]domain.StorageUnit, error) {
	var units []domain.StorageUnit
	err := r.db.Where("location_id = ?", locationID).Find(&units).Error
	return units, err
}
