package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/frostbyte/logistics/shared/config"
	"github.com/frostbyte/logistics/shared/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())

	r.POST("/locations", proxyHandler(cfg.LocationServiceURL))
	r.GET("/locations", proxyHandler(cfg.LocationServiceURL))
	r.GET("/locations/:id", proxyHandler(cfg.LocationServiceURL))

	r.POST("/products", proxyHandler(cfg.ProductServiceURL))
	r.GET("/products", proxyHandler(cfg.ProductServiceURL))
	r.GET("/products/:id", proxyHandler(cfg.ProductServiceURL))

	r.POST("/storage-units", proxyHandler(cfg.StorageServiceURL))
	r.GET("/storage-units", proxyHandler(cfg.StorageServiceURL))
	r.GET("/storage-units/:id", proxyHandler(cfg.StorageServiceURL))

	r.POST("/routes", proxyHandler(cfg.RouteServiceURL))
	r.GET("/routes", proxyHandler(cfg.RouteServiceURL))
	r.GET("/routes/:id", proxyHandler(cfg.RouteServiceURL))

	r.POST("/demands", proxyHandler(cfg.DemandServiceURL))
	r.GET("/demands", proxyHandler(cfg.DemandServiceURL))
	r.GET("/demands/:id", proxyHandler(cfg.DemandServiceURL))

	r.POST("/temps/validate", proxyHandler(cfg.ValidationServiceURL))
	r.POST("/network/validate", proxyHandler(cfg.ValidationServiceURL))

	r.GET("/network/summary", networkSummaryHandler(cfg))

	r.GET("/health", healthHandler(cfg))

	log.Printf("gateway starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start gateway: %v", err)
	}
}

func proxyHandler(targetURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		target, err := url.Parse(targetURL)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Director = func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = c.Request.URL.Path
			req.URL.RawQuery = c.Request.URL.RawQuery
			req.Host = target.Host
		}

		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func networkSummaryHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		summary := gin.H{}

		locations := fetchJSON(cfg.LocationServiceURL + "/locations")
		products := fetchJSON(cfg.ProductServiceURL + "/products")
		storageUnits := fetchJSON(cfg.StorageServiceURL + "/storage-units")
		routes := fetchJSON(cfg.RouteServiceURL + "/routes")
		demands := fetchJSON(cfg.DemandServiceURL + "/demands")

		summary["locations"] = locations
		summary["products"] = products
		summary["storageUnits"] = storageUnits
		summary["routes"] = routes
		summary["demands"] = demands

		c.JSON(http.StatusOK, summary)
	}
}

func healthHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		services := map[string]string{
			"location":   cfg.LocationServiceURL,
			"product":    cfg.ProductServiceURL,
			"storage":    cfg.StorageServiceURL,
			"route":      cfg.RouteServiceURL,
			"demand":     cfg.DemandServiceURL,
			"validation": cfg.ValidationServiceURL,
		}

		health := gin.H{"gateway": "healthy"}
		allHealthy := true

		for name, url := range services {
			resp, err := http.Get(url + "/health")
			if err != nil || resp.StatusCode != http.StatusOK {
				health[name] = "unhealthy"
				allHealthy = false
			} else {
				health[name] = "healthy"
			}
			if resp != nil {
				resp.Body.Close()
			}
		}

		if allHealthy {
			c.JSON(http.StatusOK, health)
		} else {
			c.JSON(http.StatusServiceUnavailable, health)
		}
	}
}

func fetchJSON(url string) interface{} {
	resp, err := http.Get(url)
	if err != nil {
		return []interface{}{}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []interface{}{}
	}

	result := string(body)
	if strings.HasPrefix(result, "[") {
		return result
	}
	return result
}
