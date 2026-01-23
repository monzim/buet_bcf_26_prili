# Location Service Plan

## Overview
Manages locations in the FrostByte Logistics network including producers, warehouses, retailers, and hospitals.

## Database Schema

```sql
CREATE TABLE locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('PRODUCER', 'WAREHOUSE', 'RETAILER', 'HOSPITAL')),
    city VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_locations_type ON locations(type);
CREATE INDEX idx_locations_city ON locations(city);
```

## API Endpoints

### POST /locations
Creates a new location.

**Request:**
```json
{
  "name": "string",
  "type": "PRODUCER | WAREHOUSE | RETAILER | HOSPITAL",
  "city": "string"
}
```

**Response 201:**
```json
{
  "id": "uuid",
  "name": "string",
  "type": "string",
  "city": "string"
}
```

**Errors:**
- 400: Missing or invalid fields

### GET /locations
Returns all locations.

**Response 200:**
```json
[
  {
    "id": "uuid",
    "name": "string",
    "type": "string",
    "city": "string"
  }
]
```

## gRPC Service

```protobuf
service LocationService {
  rpc GetLocation(GetLocationRequest) returns (LocationResponse);
  rpc GetLocations(GetLocationsRequest) returns (LocationsResponse);
  rpc GetLocationsByType(GetLocationsByTypeRequest) returns (LocationsResponse);
}
```

## Redis Events
- Publishes `location:created` on new location
- Publishes `location:updated` on location changes

## Directory Structure
```
services/location/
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
```

## Implementation Notes
- Validate type is one of the allowed values
- Name and city are required non-empty strings
- Use GORM AutoMigrate for schema
