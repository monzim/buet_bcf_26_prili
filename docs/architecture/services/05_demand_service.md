# Demand Service Plan

## Overview
Manages delivery demands (commitments) for products to specific locations on given dates.

## Database Schema

```sql
CREATE TABLE demands (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    min_quantity INTEGER NOT NULL CHECK (min_quantity > 0),
    max_quantity INTEGER NOT NULL CHECK (max_quantity > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_quantity_range CHECK (min_quantity <= max_quantity)
);

CREATE INDEX idx_demands_location ON demands(location_id);
CREATE INDEX idx_demands_product ON demands(product_id);
CREATE INDEX idx_demands_date ON demands(date);
```

## API Endpoints

### POST /demands
Creates a new delivery demand.

**Request:**
```json
{
  "locationId": "uuid",
  "productId": "uuid",
  "date": "YYYY-MM-DD",
  "minQuantity": number,
  "maxQuantity": number
}
```

**Response 201:**
```json
{
  "id": "uuid",
  "locationId": "uuid",
  "productId": "uuid",
  "date": "YYYY-MM-DD",
  "minQuantity": number,
  "maxQuantity": number
}
```

**Errors:**
- 400: Missing or invalid fields
- 404: Location or product does not exist

### GET /demands
Returns all demands.

**Response 200:**
```json
[
  {
    "id": "uuid",
    "locationId": "uuid",
    "productId": "uuid",
    "date": "YYYY-MM-DD",
    "minQuantity": number,
    "maxQuantity": number
  }
]
```

## gRPC Service

```protobuf
service DemandService {
  rpc GetDemand(GetDemandRequest) returns (DemandResponse);
  rpc GetDemands(GetDemandsRequest) returns (DemandsResponse);
  rpc GetDemandsByDate(GetDemandsByDateRequest) returns (DemandsResponse);
  rpc GetDemandsByLocation(GetDemandsByLocationRequest) returns (DemandsResponse);
}
```

## Redis Events
- Publishes `demand:created` on new demand
- Publishes `demand:updated` on demand changes

## Directory Structure
```
services/demand/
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
      product_client.go
```

## Implementation Notes
- Validate location exists via gRPC to Location Service
- Validate product exists via gRPC to Product Service
- Date format must be YYYY-MM-DD
- minQuantity must be less than or equal to maxQuantity
