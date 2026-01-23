package service

import (
	"context"
	"log"

	"github.com/frostbyte/logistics/services/location/internal/domain"
	"github.com/frostbyte/logistics/services/location/internal/repository"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/google/uuid"
)

type LocationService struct {
	repo  *repository.LocationRepository
	cache *redis.Client
}

func NewLocationService(repo *repository.LocationRepository, cache *redis.Client) *LocationService {
	return &LocationService{repo: repo, cache: cache}
}

func (s *LocationService) Create(req *domain.CreateLocationRequest) (*domain.Location, error) {
	if req.Name == "" {
		return nil, errors.NewBadRequest("name is required")
	}
	if req.City == "" {
		return nil, errors.NewBadRequest("city is required")
	}

	locationType := domain.LocationType(req.Type)
	if !locationType.IsValid() {
		return nil, errors.NewBadRequest("type must be PRODUCER, WAREHOUSE, RETAILER, or HOSPITAL")
	}

	location := &domain.Location{
		Name: req.Name,
		Type: locationType,
		City: req.City,
	}

	if err := s.repo.Create(location); err != nil {
		log.Printf("failed to create location: %v", err)
		return nil, errors.NewInternalError("failed to create location")
	}

	go func() {
		if s.cache != nil {
			s.cache.Publish(context.Background(), "location:created", location.ID.String())
		}
	}()

	return location, nil
}

func (s *LocationService) GetAll() ([]domain.Location, error) {
	locations, err := s.repo.FindAll()
	if err != nil {
		log.Printf("failed to get locations: %v", err)
		return nil, errors.NewInternalError("failed to get locations")
	}
	return locations, nil
}

func (s *LocationService) GetByID(id string) (*domain.Location, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.NewBadRequest("invalid location id")
	}

	location, err := s.repo.FindByID(uid)
	if err != nil {
		return nil, errors.NewNotFound("location not found")
	}
	return location, nil
}

func (s *LocationService) GetByType(locationType string) ([]domain.Location, error) {
	lt := domain.LocationType(locationType)
	if !lt.IsValid() {
		return nil, errors.NewBadRequest("invalid location type")
	}
	return s.repo.FindByType(lt)
}
