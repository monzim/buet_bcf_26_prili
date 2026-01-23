# API Gateway Plan

## Overview
Central entry point for all external API requests. Routes to appropriate microservices and handles cross-cutting concerns.

## Port Configuration
- Gateway: 8000 (external)
- Location Service: 8001 (internal)
- Product Service: 8002 (internal)
- Storage Service: 8003 (internal)
- Route Service: 8004 (internal)
- Demand Service: 8005 (internal)
- Validation Service: 8006 (internal)

## Route Mapping

| External Endpoint | Target Service | Internal Endpoint |
|-------------------|----------------|-------------------|
| POST /locations | Location Service | POST :8001/locations |
| GET /locations | Location Service | GET :8001/locations |
| POST /products | Product Service | POST :8002/products |
| GET /products | Product Service | GET :8002/products |
| POST /storage-units | Storage Service | POST :8003/storage-units |
| GET /storage-units | Storage Service | GET :8003/storage-units |
| POST /routes | Route Service | POST :8004/routes |
| GET /routes | Route Service | GET :8004/routes |
| POST /demands | Demand Service | POST :8005/demands |
| GET /demands | Demand Service | GET :8005/demands |
| POST /temps/validate | Validation Service | POST :8006/temps/validate |
| POST /network/validate | Validation Service | POST :8006/network/validate |
| GET /network/summary | Gateway | Aggregates from all services |
| GET /health | Gateway | Aggregates health from all services |

## Network Summary Aggregation
GET /network/summary aggregates data from all services:

```json
{
  "locations": [...],
  "products": [...],
  "storageUnits": [...],
  "routes": [...],
  "demands": [...]
}
```

## Middleware
- Request logging (method, path, status, duration)
- Panic recovery
- Request ID injection
- CORS handling

## Directory Structure
```
gateway/
  cmd/
    main.go
  internal/
    router/
      router.go
      proxy.go
    middleware/
      logging.go
      recovery.go
      requestid.go
    health/
      aggregator.go
    summary/
      aggregator.go
```

## Implementation Notes
- Use httputil.ReverseProxy for request forwarding
- Preserve request headers and body
- Forward error responses from services unchanged
- Health check should fail-fast if any service is down
- Consider circuit breaker pattern for resilience
