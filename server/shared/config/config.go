package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port     string
	GRPCPort string

	DatabaseURL string
	RedisURL    string

	// Consul service discovery
	ConsulAddr   string
	ServiceName  string
	ServiceID    string
	ServiceAddr  string
	ServicePort  string

	LocationGRPCURL   string
	ProductGRPCURL    string
	StorageGRPCURL    string
	RouteGRPCURL      string
	DemandGRPCURL     string
	ValidationGRPCURL string

	LocationServiceURL   string
	ProductServiceURL    string
	StorageServiceURL    string
	RouteServiceURL      string
	DemandServiceURL     string
	ValidationServiceURL string
}

func Load() *Config {
	return &Config{
		Port:     getEnv("PORT", "8000"),
		GRPCPort: getEnv("GRPC_PORT", "9000"),

		DatabaseURL: getEnv("DATABASE_URL", "postgres://frostbyte:frostbyte@localhost:5432/frostbyte?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),

		// Consul service discovery
		ConsulAddr:  getEnv("CONSUL_ADDR", "http://localhost:8500"),
		ServiceName: getEnv("SERVICE_NAME", ""),
		ServiceID:   getEnv("SERVICE_ID", ""),
		ServiceAddr: getEnv("SERVICE_ADDRESS", "localhost"),
		ServicePort: getEnv("SERVICE_PORT", "8000"),

		LocationGRPCURL:   getEnv("LOCATION_GRPC_URL", "localhost:9001"),
		ProductGRPCURL:    getEnv("PRODUCT_GRPC_URL", "localhost:9002"),
		StorageGRPCURL:    getEnv("STORAGE_GRPC_URL", "localhost:9003"),
		RouteGRPCURL:      getEnv("ROUTE_GRPC_URL", "localhost:9004"),
		DemandGRPCURL:     getEnv("DEMAND_GRPC_URL", "localhost:9005"),
		ValidationGRPCURL: getEnv("VALIDATION_GRPC_URL", "localhost:9006"),

		LocationServiceURL:   getEnv("LOCATION_SERVICE_URL", "http://localhost:8001"),
		ProductServiceURL:    getEnv("PRODUCT_SERVICE_URL", "http://localhost:8002"),
		StorageServiceURL:    getEnv("STORAGE_SERVICE_URL", "http://localhost:8003"),
		RouteServiceURL:      getEnv("ROUTE_SERVICE_URL", "http://localhost:8004"),
		DemandServiceURL:     getEnv("DEMAND_SERVICE_URL", "http://localhost:8005"),
		ValidationServiceURL: getEnv("VALIDATION_SERVICE_URL", "http://localhost:8006"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
