# Product Service Plan

## Overview
Manages products with temperature requirements for cold-chain logistics.

## Database Schema

```sql
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    min_temperature DECIMAL(5,2) NOT NULL,
    max_temperature DECIMAL(5,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_temp_range CHECK (min_temperature <= max_temperature)
);

CREATE INDEX idx_products_name ON products(name);
```

## API Endpoints

### POST /products
Creates a new product.

**Request:**
```json
{
  "name": "string",
  "minTemperature": number,
  "maxTemperature": number
}
```

**Response 201:**
```json
{
  "id": "uuid",
  "name": "string",
  "minTemperature": number,
  "maxTemperature": number
}
```

**Errors:**
- 400: Missing or invalid fields
- 400: minTemperature > maxTemperature

### GET /products
Returns all products.

**Response 200:**
```json
[
  {
    "id": "uuid",
    "name": "string",
    "minTemperature": number,
    "maxTemperature": number
  }
]
```

## gRPC Service

```protobuf
service ProductService {
  rpc GetProduct(GetProductRequest) returns (ProductResponse);
  rpc GetProducts(GetProductsRequest) returns (ProductsResponse);
}
```

## Redis Events
- Publishes `product:created` on new product

## Directory Structure
```
services/product/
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
- Temperature values support decimal precision
- Validate minTemperature <= maxTemperature
- Cache products in Redis for validation service queries
