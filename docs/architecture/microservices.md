# FrostByte Logistics Microservices Architecture

## Overview
This document describes the microservices architecture for the FrostByte Logistics cold-chain management system.

## Service List

| Service | Port | Description |
|---------|------|-------------|
| API Gateway | 8000 | External entry point, request routing |
| Location Service | 8001 | Location management (PRODUCER, WAREHOUSE, RETAILER, HOSPITAL) |
| Product Service | 8002 | Product management with temperature requirements |
| Storage Service | 8003 | Cold storage unit management |
| Route Service | 8004 | Transport route management |
| Demand Service | 8005 | Delivery demand/commitment management |
| Validation Service | 8006 | Temperature and network feasibility validation |

## Architecture Diagram

```
                    +------------------+
                    |   External API   |
                    |    Clients       |
                    +--------+---------+
                             |
                             v
                    +--------+---------+
                    |   API Gateway    |
                    |    (port 8000)   |
                    +--------+---------+
                             |
         +-------------------+-------------------+
         |         |         |         |         |
         v         v         v         v         v
    +--------+ +--------+ +--------+ +--------+ +--------+
    |Location| |Product | |Storage | | Route  | |Demand  |
    |Service | |Service | |Service | |Service | |Service |
    | :8001  | | :8002  | | :8003  | | :8004  | | :8005  |
    +---+----+ +---+----+ +---+----+ +---+----+ +---+----+
        |          |          |          |          |
        +----------+----------+----------+----------+
                             |
                    +--------v---------+
                    |   Validation     |
                    |   Service :8006  |
                    +------------------+
                             |
         +-------------------+-------------------+
         |                                       |
         v                                       v
    +----+-----+                          +------+------+
    | PostgreSQL|                          |    Redis    |
    +----------+                          +-------------+
```

## API Mapping

### Location APIs
- `POST /locations` -> Location Service
- `GET /locations` -> Location Service

### Product APIs
- `POST /products` -> Product Service
- `GET /products` -> Product Service

### Storage APIs
- `POST /storage-units` -> Storage Service
- `GET /storage-units` -> Storage Service

### Route APIs
- `POST /routes` -> Route Service
- `GET /routes` -> Route Service

### Demand APIs
- `POST /demands` -> Demand Service
- `GET /demands` -> Demand Service

### Validation APIs
- `POST /temps/validate` -> Validation Service
- `POST /network/validate` -> Validation Service

### Network APIs
- `GET /network/summary` -> Gateway (aggregates from all services)

## Database Schema Mapping

| Service | Tables |
|---------|--------|
| Location Service | locations |
| Product Service | products |
| Storage Service | storage_units |
| Route Service | routes |
| Demand Service | demands |
| Validation Service | None (stateless) |

## Communication Patterns

### Synchronous (gRPC)
- Storage Service -> Location Service (validate warehouse)
- Route Service -> Location Service (validate locations)
- Demand Service -> Location Service, Product Service (validate references)
- Validation Service -> All data services (fetch data for validation)

### Asynchronous (Redis Pub/Sub)
- Services publish events on data changes
- Validation Service can subscribe for cache invalidation

## Detailed Service Plans
- [Location Service](./services/01_location_service.md)
- [Product Service](./services/02_product_service.md)
- [Storage Service](./services/03_storage_service.md)
- [Route Service](./services/04_route_service.md)
- [Demand Service](./services/05_demand_service.md)
- [Validation Service](./services/06_validation_service.md)
- [API Gateway](./services/07_gateway_service.md)
