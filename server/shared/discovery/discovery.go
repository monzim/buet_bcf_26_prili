package discovery

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/hashicorp/consul/api"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// Client wraps Consul API client for service discovery
type Client struct {
	consulClient *api.Client
	services     map[string][]*api.AgentService
	mu           sync.RWMutex
	stopCh       chan struct{}
}

// ServiceRegistration represents a service to be registered
type ServiceRegistration struct {
	ID      string
	Name    string
	Address string
	Port    int
	Tags    []string
	Check   *api.AgentServiceCheck
}

// NewClient creates a new Consul discovery client
func NewClient(consulAddr string) (*Client, error) {
	config := api.DefaultConfig()
	config.Address = consulAddr

	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}

	dc := &Client{
		consulClient: client,
		services:     make(map[string][]*api.AgentService),
		stopCh:       make(chan struct{}),
	}

	// Start background service watcher
	go dc.watchServices()

	return dc, nil
}

// Register registers a service with Consul
func (c *Client) Register(reg *ServiceRegistration) error {
	registration := &api.AgentServiceRegistration{
		ID:      reg.ID,
		Name:    reg.Name,
		Address: reg.Address,
		Port:    reg.Port,
		Tags:    reg.Tags,
		Check:   reg.Check,
	}

	if reg.Check == nil {
		// Default health check
		registration.Check = &api.AgentServiceCheck{
			HTTP:                           fmt.Sprintf("http://%s:%d/health", reg.Address, reg.Port),
			Interval:                       "10s",
			Timeout:                        "5s",
			DeregisterCriticalServiceAfter: "30s",
		}
	}

	err := c.consulClient.Agent().ServiceRegister(registration)
	if err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}

	log.Printf("service registered: %s (%s:%d)", reg.Name, reg.Address, reg.Port)
	return nil
}

// Deregister removes a service from Consul
func (c *Client) Deregister(serviceID string) error {
	err := c.consulClient.Agent().ServiceDeregister(serviceID)
	if err != nil {
		return fmt.Errorf("failed to deregister service: %w", err)
	}

	log.Printf("service deregistered: %s", serviceID)
	return nil
}

// DiscoverService finds healthy instances of a service
func (c *Client) DiscoverService(serviceName string) ([]*api.AgentService, error) {
	c.mu.RLock()
	services, exists := c.services[serviceName]
	c.mu.RUnlock()

	if exists && len(services) > 0 {
		return services, nil
	}

	// Fallback to direct query if cache is empty
	return c.queryService(serviceName)
}

// GetServiceURL returns a random healthy service URL (load balancing)
func (c *Client) GetServiceURL(serviceName string) (string, error) {
	services, err := c.DiscoverService(serviceName)
	if err != nil {
		return "", err
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances found for service: %s", serviceName)
	}

	// Random selection for load balancing
	service := services[rand.Intn(len(services))]
	return fmt.Sprintf("http://%s:%d", service.Address, service.Port), nil
}

// GetAllServiceURLs returns all healthy service URLs for a service
func (c *Client) GetAllServiceURLs(serviceName string) ([]string, error) {
	services, err := c.DiscoverService(serviceName)
	if err != nil {
		return nil, err
	}

	urls := make([]string, 0, len(services))
	for _, service := range services {
		urls = append(urls, fmt.Sprintf("http://%s:%d", service.Address, service.Port))
	}

	return urls, nil
}

// queryService queries Consul for service instances
func (c *Client) queryService(serviceName string) ([]*api.AgentService, error) {
	services, _, err := c.consulClient.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to query service: %w", err)
	}

	agentServices := make([]*api.AgentService, 0, len(services))
	for _, entry := range services {
		agentServices = append(agentServices, entry.Service)
	}

	// Update cache
	c.mu.Lock()
	c.services[serviceName] = agentServices
	c.mu.Unlock()

	return agentServices, nil
}

// watchServices periodically refreshes service cache
func (c *Client) watchServices() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.refreshAllServices()
		case <-c.stopCh:
			return
		}
	}
}

// refreshAllServices refreshes cache for all known services
func (c *Client) refreshAllServices() {
	c.mu.RLock()
	serviceNames := make([]string, 0, len(c.services))
	for name := range c.services {
		serviceNames = append(serviceNames, name)
	}
	c.mu.RUnlock()

	for _, name := range serviceNames {
		_, err := c.queryService(name)
		if err != nil {
			log.Printf("failed to refresh service %s: %v", name, err)
		}
	}
}

// Close stops the discovery client
func (c *Client) Close() {
	close(c.stopCh)
}

// HealthCheck performs a health check on a service URL
func HealthCheck(url string) bool {
	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(url + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
