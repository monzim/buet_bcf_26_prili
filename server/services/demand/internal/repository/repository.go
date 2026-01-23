package repository

import (
	"github.com/frostbyte/logistics/services/demand/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DemandRepository struct {
	db *gorm.DB
}

func NewDemandRepository(db *gorm.DB) *DemandRepository {
	return &DemandRepository{db: db}
}

func (r *DemandRepository) Create(demand *domain.Demand) error {
	return r.db.Create(demand).Error
}

func (r *DemandRepository) FindAll() ([]domain.Demand, error) {
	var demands []domain.Demand
	err := r.db.Find(&demands).Error
	return demands, err
}

func (r *DemandRepository) FindByID(id uuid.UUID) (*domain.Demand, error) {
	var demand domain.Demand
	err := r.db.First(&demand, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &demand, nil
}

func (r *DemandRepository) FindByDate(date string) ([]domain.Demand, error) {
	var demands []domain.Demand
	err := r.db.Where("date = ?", date).Find(&demands).Error
	return demands, err
}

func (r *DemandRepository) FindByLocationID(locationID uuid.UUID) ([]domain.Demand, error) {
	var demands []domain.Demand
	err := r.db.Where("location_id = ?", locationID).Find(&demands).Error
	return demands, err
}
