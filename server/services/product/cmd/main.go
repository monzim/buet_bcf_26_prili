package main

import (
	"log"

	"github.com/frostbyte/logistics/services/product/internal/handler"
	"github.com/frostbyte/logistics/services/product/internal/repository"
	"github.com/frostbyte/logistics/services/product/internal/service"
	"github.com/frostbyte/logistics/shared/config"
	"github.com/frostbyte/logistics/shared/database"
	"github.com/frostbyte/logistics/shared/middleware"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg.DatabaseURL)
	cache := redis.Connect(cfg.RedisURL)

	repo := repository.NewProductRepository(db)
	svc := service.NewProductService(repo, cache)
	h := handler.NewProductHandler(svc)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())

	h.RegisterRoutes(r)

	log.Printf("product service starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
