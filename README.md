# FrostByte Logistics - Microservices Architecture

A robust cold-chain logistics management system built with Go microservices.

## Quick Start

```bash
# Clone and start all services
git clone <repository-url>
docker compose up --build -d
```

The API gateway will be available at `http://localhost:8000`

## Architecture

| Service | Port | Description |
|---------|------|-------------|
| Gateway | 8000 | API routing and aggregation |
| Location | 8001 | Location management (PRODUCER, WAREHOUSE, RETAILER, HOSPITAL) |
| Product | 8002 | Product management with temperature requirements |
| Storage | 8003 | Cold storage unit management |
| Route | 8004 | Transport route management |
| Demand | 8005 | Delivery demand management |
| Validation | 8006 | Temperature and network feasibility validation |

## API Endpoints

### Locations
- `POST /locations` - Create location
- `GET /locations` - List locations

### Products
- `POST /products` - Create product
- `GET /products` - List products

### Storage Units
- `POST /storage-units` - Create storage unit
- `GET /storage-units` - List storage units

### Routes
- `POST /routes` - Create route
- `GET /routes` - List routes

### Demands
- `POST /demands` - Create demand
- `GET /demands` - List demands

### Validation
- `POST /temps/validate` - Temperature compatibility check
- `POST /network/validate` - Network feasibility check

### Utility
- `GET /network/summary` - Complete network snapshot
- `GET /health` - Service health status

## Technology Stack

- **Language**: Go 1.23
- **Framework**: Gin
- **Database**: PostgreSQL 16 with GORM
- **Cache/Queue**: Redis 7
- **Container**: Docker with Compose

## Project Structure

```
.
├── database/
│   └── init.sql              # Database schema
├── docs/
│   ├── architecture/         # Microservices documentation
│   └── database/             # Schema documentation
├── server/
│   ├── services/
│   │   ├── gateway/          # API Gateway
│   │   ├── location/         # Location Service
│   │   ├── product/          # Product Service
│   │   ├── storage/          # Storage Service
│   │   ├── route/            # Route Service
│   │   ├── demand/           # Demand Service
│   │   └── validation/       # Validation Service
│   ├── shared/               # Shared packages
│   └── tests/                # Unit tests
├── docker-compose.yaml
└── .github/workflows/        # CI/CD
```

## Development

```bash
# Run tests
cd server
go test ./... -v

# Build individual service
go build ./services/<service>/cmd/main.go
```

## Testing

The system includes unit tests for critical APIs:
- `POST /locations` - All success and error scenarios
- `POST /network/validate` - Feasibility validation scenarios

```bash
cd server
go test ./tests/... -v
```
