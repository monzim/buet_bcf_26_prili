package service

import (
	"context"
	"log"

	"github.com/frostbyte/logistics/services/product/internal/domain"
	"github.com/frostbyte/logistics/services/product/internal/repository"
	"github.com/frostbyte/logistics/shared/errors"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/google/uuid"
)

type ProductService struct {
	repo  *repository.ProductRepository
	cache *redis.Client
}

func NewProductService(repo *repository.ProductRepository, cache *redis.Client) *ProductService {
	return &ProductService{repo: repo, cache: cache}
}

func (s *ProductService) Create(req *domain.CreateProductRequest) (*domain.Product, error) {
	if req.Name == "" {
		return nil, errors.NewBadRequest("name is required")
	}

	if req.MinTemperature > req.MaxTemperature {
		return nil, errors.NewBadRequest("minTemperature must be less than or equal to maxTemperature")
	}

	product := &domain.Product{
		Name:           req.Name,
		MinTemperature: req.MinTemperature,
		MaxTemperature: req.MaxTemperature,
	}

	if err := s.repo.Create(product); err != nil {
		log.Printf("failed to create product: %v", err)
		return nil, errors.NewInternalError("failed to create product")
	}

	go func() {
		if s.cache != nil {
			s.cache.Publish(context.Background(), "product:created", product.ID.String())
		}
	}()

	return product, nil
}

func (s *ProductService) GetAll() ([]domain.Product, error) {
	products, err := s.repo.FindAll()
	if err != nil {
		log.Printf("failed to get products: %v", err)
		return nil, errors.NewInternalError("failed to get products")
	}
	return products, nil
}

func (s *ProductService) GetByID(id string) (*domain.Product, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.NewBadRequest("invalid product id")
	}

	product, err := s.repo.FindByID(uid)
	if err != nil {
		return nil, errors.NewNotFound("product not found")
	}
	return product, nil
}
