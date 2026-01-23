package service

import (
	"context"
	"log"
	"regexp"

	"github.com/frostbyte/logistics/services/demand/internal/domain"
	"github.com/frostbyte/logistics/services/demand/internal/repository"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DemandService struct {
	repo  *repository.DemandRepository
	db    *gorm.DB
	cache *redis.Client
}

func NewDemandService(repo *repository.DemandRepository, db *gorm.DB, cache *redis.Client) *DemandService {
	return &DemandService{repo: repo, db: db, cache: cache}
}

func (s *DemandService) Create(req *domain.CreateDemandRequest) (*domain.Demand, error) {
	locationID, err := uuid.Parse(req.LocationID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid locationId")
	}

	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		return nil, errors.NewBadRequest("invalid productId")
	}

	datePattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	if !datePattern.MatchString(req.Date) {
		return nil, errors.NewBadRequest("date must be in YYYY-MM-DD format")
	}

	if req.MinQuantity <= 0 {
		return nil, errors.NewBadRequest("minQuantity must be greater than 0")
	}

	if req.MaxQuantity <= 0 {
		return nil, errors.NewBadRequest("maxQuantity must be greater than 0")
	}

	if req.MinQuantity > req.MaxQuantity {
		return nil, errors.NewBadRequest("minQuantity must be less than or equal to maxQuantity")
	}

	var locationExists int64
	s.db.Raw("SELECT COUNT(*) FROM locations WHERE id = ?", locationID).Scan(&locationExists)
	if locationExists == 0 {
		return nil, errors.NewNotFound("location not found")
	}

	var productExists int64
	s.db.Raw("SELECT COUNT(*) FROM products WHERE id = ?", productID).Scan(&productExists)
	if productExists == 0 {
		return nil, errors.NewNotFound("product not found")
	}

	demand := &domain.Demand{
		LocationID:  locationID,
		ProductID:   productID,
		Date:        req.Date,
		MinQuantity: req.MinQuantity,
		MaxQuantity: req.MaxQuantity,
	}

	if err := s.repo.Create(demand); err != nil {
		log.Printf("failed to create demand: %v", err)
		return nil, errors.NewInternalError("failed to create demand")
	}

	go func() {
		if s.cache != nil {
			s.cache.Publish(context.Background(), "demand:created", demand.ID.String())
		}
	}()

	return demand, nil
}

func (s *DemandService) GetAll() ([]domain.Demand, error) {
	demands, err := s.repo.FindAll()
	if err != nil {
		log.Printf("failed to get demands: %v", err)
		return nil, errors.NewInternalError("failed to get demands")
	}
	return demands, nil
}

func (s *DemandService) GetByID(id string) (*domain.Demand, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.NewBadRequest("invalid demand id")
	}

	demand, err := s.repo.FindByID(uid)
	if err != nil {
		return nil, errors.NewNotFound("demand not found")
	}
	return demand, nil
}

func (s *DemandService) GetByDate(date string) ([]domain.Demand, error) {
	return s.repo.FindByDate(date)
}
