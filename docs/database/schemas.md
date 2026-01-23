# Database Schema Documentation

## Overview
PostgreSQL database schema for FrostByte Logistics cold-chain management system.

## Tables

### locations
Stores all location types in the logistics network.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier |
| name | VARCHAR(255) | NOT NULL | Location name |
| type | VARCHAR(50) | NOT NULL, CHECK | PRODUCER, WAREHOUSE, RETAILER, or HOSPITAL |
| city | VARCHAR(255) | NOT NULL | City name |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation time |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Last update time |

**Indexes:**
- `idx_locations_type` on (type)
- `idx_locations_city` on (city)

---

### products
Stores products with temperature requirements.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier |
| name | VARCHAR(255) | NOT NULL | Product name |
| min_temperature | DECIMAL(5,2) | NOT NULL | Minimum storage temperature |
| max_temperature | DECIMAL(5,2) | NOT NULL | Maximum storage temperature |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation time |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Last update time |

**Constraints:**
- `chk_temp_range`: min_temperature <= max_temperature

**Indexes:**
- `idx_products_name` on (name)

---

### storage_units
Stores cold storage units at warehouse locations.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier |
| location_id | UUID | NOT NULL, REFERENCES locations(id) | Warehouse location |
| min_temperature | DECIMAL(5,2) | NOT NULL | Minimum temperature capability |
| max_temperature | DECIMAL(5,2) | NOT NULL | Maximum temperature capability |
| capacity | INTEGER | NOT NULL, CHECK > 0 | Storage capacity |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation time |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Last update time |

**Constraints:**
- `chk_storage_temp_range`: min_temperature <= max_temperature

**Indexes:**
- `idx_storage_units_location` on (location_id)

---

### routes
Stores directed transport routes between locations.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier |
| from_location_id | UUID | NOT NULL, REFERENCES locations(id) | Source location |
| to_location_id | UUID | NOT NULL, REFERENCES locations(id) | Destination location |
| capacity | INTEGER | NOT NULL, CHECK > 0 | Maximum transport capacity |
| min_shipment | INTEGER | NOT NULL, CHECK > 0 | Minimum shipment requirement |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation time |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Last update time |

**Constraints:**
- `chk_min_capacity`: min_shipment <= capacity
- `unique_route`: UNIQUE (from_location_id, to_location_id)

**Indexes:**
- `idx_routes_from` on (from_location_id)
- `idx_routes_to` on (to_location_id)

---

### demands
Stores delivery demands/commitments.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier |
| location_id | UUID | NOT NULL, REFERENCES locations(id) | Destination location |
| product_id | UUID | NOT NULL, REFERENCES products(id) | Product to deliver |
| date | DATE | NOT NULL | Delivery date |
| min_quantity | INTEGER | NOT NULL, CHECK > 0 | Minimum quantity required |
| max_quantity | INTEGER | NOT NULL, CHECK > 0 | Maximum quantity acceptable |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation time |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Last update time |

**Constraints:**
- `chk_quantity_range`: min_quantity <= max_quantity

**Indexes:**
- `idx_demands_location` on (location_id)
- `idx_demands_product` on (product_id)
- `idx_demands_date` on (date)

---

## Entity Relationship Diagram

```
+-------------+       +---------------+
|  locations  |       |   products    |
+-------------+       +---------------+
| id (PK)     |       | id (PK)       |
| name        |       | name          |
| type        |       | min_temp      |
| city        |       | max_temp      |
+------+------+       +-------+-------+
       |                      |
       |                      |
+------v------+        +------v------+
|storage_units|        |   demands   |
+-------------+        +-------------+
| id (PK)     |        | id (PK)     |
| location_id |<-------| location_id |
| min_temp    |        | product_id  |-->products
| max_temp    |        | date        |
| capacity    |        | min_qty     |
+-------------+        | max_qty     |
                       +-------------+
       |
+------v------+
|   routes    |
+-------------+
| id (PK)     |
| from_loc_id |-->locations
| to_loc_id   |-->locations
| capacity    |
| min_shipment|
+-------------+
```
