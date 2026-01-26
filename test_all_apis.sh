#!/bin/bash

# Comprehensive API Test Script for Gateway
# Tests all endpoints through service discovery

BASE_URL="http://localhost:8000"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

PASSED=0
FAILED=0

test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local expected_status=$4
    local description=$5
    
    if [ -z "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$BASE_URL$endpoint")
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" == "$expected_status" ]; then
        echo -e "${GREEN}✓${NC} $description (HTTP $http_code)"
        ((PASSED++))
        echo "$body" | python3 -m json.tool 2>/dev/null | head -5
        echo "$body"
        return 0
    else
        echo -e "${RED}✗${NC} $description (Expected: $expected_status, Got: $http_code)"
        echo "Response: $body"
        ((FAILED++))
        return 1
    fi
}

echo "=========================================="
echo "Comprehensive API Gateway Test Suite"
echo "=========================================="
echo ""

# Test 1: Health Check
echo "1. Testing Health Endpoint"
test_endpoint "GET" "/health" "" "200" "Health check"
echo ""

# Test 2: Documentation Endpoints
echo "2. Testing Documentation Endpoints"
test_endpoint "GET" "/docs" "" "200" "Swagger UI"
test_endpoint "GET" "/swagger.json" "" "200" "Swagger JSON"
echo ""

# Test 3: Locations
echo "3. Testing Location Management"
LOCATION1=$(test_endpoint "POST" "/locations" '{"name":"Test Warehouse","type":"WAREHOUSE","city":"Dhaka"}' "201" "Create location (WAREHOUSE)")
LOCATION1_ID=$(echo "$LOCATION1" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

LOCATION2=$(test_endpoint "POST" "/locations" '{"name":"Test Producer","type":"PRODUCER","city":"Chittagong"}' "201" "Create location (PRODUCER)")
LOCATION2_ID=$(echo "$LOCATION2" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

LOCATION3=$(test_endpoint "POST" "/locations" '{"name":"Test Retailer","type":"RETAILER","city":"Sylhet"}' "201" "Create location (RETAILER)")
LOCATION3_ID=$(echo "$LOCATION3" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

LOCATION4=$(test_endpoint "POST" "/locations" '{"name":"Test Hospital","type":"HOSPITAL","city":"Rajshahi"}' "201" "Create location (HOSPITAL)")
LOCATION4_ID=$(echo "$LOCATION4" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

test_endpoint "GET" "/locations" "" "200" "List all locations"
if [ ! -z "$LOCATION1_ID" ]; then
    test_endpoint "GET" "/locations/$LOCATION1_ID" "" "200" "Get location by ID"
fi
echo ""

# Test 4: Products
echo "4. Testing Product Management"
PRODUCT1=$(test_endpoint "POST" "/products" '{"name":"Frozen Meat","minTemperature":-20,"maxTemperature":-5}' "201" "Create product (Frozen)")
PRODUCT1_ID=$(echo "$PRODUCT1" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

PRODUCT2=$(test_endpoint "POST" "/products" '{"name":"Fresh Milk","minTemperature":2,"maxTemperature":6}' "201" "Create product (Fresh)")
PRODUCT2_ID=$(echo "$PRODUCT2" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

PRODUCT3=$(test_endpoint "POST" "/products" '{"name":"Ice Cream","minTemperature":-18,"maxTemperature":-5}' "201" "Create product (Ice Cream)")
PRODUCT3_ID=$(echo "$PRODUCT3" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)

test_endpoint "GET" "/products" "" "200" "List all products"
if [ ! -z "$PRODUCT1_ID" ]; then
    test_endpoint "GET" "/products/$PRODUCT1_ID" "" "200" "Get product by ID"
fi
echo ""

# Test 5: Storage Units
echo "5. Testing Storage Unit Management"
if [ ! -z "$LOCATION1_ID" ]; then
    STORAGE1=$(test_endpoint "POST" "/storage-units" "{\"locationId\":\"$LOCATION1_ID\",\"minTemperature\":-25,\"maxTemperature\":-5,\"capacity\":500}" "201" "Create storage unit (Frozen)")
    STORAGE1_ID=$(echo "$STORAGE1" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    
    STORAGE2=$(test_endpoint "POST" "/storage-units" "{\"locationId\":\"$LOCATION1_ID\",\"minTemperature\":0,\"maxTemperature\":10,\"capacity\":300}" "201" "Create storage unit (Fresh)")
    STORAGE2_ID=$(echo "$STORAGE2" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    
    test_endpoint "GET" "/storage-units" "" "200" "List all storage units"
    if [ ! -z "$STORAGE1_ID" ]; then
        test_endpoint "GET" "/storage-units/$STORAGE1_ID" "" "200" "Get storage unit by ID"
    fi
fi
echo ""

# Test 6: Routes
echo "6. Testing Route Management"
if [ ! -z "$LOCATION2_ID" ] && [ ! -z "$LOCATION1_ID" ]; then
    ROUTE1=$(test_endpoint "POST" "/routes" "{\"fromLocationId\":\"$LOCATION2_ID\",\"toLocationId\":\"$LOCATION1_ID\",\"capacity\":300,\"minShipment\":50}" "201" "Create route (Producer to Warehouse)")
    ROUTE1_ID=$(echo "$ROUTE1" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    
    if [ ! -z "$LOCATION3_ID" ]; then
        ROUTE2=$(test_endpoint "POST" "/routes" "{\"fromLocationId\":\"$LOCATION1_ID\",\"toLocationId\":\"$LOCATION3_ID\",\"capacity\":200,\"minShipment\":30}" "201" "Create route (Warehouse to Retailer)")
        ROUTE2_ID=$(echo "$ROUTE2" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    fi
    
    if [ ! -z "$LOCATION4_ID" ]; then
        ROUTE3=$(test_endpoint "POST" "/routes" "{\"fromLocationId\":\"$LOCATION1_ID\",\"toLocationId\":\"$LOCATION4_ID\",\"capacity\":150,\"minShipment\":20}" "201" "Create route (Warehouse to Hospital)")
        ROUTE3_ID=$(echo "$ROUTE3" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    fi
    
    test_endpoint "GET" "/routes" "" "200" "List all routes"
    if [ ! -z "$ROUTE1_ID" ]; then
        test_endpoint "GET" "/routes/$ROUTE1_ID" "" "200" "Get route by ID"
    fi
fi
echo ""

# Test 7: Demands
echo "7. Testing Demand Management"
if [ ! -z "$LOCATION3_ID" ] && [ ! -z "$PRODUCT2_ID" ]; then
    DEMAND1=$(test_endpoint "POST" "/demands" "{\"locationId\":\"$LOCATION3_ID\",\"productId\":\"$PRODUCT2_ID\",\"date\":\"2026-01-27\",\"minQuantity\":60,\"maxQuantity\":120}" "201" "Create demand (Retailer)")
    DEMAND1_ID=$(echo "$DEMAND1" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    
    if [ ! -z "$LOCATION4_ID" ] && [ ! -z "$PRODUCT1_ID" ]; then
        DEMAND2=$(test_endpoint "POST" "/demands" "{\"locationId\":\"$LOCATION4_ID\",\"productId\":\"$PRODUCT1_ID\",\"date\":\"2026-01-27\",\"minQuantity\":40,\"maxQuantity\":50}" "201" "Create demand (Hospital)")
        DEMAND2_ID=$(echo "$DEMAND2" | python3 -c "import sys, json; print(json.load(sys.stdin).get('id', ''))" 2>/dev/null)
    fi
    
    test_endpoint "GET" "/demands" "" "200" "List all demands"
    if [ ! -z "$DEMAND1_ID" ]; then
        test_endpoint "GET" "/demands/$DEMAND1_ID" "" "200" "Get demand by ID"
    fi
fi
echo ""

# Test 8: Validation APIs
echo "8. Testing Validation APIs"
test_endpoint "POST" "/temps/validate" '{"date":"2026-01-27"}' "200" "Temperature validation"
test_endpoint "POST" "/network/validate" '{"date":"2026-01-27"}' "200" "Network validation"
echo ""

# Test 9: Network Summary
echo "9. Testing Network Summary"
test_endpoint "GET" "/network/summary" "" "200" "Network summary (aggregates all services)"
echo ""

# Test 10: Error Handling
echo "10. Testing Error Handling"
test_endpoint "POST" "/locations" '{"name":"Invalid"}' "400" "Create location with missing fields (should fail)"
test_endpoint "GET" "/locations/00000000-0000-0000-0000-000000000000" "" "404" "Get non-existent location (should fail)"
test_endpoint "POST" "/storage-units" '{"locationId":"00000000-0000-0000-0000-000000000000","minTemperature":-20,"maxTemperature":-5,"capacity":100}' "400" "Create storage unit with invalid location (should fail)"
echo ""

# Summary
echo "=========================================="
echo "Test Summary"
echo "=========================================="
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed! ✓${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed! ✗${NC}"
    exit 1
fi
