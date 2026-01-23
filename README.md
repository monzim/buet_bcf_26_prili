# FrostByte Logistics - Microservices Architecture

A robust cold-chain logistics management system built with Go microservices.

## Quick Start

```bash
# Clone and start all services
git clone https://github.com/monzim/buet_bcf_26_prili.git
cd buet_bcf_26_prili
docker compose up --build -d
```

The API gateway will be available at `http://localhost:8000`

## NOTE WE ALREADY DEPLOYED the whole system at https://api.bcf26.monzim.com. You can use this endpoint without running locally.

- health check: `https://api.bcf26.monzim.com/health`
- API docs: `https://api.bcf26.monzim.com/docs`
  Download the swagger.json from `server/swagger/swagger.json` and import it to Postman or any API client.

## Architecture

| Service    | Port | Description                                                   |
| ---------- | ---- | ------------------------------------------------------------- |
| Gateway    | 8000 | API routing and aggregation                                   |
| Location   | 8001 | Location management (PRODUCER, WAREHOUSE, RETAILER, HOSPITAL) |
| Product    | 8002 | Product management with temperature requirements              |
| Storage    | 8003 | Cold storage unit management                                  |
| Route      | 8004 | Transport route management                                    |
| Demand     | 8005 | Delivery demand management                                    |
| Validation | 8006 | Temperature and network feasibility validation                |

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
# Build individual service
cd server
go build ./services/<service>/cmd/main.go
```

## Testing

### Unit Tests

Run all unit tests from the server directory:

```bash
cd server
go test ./... -v
```

Run tests for a specific service:

```bash
# Location service tests
go test ./services/location/... -v

# Product service tests
go test ./services/product/... -v

# Storage service tests
go test ./services/storage/... -v

# Route service tests
go test ./services/route/... -v

# Demand service tests
go test ./services/demand/... -v

# Validation service tests
go test ./services/validation/... -v
```

Run tests with coverage:

```bash
go test ./... -v -cover
```

### Integration Tests

The test script covers all API endpoints with comprehensive scenarios:

**Data Creation:**

- `POST /locations` - Creates 9 locations (producers, warehouses, retailers, hospital)
- `POST /products` - Creates 4 products with temperature requirements
- `POST /storage-units` - Creates 5 storage units at warehouses
- `POST /routes` - Creates 9 routes between locations
- `POST /demands` - Creates demands for multiple dates

**Validation:**

- `POST /temps/validate` - Temperature compatibility checks (valid/invalid scenarios)
- `POST /network/validate` - Network feasibility checks including:
  - Feasible network (2026-01-16)
  - MAX_CAPACITY_VIOLATION (2026-01-17, 2026-01-18)
  - MIN_CAPACITY_VIOLATION (2026-01-19)

**Utility:**

- `GET /network/summary` - Network snapshot validation

**Error Handling:**

- Invalid location type (400 response)
- Missing required fields (400 response)
- Storage unit on non-warehouse location (400 response)

```bash
cd scripts
chmod +x test_apis.sh
./test_apis.sh

# Or test against deployed API
BASE_URL=https://api.bcf26.monzim.com ./test_apis.sh
```
