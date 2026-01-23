package main

import (
	"log"

	"github.com/frostbyte/logistics/services/location/internal/handler"
	"github.com/frostbyte/logistics/services/location/internal/repository"
	"github.com/frostbyte/logistics/services/location/internal/service"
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

	repo := repository.NewLocationRepository(db)
	svc := service.NewLocationService(repo, cache)
	h := handler.NewLocationHandler(svc)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())

	h.RegisterRoutes(r)

	log.Printf("location service starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
