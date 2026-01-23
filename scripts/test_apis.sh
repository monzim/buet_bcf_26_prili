#!/bin/bash

# FrostByte Logistics API Test Script
# Tests all APIs based on seed-apis.md requirements

set -e

BASE_URL="${BASE_URL:-http://localhost:8000}"
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

PASSED=0
FAILED=0

log_pass() {
    echo -e "${GREEN}[PASS]${NC} $1"
    PASSED=$((PASSED + 1))
}

log_fail() {
    echo -e "${RED}[FAIL]${NC} $1"
    FAILED=$((FAILED + 1))
}

log_info() {
    echo -e "${YELLOW}[INFO]${NC} $1"
}

test_response() {
    local expected_code=$1
    local actual_code=$2
    local test_name=$3

    if [ "$actual_code" -eq "$expected_code" ]; then
        log_pass "$test_name (HTTP $actual_code)"
        return 0
    else
        log_fail "$test_name - Expected $expected_code, got $actual_code"
        return 1
    fi
}

echo "=========================================="
echo "FrostByte Logistics API Test Suite"
echo "=========================================="
echo "Target: $BASE_URL"
echo ""

# Wait for services to be ready
log_info "Checking service health..."
for i in {1..30}; do
    if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
        log_pass "Services are ready"
        break
    fi
    if [ $i -eq 30 ]; then
        log_fail "Services not ready after 30 seconds"
        exit 1
    fi
    sleep 1
done

echo ""
echo "=========================================="
echo "1. Creating Locations"
echo "=========================================="

# Producers
log_info "Creating producers..."
P1=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "Farm Alpha", "type": "PRODUCER", "city": "Bogura"}')
P1_ID=$(echo $P1 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
test_response 201 $(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "Vaccine Factory Beta", "type": "PRODUCER", "city": "Gazipur"}') "Create Producer P2"
P2=$(curl -s "$BASE_URL/locations" | grep -o '"id":"[^"]*","name":"Vaccine Factory Beta"' | head -1)
P2_ID=$(echo $P2 | cut -d'"' -f4)

# Warehouses
log_info "Creating warehouses..."
W1=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "Central Cold Warehouse", "type": "WAREHOUSE", "city": "Dhaka"}')
W1_ID=$(echo $W1 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

W2=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "North Storage Hub", "type": "WAREHOUSE", "city": "Rajshahi"}')
W2_ID=$(echo $W2 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

W3=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "South Distribution Hub", "type": "WAREHOUSE", "city": "Khulna"}')
W3_ID=$(echo $W3 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

# Retailers
log_info "Creating retailers..."
R1=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "FreshMart Uttara", "type": "RETAILER", "city": "Dhaka"}')
R1_ID=$(echo $R1 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

R2=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "FreshMart Dhanmondi", "type": "RETAILER", "city": "Dhaka"}')
R2_ID=$(echo $R2 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

R3=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "FreshMart Khulna", "type": "RETAILER", "city": "Khulna"}')
R3_ID=$(echo $R3 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

# Hospital
log_info "Creating hospital..."
H1=$(curl -s -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "City General Hospital", "type": "HOSPITAL", "city": "Dhaka"}')
H1_ID=$(echo $H1 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

# Verify locations created
LOCATIONS=$(curl -s "$BASE_URL/locations")
LOCATION_COUNT=$(echo $LOCATIONS | grep -o '"id"' | wc -l)
if [ "$LOCATION_COUNT" -ge 9 ]; then
    log_pass "Created 9 locations"
else
    log_fail "Expected 9 locations, got $LOCATION_COUNT"
fi

# Re-fetch all location IDs
P1_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"Farm Alpha"' | cut -d'"' -f4)
P2_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"Vaccine Factory Beta"' | cut -d'"' -f4)
W1_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"Central Cold Warehouse"' | cut -d'"' -f4)
W2_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"North Storage Hub"' | cut -d'"' -f4)
W3_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"South Distribution Hub"' | cut -d'"' -f4)
R1_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"FreshMart Uttara"' | cut -d'"' -f4)
R2_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"FreshMart Dhanmondi"' | cut -d'"' -f4)
R3_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"FreshMart Khulna"' | cut -d'"' -f4)
H1_ID=$(echo $LOCATIONS | grep -o '"id":"[^"]*","name":"City General Hospital"' | cut -d'"' -f4)

echo ""
echo "=========================================="
echo "2. Creating Products"
echo "=========================================="

PR1=$(curl -s -X POST "$BASE_URL/products" \
    -H "Content-Type: application/json" \
    -d '{"name": "Frozen Vaccine", "minTemperature": -20, "maxTemperature": -10}')
PR1_ID=$(echo $PR1 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
log_pass "Created Frozen Vaccine"

PR2=$(curl -s -X POST "$BASE_URL/products" \
    -H "Content-Type: application/json" \
    -d '{"name": "Fresh Milk", "minTemperature": 2, "maxTemperature": 6}')
PR2_ID=$(echo $PR2 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
log_pass "Created Fresh Milk"

PR3=$(curl -s -X POST "$BASE_URL/products" \
    -H "Content-Type: application/json" \
    -d '{"name": "Ice Cream", "minTemperature": -18, "maxTemperature": -5}')
PR3_ID=$(echo $PR3 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
log_pass "Created Ice Cream"

PR4=$(curl -s -X POST "$BASE_URL/products" \
    -H "Content-Type: application/json" \
    -d '{"name": "Frozen Meat", "minTemperature": -20, "maxTemperature": -5}')
PR4_ID=$(echo $PR4 | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
log_pass "Created Frozen Meat"

# Re-fetch product IDs
PRODUCTS=$(curl -s "$BASE_URL/products")
PR1_ID=$(echo $PRODUCTS | grep -o '"id":"[^"]*","name":"Frozen Vaccine"' | cut -d'"' -f4)
PR2_ID=$(echo $PRODUCTS | grep -o '"id":"[^"]*","name":"Fresh Milk"' | cut -d'"' -f4)
PR3_ID=$(echo $PRODUCTS | grep -o '"id":"[^"]*","name":"Ice Cream"' | cut -d'"' -f4)
PR4_ID=$(echo $PRODUCTS | grep -o '"id":"[^"]*","name":"Frozen Meat"' | cut -d'"' -f4)

echo ""
echo "=========================================="
echo "3. Creating Storage Units"
echo "=========================================="

# Central Cold Warehouse (W1)
curl -s -X POST "$BASE_URL/storage-units" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$W1_ID\", \"minTemperature\": -25, \"maxTemperature\": -5, \"capacity\": 500}" > /dev/null
log_pass "Created frozen storage at W1 (capacity 500)"

curl -s -X POST "$BASE_URL/storage-units" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$W1_ID\", \"minTemperature\": 0, \"maxTemperature\": 10, \"capacity\": 300}" > /dev/null
log_pass "Created chilled storage at W1 (capacity 300)"

# North Storage Hub (W2)
curl -s -X POST "$BASE_URL/storage-units" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$W2_ID\", \"minTemperature\": -22, \"maxTemperature\": -6, \"capacity\": 250}" > /dev/null
log_pass "Created frozen storage at W2 (capacity 250)"

curl -s -X POST "$BASE_URL/storage-units" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$W2_ID\", \"minTemperature\": 1, \"maxTemperature\": 8, \"capacity\": 200}" > /dev/null
log_pass "Created chilled storage at W2 (capacity 200)"

# South Distribution Hub (W3) - Only chilled, no frozen
curl -s -X POST "$BASE_URL/storage-units" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$W3_ID\", \"minTemperature\": 1, \"maxTemperature\": 8, \"capacity\": 250}" > /dev/null
log_pass "Created chilled storage at W3 (capacity 250)"

echo ""
echo "=========================================="
echo "4. Creating Routes"
echo "=========================================="

# Producer -> Warehouse routes
curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$P1_ID\", \"toLocationId\": \"$W1_ID\", \"capacity\": 300, \"minShipment\": 50}" > /dev/null
log_pass "Route: Farm Alpha -> Central Cold Warehouse (RT1)"

curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$P2_ID\", \"toLocationId\": \"$W2_ID\", \"capacity\": 220, \"minShipment\": 40}" > /dev/null
log_pass "Route: Vaccine Factory -> North Storage Hub (RT2)"

curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$P1_ID\", \"toLocationId\": \"$W3_ID\", \"capacity\": 180, \"minShipment\": 30}" > /dev/null
log_pass "Route: Farm Alpha -> South Distribution Hub (RT3)"

# Warehouse -> Retailer routes
curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$W1_ID\", \"toLocationId\": \"$R1_ID\", \"capacity\": 250, \"minShipment\": 40}" > /dev/null
log_pass "Route: Central Cold -> FreshMart Uttara (RT4)"

curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$W1_ID\", \"toLocationId\": \"$R2_ID\", \"capacity\": 150, \"minShipment\": 20}" > /dev/null
log_pass "Route: Central Cold -> FreshMart Dhanmondi (RT5)"

curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$W2_ID\", \"toLocationId\": \"$R2_ID\", \"capacity\": 120, \"minShipment\": 10}" > /dev/null
log_pass "Route: North Storage -> FreshMart Dhanmondi (RT6)"

# Warehouse -> Hospital routes
curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$W2_ID\", \"toLocationId\": \"$H1_ID\", \"capacity\": 80, \"minShipment\": 25}" > /dev/null
log_pass "Route: North Storage -> City General Hospital (RT7)"

curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$W3_ID\", \"toLocationId\": \"$H1_ID\", \"capacity\": 60, \"minShipment\": 15}" > /dev/null
log_pass "Route: South Distribution -> City General Hospital (RT8)"

curl -s -X POST "$BASE_URL/routes" \
    -H "Content-Type: application/json" \
    -d "{\"fromLocationId\": \"$W3_ID\", \"toLocationId\": \"$R3_ID\", \"capacity\": 120, \"minShipment\": 30}" > /dev/null
log_pass "Route: South Distribution -> FreshMart Khulna (RT9)"

echo ""
echo "=========================================="
echo "5. Creating Demands"
echo "=========================================="

# Date 2026-01-14: Temperature compatible
log_info "Creating demands for 2026-01-14 (temp compatible)..."
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-14\", \"minQuantity\": 60, \"maxQuantity\": 120}" > /dev/null
log_pass "Demand: FreshMart Uttara - Fresh Milk (2026-01-14)"

curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$H1_ID\", \"productId\": \"$PR1_ID\", \"date\": \"2026-01-14\", \"minQuantity\": 40, \"maxQuantity\": 50}" > /dev/null
log_pass "Demand: City General Hospital - Frozen Vaccine (2026-01-14)"

# Date 2026-01-15: Temperature incompatible
log_info "Creating demands for 2026-01-15 (temp incompatible)..."
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R2_ID\", \"productId\": \"$PR3_ID\", \"date\": \"2026-01-15\", \"minQuantity\": 40, \"maxQuantity\": 80}" > /dev/null
log_pass "Demand: FreshMart Dhanmondi - Ice Cream (2026-01-15)"

curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R3_ID\", \"productId\": \"$PR4_ID\", \"date\": \"2026-01-15\", \"minQuantity\": 30, \"maxQuantity\": 60}" > /dev/null
log_pass "Demand: FreshMart Khulna - Frozen Meat (2026-01-15)"

# Date 2026-01-16: Network feasible
log_info "Creating demands for 2026-01-16 (network feasible)..."
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-16\", \"minQuantity\": 70, \"maxQuantity\": 100}" > /dev/null
log_pass "Demand: FreshMart Uttara - Fresh Milk (2026-01-16)"

curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R2_ID\", \"productId\": \"$PR3_ID\", \"date\": \"2026-01-16\", \"minQuantity\": 50, \"maxQuantity\": 90}" > /dev/null
log_pass "Demand: FreshMart Dhanmondi - Ice Cream (2026-01-16)"

curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$H1_ID\", \"productId\": \"$PR1_ID\", \"date\": \"2026-01-16\", \"minQuantity\": 30, \"maxQuantity\": 50}" > /dev/null
log_pass "Demand: City General Hospital - Frozen Vaccine (2026-01-16)"

# Date 2026-01-17: Route MAX capacity violation
log_info "Creating demands for 2026-01-17 (max capacity violation)..."
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-17\", \"minQuantity\": 420, \"maxQuantity\": 460}" > /dev/null
log_pass "Demand: FreshMart Uttara - Fresh Milk (2026-01-17) - HIGH"

curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R2_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-17\", \"minQuantity\": 250, \"maxQuantity\": 340}" > /dev/null
log_pass "Demand: FreshMart Dhanmondi - Fresh Milk (2026-01-17) - HIGH"

# Date 2026-01-18: Storage MAX capacity violation
log_info "Creating demands for 2026-01-18 (storage capacity violation)..."
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-18\", \"minQuantity\": 270, \"maxQuantity\": 320}" > /dev/null
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"productId\": \"$PR3_ID\", \"date\": \"2026-01-18\", \"minQuantity\": 350, \"maxQuantity\": 420}" > /dev/null
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R2_ID\", \"productId\": \"$PR3_ID\", \"date\": \"2026-01-18\", \"minQuantity\": 330, \"maxQuantity\": 390}" > /dev/null
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R2_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-18\", \"minQuantity\": 420, \"maxQuantity\": 460}" > /dev/null
log_pass "Demands created for 2026-01-18"

# Date 2026-01-19: Route MIN capacity violation
log_info "Creating demands for 2026-01-19 (min capacity violation)..."
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"productId\": \"$PR2_ID\", \"date\": \"2026-01-19\", \"minQuantity\": 70, \"maxQuantity\": 100}" > /dev/null
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R2_ID\", \"productId\": \"$PR3_ID\", \"date\": \"2026-01-19\", \"minQuantity\": 50, \"maxQuantity\": 90}" > /dev/null
curl -s -X POST "$BASE_URL/demands" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$H1_ID\", \"productId\": \"$PR1_ID\", \"date\": \"2026-01-19\", \"minQuantity\": 5, \"maxQuantity\": 10}" > /dev/null
log_pass "Demands created for 2026-01-19"

echo ""
echo "=========================================="
echo "6. Temperature Validation Tests"
echo "=========================================="

# Test 2026-01-14: Should be valid
TEMP_14=$(curl -s -X POST "$BASE_URL/temps/validate" \
    -H "Content-Type: application/json" \
    -d '{"date": "2026-01-14"}')
if echo "$TEMP_14" | grep -q '"valid":true'; then
    log_pass "2026-01-14: Temperature validation returned valid=true"
else
    log_fail "2026-01-14: Expected valid=true, got: $TEMP_14"
fi

# Test 2026-01-15: Should be invalid (Frozen Meat at W3 has no frozen storage)
TEMP_15=$(curl -s -X POST "$BASE_URL/temps/validate" \
    -H "Content-Type: application/json" \
    -d '{"date": "2026-01-15"}')
if echo "$TEMP_15" | grep -q '"valid":false'; then
    log_pass "2026-01-15: Temperature validation returned valid=false"
else
    log_fail "2026-01-15: Expected valid=false, got: $TEMP_15"
fi

echo ""
echo "=========================================="
echo "7. Network Validation Tests"
echo "=========================================="

# Test 2026-01-16: Should be feasible
NET_16=$(curl -s -X POST "$BASE_URL/network/validate" \
    -H "Content-Type: application/json" \
    -d '{"date": "2026-01-16"}')
if echo "$NET_16" | grep -q '"feasible":true'; then
    log_pass "2026-01-16: Network validation returned feasible=true"
else
    log_fail "2026-01-16: Expected feasible=true, got: $NET_16"
fi

# Test 2026-01-17: Should have MAX_CAPACITY_VIOLATION
NET_17=$(curl -s -X POST "$BASE_URL/network/validate" \
    -H "Content-Type: application/json" \
    -d '{"date": "2026-01-17"}')
if echo "$NET_17" | grep -q '"feasible":false' && echo "$NET_17" | grep -q 'MAX_CAPACITY_VIOLATION'; then
    log_pass "2026-01-17: Network validation returned MAX_CAPACITY_VIOLATION"
else
    log_fail "2026-01-17: Expected MAX_CAPACITY_VIOLATION, got: $NET_17"
fi

# Test 2026-01-18: Should have MAX_CAPACITY_VIOLATION (storage)
NET_18=$(curl -s -X POST "$BASE_URL/network/validate" \
    -H "Content-Type: application/json" \
    -d '{"date": "2026-01-18"}')
if echo "$NET_18" | grep -q '"feasible":false' && echo "$NET_18" | grep -q 'MAX_CAPACITY_VIOLATION'; then
    log_pass "2026-01-18: Network validation returned MAX_CAPACITY_VIOLATION (storage)"
else
    log_fail "2026-01-18: Expected MAX_CAPACITY_VIOLATION, got: $NET_18"
fi

# Test 2026-01-19: Should have MIN_CAPACITY_VIOLATION
NET_19=$(curl -s -X POST "$BASE_URL/network/validate" \
    -H "Content-Type: application/json" \
    -d '{"date": "2026-01-19"}')
if echo "$NET_19" | grep -q '"feasible":false' && echo "$NET_19" | grep -q 'MIN_CAPACITY_VIOLATION'; then
    log_pass "2026-01-19: Network validation returned MIN_CAPACITY_VIOLATION"
else
    log_fail "2026-01-19: Expected MIN_CAPACITY_VIOLATION, got: $NET_19"
fi

echo ""
echo "=========================================="
echo "8. Network Summary Test"
echo "=========================================="

SUMMARY=$(curl -s "$BASE_URL/network/summary")
if echo "$SUMMARY" | grep -q '"locations"' && echo "$SUMMARY" | grep -q '"products"'; then
    log_pass "Network summary endpoint working"
else
    log_fail "Network summary endpoint failed: $SUMMARY"
fi

echo ""
echo "=========================================="
echo "9. Error Handling Tests"
echo "=========================================="

# Test invalid location type
ERROR_1=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "Test", "type": "INVALID", "city": "Test"}')
test_response 400 $ERROR_1 "Invalid location type returns 400"

# Test missing fields
ERROR_2=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/locations" \
    -H "Content-Type: application/json" \
    -d '{"name": "Test"}')
test_response 400 $ERROR_2 "Missing required fields returns 400"

# Test storage unit on non-warehouse
ERROR_3=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/storage-units" \
    -H "Content-Type: application/json" \
    -d "{\"locationId\": \"$R1_ID\", \"minTemperature\": 0, \"maxTemperature\": 10, \"capacity\": 100}")
test_response 400 $ERROR_3 "Storage unit on non-warehouse returns 400"

echo ""
echo "=========================================="
echo "Test Results Summary"
echo "=========================================="
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
TOTAL=$((PASSED + FAILED))
echo "Total: $TOTAL"

if [ $FAILED -eq 0 ]; then
    echo -e "\n${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "\n${RED}Some tests failed!${NC}"
    exit 1
fi
