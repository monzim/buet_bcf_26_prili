# Database Schema Documentation

## Overview

This document describes the PostgreSQL database schema for the **FrostByte Logistics** cold-chain management system. The database is designed to support efficient management of temperature-sensitive product logistics across a network of producers, warehouses, retailers, and hospitals.

## Database Design Principles

### Core Concepts

1. **UUID Primary Keys**: All tables use UUID as primary keys for distributed system compatibility and security
2. **Soft Deletion Ready**: Timestamps (`created_at`, `updated_at`) support audit trails
3. **Referential Integrity**: Foreign keys with `ON DELETE CASCADE` ensure data consistency
4. **Constraint Validation**: Business rules enforced at database level via CHECK constraints
5. **Optimized Queries**: Strategic indexes on frequently queried columns

### Technology Stack

| Component       | Technology                  |
| --------------- | --------------------------- |
| Database        | PostgreSQL 15+              |
| UUID Generation | pgcrypto extension          |
| Timestamps      | Native PostgreSQL TIMESTAMP |

## Schema File

The complete SQL schema is available at: [`schema.sql`](./schema.sql)

---

## Tables Overview

| Table           | Description                                                 | Key Relationships                         |
| --------------- | ----------------------------------------------------------- | ----------------------------------------- |
| `locations`     | Network nodes (producers, warehouses, retailers, hospitals) | Parent for storage_units, routes, demands |
| `products`      | Temperature-sensitive products                              | Referenced by demands                     |
| `storage_units` | Cold storage facilities at warehouses                       | Belongs to locations                      |
| `routes`        | Directed transport paths between locations                  | Links two locations                       |
| `demands`       | Delivery requirements with quantity ranges                  | Links locations and products              |

---

## Table Definitions

### locations

Stores all location types in the logistics network.

| Column     | Type         | Constraints                            | Description                                |
| ---------- | ------------ | -------------------------------------- | ------------------------------------------ |
| id         | UUID         | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier                          |
| name       | VARCHAR(255) | NOT NULL                               | Location name                              |
| type       | VARCHAR(50)  | NOT NULL, CHECK                        | PRODUCER, WAREHOUSE, RETAILER, or HOSPITAL |
| city       | VARCHAR(255) | NOT NULL                               | City name                                  |
| created_at | TIMESTAMP    | DEFAULT CURRENT_TIMESTAMP              | Record creation time                       |
| updated_at | TIMESTAMP    | DEFAULT CURRENT_TIMESTAMP              | Last update time                           |

**Location Types:**

- `PRODUCER` - Origin points for products (farms, manufacturers)
- `WAREHOUSE` - Storage and distribution centers
- `RETAILER` - End-point retail stores
- `HOSPITAL` - Medical facilities requiring cold-chain products

**Indexes:**

- `idx_locations_type` on (type) - Filter by location category
- `idx_locations_city` on (city) - Geographic queries

---

### products

Stores products with temperature requirements for cold-chain compliance.

| Column          | Type         | Constraints                            | Description                           |
| --------------- | ------------ | -------------------------------------- | ------------------------------------- |
| id              | UUID         | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier                     |
| name            | VARCHAR(255) | NOT NULL                               | Product name                          |
| min_temperature | DECIMAL(5,2) | NOT NULL                               | Minimum safe storage temperature (°C) |
| max_temperature | DECIMAL(5,2) | NOT NULL                               | Maximum safe storage temperature (°C) |
| created_at      | TIMESTAMP    | DEFAULT CURRENT_TIMESTAMP              | Record creation time                  |
| updated_at      | TIMESTAMP    | DEFAULT CURRENT_TIMESTAMP              | Last update time                      |

**Constraints:**

- `chk_temp_range`: Ensures min_temperature ≤ max_temperature

**Indexes:**

- `idx_products_name` on (name) - Product search optimization

---

### storage_units

Stores cold storage units at warehouse locations with temperature and capacity specifications.

| Column          | Type         | Constraints                            | Description                         |
| --------------- | ------------ | -------------------------------------- | ----------------------------------- |
| id              | UUID         | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier                   |
| location_id     | UUID         | NOT NULL, FK → locations(id)           | Parent warehouse location           |
| min_temperature | DECIMAL(5,2) | NOT NULL                               | Minimum temperature capability (°C) |
| max_temperature | DECIMAL(5,2) | NOT NULL                               | Maximum temperature capability (°C) |
| capacity        | INTEGER      | NOT NULL, CHECK > 0                    | Storage capacity (units)            |
| created_at      | TIMESTAMP    | DEFAULT CURRENT_TIMESTAMP              | Record creation time                |
| updated_at      | TIMESTAMP    | DEFAULT CURRENT_TIMESTAMP              | Last update time                    |

**Constraints:**

- `chk_storage_temp_range`: Ensures min_temperature ≤ max_temperature

**Indexes:**

- `idx_storage_units_location` on (location_id) - Find units by warehouse

---

### routes

Stores directed transport routes between locations. Routes are **unidirectional**; bidirectional transport requires two route entries.

| Column           | Type      | Constraints                            | Description                        |
| ---------------- | --------- | -------------------------------------- | ---------------------------------- |
| id               | UUID      | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier                  |
| from_location_id | UUID      | NOT NULL, FK → locations(id)           | Source location                    |
| to_location_id   | UUID      | NOT NULL, FK → locations(id)           | Destination location               |
| capacity         | INTEGER   | NOT NULL, CHECK > 0                    | Maximum transport capacity (units) |
| min_shipment     | INTEGER   | NOT NULL, CHECK > 0                    | Minimum shipment size (units)      |
| created_at       | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP              | Record creation time               |
| updated_at       | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP              | Last update time                   |

**Constraints:**

- `chk_min_capacity`: Ensures min_shipment ≤ capacity
- `unique_route`: Prevents duplicate routes between same location pairs

**Indexes:**

- `idx_routes_from` on (from_location_id) - Outbound route queries
- `idx_routes_to` on (to_location_id) - Inbound route queries

---

### demands

Stores delivery demands/commitments with quantity ranges for flexible fulfillment.

| Column       | Type      | Constraints                            | Description                 |
| ------------ | --------- | -------------------------------------- | --------------------------- |
| id           | UUID      | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier           |
| location_id  | UUID      | NOT NULL, FK → locations(id)           | Delivery destination        |
| product_id   | UUID      | NOT NULL, FK → products(id)            | Product required            |
| date         | DATE      | NOT NULL                               | Required delivery date      |
| min_quantity | INTEGER   | NOT NULL, CHECK > 0                    | Minimum acceptable quantity |
| max_quantity | INTEGER   | NOT NULL, CHECK > 0                    | Maximum acceptable quantity |
| created_at   | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP              | Record creation time        |
| updated_at   | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP              | Last update time            |

**Constraints:**

- `chk_quantity_range`: Ensures min_quantity ≤ max_quantity

**Indexes:**

- `idx_demands_location` on (location_id) - Demands by destination
- `idx_demands_product` on (product_id) - Demands by product
- `idx_demands_date` on (date) - Date-based scheduling queries

---

## Entity Relationship Diagram

```
┌─────────────────┐                    ┌─────────────────┐
│    locations    │                    │    products     │
├─────────────────┤                    ├─────────────────┤
│ id (PK)         │                    │ id (PK)         │
│ name            │                    │ name            │
│ type            │                    │ min_temperature │
│ city            │                    │ max_temperature │
│ created_at      │                    │ created_at      │
│ updated_at      │                    │ updated_at      │
└────────┬────────┘                    └────────┬────────┘
         │                                      │
         │ 1:N                                  │ 1:N
         │                                      │
         ▼                                      │
┌─────────────────┐                             │
│  storage_units  │                             │
├─────────────────┤                             │
│ id (PK)         │                             │
│ location_id(FK) │─────┐                       │
│ min_temperature │     │                       │
│ max_temperature │     │                       │
│ capacity        │     │                       │
└─────────────────┘     │                       │
                        │                       │
         ┌──────────────┴───────────────────────┤
         │                                      │
         │ N:1                           N:1    │
         ▼                                      ▼
┌─────────────────┐                    ┌─────────────────┐
│     routes      │                    │     demands     │
├─────────────────┤                    ├─────────────────┤
│ id (PK)         │                    │ id (PK)         │
│ from_loc_id(FK) │──► locations       │ location_id(FK) │──► locations
│ to_loc_id (FK)  │──► locations       │ product_id (FK) │──► products
│ capacity        │                    │ date            │
│ min_shipment    │                    │ min_quantity    │
└─────────────────┘                    │ max_quantity    │
                                       └─────────────────┘
```

---

## Key Features

### Automatic Timestamp Updates

The schema includes triggers that automatically update the `updated_at` column whenever a row is modified.

### Cascading Deletes

All foreign keys use `ON DELETE CASCADE` to maintain referential integrity when parent records are removed.

### Temperature Validation

Both products and storage units validate that minimum temperatures don't exceed maximum temperatures at the database level.

### Route Uniqueness

The `unique_route` constraint prevents duplicate transport routes between the same pair of locations.

---

## Usage Notes

1. **Location Types**: Always use uppercase values: `PRODUCER`, `WAREHOUSE`, `RETAILER`, `HOSPITAL`
2. **Temperature Units**: All temperatures are stored in Celsius (°C)
3. **Capacity Units**: Storage and route capacities represent discrete product units
4. **Date Format**: Use ISO 8601 date format (YYYY-MM-DD) for the demands date field
