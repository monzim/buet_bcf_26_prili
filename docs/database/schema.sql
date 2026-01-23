-- ============================================================================
-- FrostByte Logistics - Cold-Chain Management System
-- Database Schema for PostgreSQL
-- ============================================================================
-- This schema defines the data model for managing cold-chain logistics,
-- including locations, products, storage units, routes, and delivery demands.
-- ============================================================================

-- Enable UUID extension (if not already enabled)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================================
-- TABLE: locations
-- Description: Stores all location types in the logistics network
-- Types: PRODUCER, WAREHOUSE, RETAILER, HOSPITAL
-- ============================================================================
CREATE TABLE IF NOT EXISTS locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('PRODUCER', 'WAREHOUSE', 'RETAILER', 'HOSPITAL')),
    city VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for faster lookups
CREATE INDEX IF NOT EXISTS idx_locations_type ON locations(type);
CREATE INDEX IF NOT EXISTS idx_locations_city ON locations(city);

-- ============================================================================
-- TABLE: products
-- Description: Stores products with temperature requirements for cold-chain
-- ============================================================================
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    min_temperature DECIMAL(5,2) NOT NULL,
    max_temperature DECIMAL(5,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Ensure min temp is always less than or equal to max temp
    CONSTRAINT chk_temp_range CHECK (min_temperature <= max_temperature)
);

-- Index for product name searches
CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);

-- ============================================================================
-- TABLE: storage_units
-- Description: Stores cold storage units at warehouse locations
-- Each unit has temperature capabilities and capacity limits
-- ============================================================================
CREATE TABLE IF NOT EXISTS storage_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    min_temperature DECIMAL(5,2) NOT NULL,
    max_temperature DECIMAL(5,2) NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Ensure valid temperature range
    CONSTRAINT chk_storage_temp_range CHECK (min_temperature <= max_temperature)
);

-- Index for location-based queries
CREATE INDEX IF NOT EXISTS idx_storage_units_location ON storage_units(location_id);

-- ============================================================================
-- TABLE: routes
-- Description: Stores directed transport routes between locations
-- Routes are one-way; reverse routes need separate entries
-- ============================================================================
CREATE TABLE IF NOT EXISTS routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    to_location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    min_shipment INTEGER NOT NULL CHECK (min_shipment > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Ensure minimum shipment doesn't exceed capacity
    CONSTRAINT chk_min_capacity CHECK (min_shipment <= capacity),
    
    -- Prevent duplicate routes between same locations
    CONSTRAINT unique_route UNIQUE (from_location_id, to_location_id)
);

-- Indexes for route queries
CREATE INDEX IF NOT EXISTS idx_routes_from ON routes(from_location_id);
CREATE INDEX IF NOT EXISTS idx_routes_to ON routes(to_location_id);

-- ============================================================================
-- TABLE: demands
-- Description: Stores delivery demands/commitments for products at locations
-- Tracks quantity requirements with date-based scheduling
-- ============================================================================
CREATE TABLE IF NOT EXISTS demands (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    min_quantity INTEGER NOT NULL CHECK (min_quantity > 0),
    max_quantity INTEGER NOT NULL CHECK (max_quantity > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Ensure min quantity doesn't exceed max quantity
    CONSTRAINT chk_quantity_range CHECK (min_quantity <= max_quantity)
);

-- Indexes for demand queries
CREATE INDEX IF NOT EXISTS idx_demands_location ON demands(location_id);
CREATE INDEX IF NOT EXISTS idx_demands_product ON demands(product_id);
CREATE INDEX IF NOT EXISTS idx_demands_date ON demands(date);

-- ============================================================================
-- TRIGGER FUNCTION: update_updated_at
-- Description: Automatically updates the updated_at timestamp on row changes
-- ============================================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply update trigger to all tables
CREATE TRIGGER update_locations_updated_at
    BEFORE UPDATE ON locations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_products_updated_at
    BEFORE UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_storage_units_updated_at
    BEFORE UPDATE ON storage_units
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_routes_updated_at
    BEFORE UPDATE ON routes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_demands_updated_at
    BEFORE UPDATE ON demands
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- END OF SCHEMA
-- ============================================================================
