# Route Service Plan

## Overview
Manages directed transport routes between locations with capacity constraints.

## Database Schema

```sql
CREATE TABLE routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    to_location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    min_shipment INTEGER NOT NULL CHECK (min_shipment > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_min_capacity CHECK (min_shipment <= capacity),
    CONSTRAINT unique_route UNIQUE (from_location_id, to_location_id)
);

CREATE INDEX idx_routes_from ON routes(from_location_id);
CREATE INDEX idx_routes_to ON routes(to_location_id);
```

## Valid Route Combinations
- PRODUCER -> WAREHOUSE
- WAREHOUSE -> RETAILER
- WAREHOUSE -> HOSPITAL

## API Endpoints

### POST /routes
Creates a new transport route.

**Request:**
```json
{
  "fromLocationId": "uuid",
  "toLocationId": "uuid",
  "capacity": number,
  "minShipment": number
}
```

**Response 201:**
```json
{
  "id": "uuid",
  "fromLocationId": "uuid",
  "toLocationId": "uuid",
  "capacity": number,
  "minShipment": number
}
```

**Errors:**
- 400: Missing or invalid fields
- 400: Invalid route combination
- 404: Location does not exist

### GET /routes
Returns all routes.

**Response 200:**
```json
[
  {
    "id": "uuid",
    "fromLocationId": "uuid",
    "toLocationId": "uuid",
    "capacity": number,
    "minShipment": number
  }
]
```

## gRPC Service

```protobuf
service RouteService {
  rpc GetRoute(GetRouteRequest) returns (RouteResponse);
  rpc GetRoutes(GetRoutesRequest) returns (RoutesResponse);
  rpc GetRoutesByLocation(GetRoutesByLocationRequest) returns (RoutesResponse);
  rpc GetRoutesToLocation(GetRoutesToLocationRequest) returns (RoutesResponse);
}
```

## Redis Events
- Publishes `route:created` on new route
- Publishes `route:capacity_updated` on capacity changes

## Directory Structure
```
services/route/
  cmd/
    main.go
  internal/
    domain/
      models.go
    repository/
      repository.go
    service/
      service.go
    handler/
      http.go
      grpc.go
    client/
      location_client.go
```

## Implementation Notes
- Validate both locations exist via gRPC to Location Service
- Validate route type combination is allowed
- minShipment must be less than or equal to capacity
- Routes are directed (from -> to)
