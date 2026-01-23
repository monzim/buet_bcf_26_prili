package service

import (
	"context"
	"log"

	"github.com/frostbyte/logistics/services/storage/internal/domain"
	"github.com/frostbyte/logistics/services/storage/internal/repository"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StorageService struct {
	repo  *repository.StorageRepository
	db    *gorm.DB
	cache *redis.Client
}

func NewStorageService(repo *repository.StorageRepository, db *gorm.DB, cache *redis.Client) *StorageService {
	return &StorageService{repo: repo, db: db, cache: cache}
}

func (s *StorageService) Create(req *domain.CreateStorageUnitRequest) (*domain.StorageUnit, error) {
	locationID, err := uuid.Parse(req.LocationID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid locationId")
	}

	if req.Capacity <= 0 {
		return nil, errors.NewBadRequest("capacity must be greater than 0")
	}

	if req.MinTemperature > req.MaxTemperature {
		return nil, errors.NewBadRequest("minTemperature must be less than or equal to maxTemperature")
	}

	var locationType string
	err = s.db.Raw("SELECT type FROM locations WHERE id = ?", locationID).Scan(&locationType).Error
	if err != nil {
		return nil, errors.NewNotFound("location not found")
	}

	if locationType != "WAREHOUSE" {
		return nil, errors.NewBadRequest("location must be of type WAREHOUSE")
	}

	unit := &domain.StorageUnit{
		LocationID:     locationID,
		MinTemperature: req.MinTemperature,
		MaxTemperature: req.MaxTemperature,
		Capacity:       req.Capacity,
	}

	if err := s.repo.Create(unit); err != nil {
		log.Printf("failed to create storage unit: %v", err)
		return nil, errors.NewInternalError("failed to create storage unit")
	}

	go func() {
		if s.cache != nil {
			s.cache.Publish(context.Background(), "storage:created", unit.ID.String())
		}
	}()

	return unit, nil
}

func (s *StorageService) GetAll() ([]domain.StorageUnit, error) {
	units, err := s.repo.FindAll()
	if err != nil {
		log.Printf("failed to get storage units: %v", err)
		return nil, errors.NewInternalError("failed to get storage units")
	}
	return units, nil
}

func (s *StorageService) GetByID(id string) (*domain.StorageUnit, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.NewBadRequest("invalid storage unit id")
	}

	unit, err := s.repo.FindByID(uid)
	if err != nil {
		return nil, errors.NewNotFound("storage unit not found")
	}
	return unit, nil
}

func (s *StorageService) GetByLocationID(locationID string) ([]domain.StorageUnit, error) {
	uid, err := uuid.Parse(locationID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid location id")
	}
	return s.repo.FindByLocationID(uid)
}
