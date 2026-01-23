# Storage Service Plan

## Overview
Manages cold storage units at warehouse locations with temperature ranges and capacity limits.

## Database Schema

```sql
CREATE TABLE storage_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    min_temperature DECIMAL(5,2) NOT NULL,
    max_temperature DECIMAL(5,2) NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_storage_temp_range CHECK (min_temperature <= max_temperature)
);

CREATE INDEX idx_storage_units_location ON storage_units(location_id);
```

## API Endpoints

### POST /storage-units
Creates a new storage unit at a warehouse.

**Request:**
```json
{
  "locationId": "uuid",
  "minTemperature": number,
  "maxTemperature": number,
  "capacity": number
}
```

**Response 201:**
```json
{
  "id": "uuid",
  "locationId": "uuid",
  "minTemperature": number,
  "maxTemperature": number,
  "capacity": number
}
```

**Errors:**
- 400: Missing or invalid fields
- 400: Location is not a WAREHOUSE
- 404: Location does not exist

### GET /storage-units
Returns all storage units.

**Response 200:**
```json
[
  {
    "id": "uuid",
    "locationId": "uuid",
    "minTemperature": number,
    "maxTemperature": number,
    "capacity": number
  }
]
```

## gRPC Service

```protobuf
service StorageService {
  rpc GetStorageUnit(GetStorageUnitRequest) returns (StorageUnitResponse);
  rpc GetStorageUnits(GetStorageUnitsRequest) returns (StorageUnitsResponse);
  rpc GetStorageUnitsByLocation(GetStorageUnitsByLocationRequest) returns (StorageUnitsResponse);
}
```

## Redis Events
- Publishes `storage:created` on new storage unit
- Publishes `storage:capacity_updated` on capacity changes

## Directory Structure
```
services/storage/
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
- Validate location exists and is type WAREHOUSE via gRPC to Location Service
- One warehouse can have multiple storage units with different temperature ranges
- Capacity must be positive integer
