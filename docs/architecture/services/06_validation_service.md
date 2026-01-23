# Validation Service Plan

## Overview
Performs temperature compatibility and network feasibility validation for delivery plans.

## API Endpoints

### POST /temps/validate
Validates temperature compatibility for all demands on a given date.

**Logic:**
For each demand on the date:
1. Find warehouses that can supply the destination (via routes)
2. Check if product temperature range fits within at least one storage unit at those warehouses
3. If any demand has no compatible storage, validation fails

**Request:**
```json
{
  "date": "YYYY-MM-DD"
}
```

**Response 200 (Valid):**
```json
{
  "valid": true
}
```

**Response 200 (Invalid):**
```json
{
  "valid": false,
  "issues": [
    "Product X is temperature incompatible with storage at location Y for Z"
  ]
}
```

### POST /network/validate
Validates network feasibility considering capacity constraints.

**Logic:**
For each demand on the date, check:
1. Route max capacity is not exceeded
2. Route min shipment requirement is met
3. Storage unit max capacity is not exceeded

**Request:**
```json
{
  "date": "YYYY-MM-DD"
}
```

**Response 200 (Feasible):**
```json
{
  "feasible": true
}
```

**Response 200 (Infeasible):**
```json
{
  "feasible": false,
  "issues": ["MAX_CAPACITY_VIOLATION"]
}
```

or

```json
{
  "feasible": false,
  "issues": ["MIN_CAPACITY_VIOLATION"]
}
```

## Validation Algorithms

### Temperature Validation
```
for each demand on date:
  product = getProduct(demand.productId)
  routes_to_dest = getRoutesToLocation(demand.locationId)
  
  compatible = false
  for each route in routes_to_dest:
    warehouse = getLocation(route.fromLocationId)
    storage_units = getStorageUnitsByLocation(warehouse.id)
    
    for each unit in storage_units:
      if product.minTemp >= unit.minTemp AND product.maxTemp <= unit.maxTemp:
        compatible = true
        break
  
  if not compatible:
    add issue for this demand
```

### Network Validation
```
for each demand on date:
  routes_to_dest = getRoutesToLocation(demand.locationId)
  
  for each route:
    total_demand_via_route = sum of all demands using this route
    
    if total_demand_via_route > route.capacity:
      add MAX_CAPACITY_VIOLATION
    
    if min_demand_via_route < route.minShipment:
      add MIN_CAPACITY_VIOLATION

for each storage unit:
  total_stored = sum of products that need this storage (by temp range)
  
  if total_stored > unit.capacity:
    add MAX_CAPACITY_VIOLATION
```

## gRPC Clients
Consumes data from:
- Location Service
- Product Service
- Storage Service
- Route Service
- Demand Service

## Directory Structure
```
services/validation/
  cmd/
    main.go
  internal/
    service/
      temp_validator.go
      network_validator.go
    handler/
      http.go
    client/
      location_client.go
      product_client.go
      storage_client.go
      route_client.go
      demand_client.go
```

## Implementation Notes
- Stateless service, no owned database tables
- Aggregates data from all other services via gRPC
- Use Redis caching for frequently accessed data
- Consider background batch validation triggered by Redis events
