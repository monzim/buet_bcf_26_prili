package service

import (
	"context"
	"log"

	"github.com/frostbyte/logistics/services/route/internal/domain"
	"github.com/frostbyte/logistics/services/route/internal/repository"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RouteService struct {
	repo  *repository.RouteRepository
	db    *gorm.DB
	cache *redis.Client
}

func NewRouteService(repo *repository.RouteRepository, db *gorm.DB, cache *redis.Client) *RouteService {
	return &RouteService{repo: repo, db: db, cache: cache}
}

func (s *RouteService) Create(req *domain.CreateRouteRequest) (*domain.Route, error) {
	fromLocationID, err := uuid.Parse(req.FromLocationID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid fromLocationId")
	}

	toLocationID, err := uuid.Parse(req.ToLocationID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid toLocationId")
	}

	if req.Capacity <= 0 {
		return nil, errors.NewBadRequest("capacity must be greater than 0")
	}

	if req.MinShipment <= 0 {
		return nil, errors.NewBadRequest("minShipment must be greater than 0")
	}

	if req.MinShipment > req.Capacity {
		return nil, errors.NewBadRequest("minShipment must be less than or equal to capacity")
	}

	var fromLocationType, toLocationType string
	err = s.db.Raw("SELECT type FROM locations WHERE id = ?", fromLocationID).Scan(&fromLocationType).Error
	if err != nil || fromLocationType == "" {
		return nil, errors.NewNotFound("from location not found")
	}

	err = s.db.Raw("SELECT type FROM locations WHERE id = ?", toLocationID).Scan(&toLocationType).Error
	if err != nil || toLocationType == "" {
		return nil, errors.NewNotFound("to location not found")
	}

	route := &domain.Route{
		FromLocationID: fromLocationID,
		ToLocationID:   toLocationID,
		Capacity:       req.Capacity,
		MinShipment:    req.MinShipment,
	}

	if err := s.repo.Create(route); err != nil {
		log.Printf("failed to create route: %v", err)
		return nil, errors.NewInternalError("failed to create route")
	}

	go func() {
		if s.cache != nil {
			s.cache.Publish(context.Background(), "route:created", route.ID.String())
		}
	}()

	return route, nil
}

func (s *RouteService) GetAll() ([]domain.Route, error) {
	routes, err := s.repo.FindAll()
	if err != nil {
		log.Printf("failed to get routes: %v", err)
		return nil, errors.NewInternalError("failed to get routes")
	}
	return routes, nil
}

func (s *RouteService) GetByID(id string) (*domain.Route, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.NewBadRequest("invalid route id")
	}

	route, err := s.repo.FindByID(uid)
	if err != nil {
		return nil, errors.NewNotFound("route not found")
	}
	return route, nil
}

func (s *RouteService) GetByToLocationID(locationID string) ([]domain.Route, error) {
	uid, err := uuid.Parse(locationID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid location id")
	}
	return s.repo.FindByToLocationID(uid)
}
