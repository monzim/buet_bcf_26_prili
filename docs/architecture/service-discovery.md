# Service Discovery & Horizontal Scaling

## Overview

The system now uses **Consul** for service discovery, enabling horizontal scalability. Services automatically register themselves on startup and can be scaled independently.

## Architecture

### Service Discovery Components

1. **Consul Server**: Central registry for all services
2. **Service Registration**: Each service registers itself on startup
3. **Service Discovery**: Gateway and services discover other services dynamically
4. **Load Balancing**: Random selection from healthy service instances

## How It Works

### Service Registration

Each service automatically registers with Consul when it starts:

```go
// Services register with:
- Service ID: Unique identifier (e.g., "location-1", "location-2")
- Service Name: Service type (e.g., "location", "product")
- Address: Service hostname/IP
- Port: Service HTTP port
- Health Check: Automatic HTTP health check endpoint
```

### Service Discovery

The gateway uses service discovery to find healthy instances:

```go
// Gateway discovers services dynamically
discoveryClient.GetServiceURL("location") // Returns random healthy instance
```

### Load Balancing

- **Random Selection**: Each request selects a random healthy instance
- **Health Checks**: Only healthy services are included in selection
- **Automatic Failover**: Unhealthy services are automatically removed

## Horizontal Scaling

### Scaling a Service

To scale a service horizontally, simply start additional instances:

```bash
# Example: Scale location service to 3 instances
docker-compose up -d --scale location=3
```

Each instance will:
1. Register with a unique Service ID (e.g., `location-1`, `location-2`, `location-3`)
2. Be automatically discovered by the gateway
3. Receive traffic through load balancing

### Service IDs

Service IDs must be unique. In Docker Compose, use environment variables:

```yaml
location-1:
  environment:
    SERVICE_ID: "location-1"
    SERVICE_NAME: "location"
    
location-2:
  environment:
    SERVICE_ID: "location-2"
    SERVICE_NAME: "location"
```

### Docker Compose Scaling Example

```yaml
# docker-compose.yaml
location:
  build:
    context: ./server
    dockerfile: Dockerfile
    args:
      SERVICE: location
  environment:
    PORT: "8001"
    CONSUL_ADDR: "http://consul:8500"
    SERVICE_NAME: "location"
    SERVICE_ID: "${SERVICE_ID:-location-1}"  # Use env var or default
    SERVICE_ADDRESS: "location"
    SERVICE_PORT: "8001"
```

Then scale:
```bash
SERVICE_ID=location-1 docker-compose up -d location
SERVICE_ID=location-2 docker-compose up -d location
SERVICE_ID=location-3 docker-compose up -d location
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CONSUL_ADDR` | Consul server address | `http://localhost:8500` |
| `SERVICE_NAME` | Service name for registration | (required) |
| `SERVICE_ID` | Unique service instance ID | (required) |
| `SERVICE_ADDRESS` | Service hostname/IP | `localhost` |
| `SERVICE_PORT` | Service HTTP port | `8000` |

### Fallback Behavior

If Consul is unavailable:
- Services log a warning but continue to operate
- Gateway falls back to static URLs from config
- System remains functional (degraded mode)

## Service Discovery API

### Register Service

```go
discoveryClient.Register(&discovery.ServiceRegistration{
    ID:      "location-1",
    Name:    "location",
    Address: "location",
    Port:    8001,
})
```

### Discover Service

```go
// Get random healthy instance
url, err := discoveryClient.GetServiceURL("location")

// Get all healthy instances
urls, err := discoveryClient.GetAllServiceURLs("location")
```

### Health Checks

- **Interval**: 10 seconds
- **Timeout**: 5 seconds
- **Deregister**: 30 seconds after failure
- **Endpoint**: `http://service:port/health`

## Monitoring

### Consul UI

Access Consul UI at `http://localhost:8500/ui` to:
- View all registered services
- Check service health status
- See service instances and their metadata

### Service Health

Each service exposes a `/health` endpoint:
```bash
curl http://localhost:8001/health
```

Gateway aggregates health from all services:
```bash
curl http://localhost:8000/health
```

## Benefits

1. **Horizontal Scalability**: Scale services independently
2. **High Availability**: Automatic failover to healthy instances
3. **Load Distribution**: Requests distributed across instances
4. **Dynamic Configuration**: No need to update gateway config
5. **Service Resilience**: Unhealthy services automatically removed

## Migration from Static URLs

The system maintains backward compatibility:
- If Consul is unavailable, falls back to static URLs
- Existing environment variables still work
- Gradual migration possible

## Best Practices

1. **Unique Service IDs**: Always use unique IDs for each instance
2. **Health Checks**: Ensure `/health` endpoint is fast and reliable
3. **Graceful Shutdown**: Services deregister on shutdown
4. **Monitoring**: Monitor Consul and service health
5. **Scaling Strategy**: Scale based on metrics, not preemptively

## Troubleshooting

### Service Not Discovered

1. Check Consul is running: `curl http://localhost:8500/v1/status/leader`
2. Verify service registration in Consul UI
3. Check service health: `curl http://service:port/health`
4. Verify environment variables are set correctly

### Load Balancing Issues

1. Verify multiple instances are registered
2. Check all instances are healthy
3. Review Consul health check logs
4. Ensure service IDs are unique
