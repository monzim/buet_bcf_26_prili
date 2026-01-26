package main

import (
	_ "embed"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/frostbyte/logistics/shared/config"
	"github.com/frostbyte/logistics/shared/discovery"
	"github.com/frostbyte/logistics/shared/middleware"
	"github.com/gin-gonic/gin"
)

//go:embed swagger.json
var swaggerJSON []byte

var discoveryClient *discovery.Client

func main() {
	cfg := config.Load()

	// Initialize service discovery if configured
	if cfg.ConsulAddr != "" {
		var err error
		discoveryClient, err = discovery.NewClient(cfg.ConsulAddr)
		if err != nil {
			log.Printf("warning: failed to connect to consul: %v, falling back to static URLs", err)
		} else {
			log.Println("service discovery enabled")
		}
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())

	// Swagger UI documentation
	r.GET("/docs", swaggerUIHandler())
	r.GET("/docs/", swaggerUIHandler())
	r.GET("/swagger.json", swaggerJSONHandler())

	// Use service discovery if available, otherwise fall back to static URLs
	r.POST("/locations", proxyHandlerWithDiscovery("location", cfg.LocationServiceURL))
	r.GET("/locations", proxyHandlerWithDiscovery("location", cfg.LocationServiceURL))
	r.GET("/locations/:id", proxyHandlerWithDiscovery("location", cfg.LocationServiceURL))

	r.POST("/products", proxyHandlerWithDiscovery("product", cfg.ProductServiceURL))
	r.GET("/products", proxyHandlerWithDiscovery("product", cfg.ProductServiceURL))
	r.GET("/products/:id", proxyHandlerWithDiscovery("product", cfg.ProductServiceURL))

	r.POST("/storage-units", proxyHandlerWithDiscovery("storage", cfg.StorageServiceURL))
	r.GET("/storage-units", proxyHandlerWithDiscovery("storage", cfg.StorageServiceURL))
	r.GET("/storage-units/:id", proxyHandlerWithDiscovery("storage", cfg.StorageServiceURL))

	r.POST("/routes", proxyHandlerWithDiscovery("route", cfg.RouteServiceURL))
	r.GET("/routes", proxyHandlerWithDiscovery("route", cfg.RouteServiceURL))
	r.GET("/routes/:id", proxyHandlerWithDiscovery("route", cfg.RouteServiceURL))

	r.POST("/demands", proxyHandlerWithDiscovery("demand", cfg.DemandServiceURL))
	r.GET("/demands", proxyHandlerWithDiscovery("demand", cfg.DemandServiceURL))
	r.GET("/demands/:id", proxyHandlerWithDiscovery("demand", cfg.DemandServiceURL))

	r.POST("/temps/validate", proxyHandlerWithDiscovery("validation", cfg.ValidationServiceURL))
	r.POST("/network/validate", proxyHandlerWithDiscovery("validation", cfg.ValidationServiceURL))

	r.GET("/network/summary", networkSummaryHandler(cfg))

	r.GET("/health", healthHandler(cfg))

	log.Printf("gateway starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start gateway: %v", err)
	}
}

// proxyHandlerWithDiscovery uses service discovery if available, otherwise falls back to static URL
func proxyHandlerWithDiscovery(serviceName, fallbackURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var targetURL string
		var err error

		// Try service discovery first
		if discoveryClient != nil {
			targetURL, err = discoveryClient.GetServiceURL(serviceName)
			if err != nil {
				log.Printf("service discovery failed for %s, using fallback: %v", serviceName, err)
				targetURL = fallbackURL
			}
		} else {
			targetURL = fallbackURL
		}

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

		// Use service discovery if available
		locationURL := getServiceURL("location", cfg.LocationServiceURL)
		productURL := getServiceURL("product", cfg.ProductServiceURL)
		storageURL := getServiceURL("storage", cfg.StorageServiceURL)
		routeURL := getServiceURL("route", cfg.RouteServiceURL)
		demandURL := getServiceURL("demand", cfg.DemandServiceURL)

		locations := fetchJSON(locationURL + "/locations")
		products := fetchJSON(productURL + "/products")
		storageUnits := fetchJSON(storageURL + "/storage-units")
		routes := fetchJSON(routeURL + "/routes")
		demands := fetchJSON(demandURL + "/demands")

		summary["locations"] = locations
		summary["products"] = products
		summary["storageUnits"] = storageUnits
		summary["routes"] = routes
		summary["demands"] = demands

		c.JSON(http.StatusOK, summary)
	}
}

func getServiceURL(serviceName, fallbackURL string) string {
	if discoveryClient != nil {
		url, err := discoveryClient.GetServiceURL(serviceName)
		if err == nil {
			return url
		}
	}
	return fallbackURL
}

func healthHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		serviceNames := []string{"location", "product", "storage", "route", "demand", "validation"}
		fallbackURLs := map[string]string{
			"location":   cfg.LocationServiceURL,
			"product":    cfg.ProductServiceURL,
			"storage":    cfg.StorageServiceURL,
			"route":      cfg.RouteServiceURL,
			"demand":     cfg.DemandServiceURL,
			"validation": cfg.ValidationServiceURL,
		}

		health := gin.H{"gateway": "healthy"}
		allHealthy := true

		for _, name := range serviceNames {
			url := getServiceURL(name, fallbackURLs[name])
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

func swaggerUIHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Logistics Network API - Documentation</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css">
    <style>
        body { margin: 0; padding: 0; }
        .swagger-ui .topbar { display: none; }
        .swagger-ui .info .title { font-size: 2em; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "/swagger.json",
                dom_id: '#swagger-ui',
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                layout: "StandaloneLayout",
                deepLinking: true,
                showExtensions: true,
                showCommonExtensions: true
            });
        };
    </script>
</body>
</html>`
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	}
}

func swaggerJSONHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", swaggerJSON)
	}
}
