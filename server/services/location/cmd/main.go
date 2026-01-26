package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/frostbyte/logistics/services/location/internal/handler"
	"github.com/frostbyte/logistics/services/location/internal/repository"
	"github.com/frostbyte/logistics/services/location/internal/service"
	"github.com/frostbyte/logistics/shared/config"
	"github.com/frostbyte/logistics/shared/database"
	"github.com/frostbyte/logistics/shared/discovery"
	"github.com/frostbyte/logistics/shared/middleware"
	"github.com/frostbyte/logistics/shared/redis"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// Register with service discovery if configured
	var discoveryClient *discovery.Client
	if cfg.ServiceName != "" && cfg.ConsulAddr != "" {
		var err error
		discoveryClient, err = discovery.NewClient(cfg.ConsulAddr)
		if err != nil {
			log.Printf("warning: failed to connect to consul: %v", err)
		} else {
			port, _ := strconv.Atoi(cfg.ServicePort)
			serviceID := cfg.ServiceID
			// Generate unique ID from hostname if not provided
			if serviceID == "" {
				hostname, _ := os.Hostname()
				if hostname == "" {
					hostname = "unknown"
				}
				serviceID = cfg.ServiceName + "-" + hostname
			}
			reg := &discovery.ServiceRegistration{
				ID:      serviceID,
				Name:    cfg.ServiceName,
				Address: cfg.ServiceAddr,
				Port:    port,
			}
			if err := discoveryClient.Register(reg); err != nil {
				log.Printf("warning: failed to register service: %v", err)
			} else {
				// Deregister on shutdown
				c := make(chan os.Signal, 1)
				signal.Notify(c, os.Interrupt, syscall.SIGTERM)
				go func() {
					<-c
					if discoveryClient != nil {
						discoveryClient.Deregister(serviceID)
						discoveryClient.Close()
					}
					os.Exit(0)
				}()
			}
		}
	}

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
