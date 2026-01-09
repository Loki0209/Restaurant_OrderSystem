#!/bin/bash

# Complete Test Runner for Restaurant Ordering System
# This script sets up test data and runs comprehensive tests

set -e  # Exit on error

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Restaurant Ordering System Test Runner${NC}"
echo -e "${BLUE}========================================${NC}\n"

# Check if server is running
echo -e "${YELLOW}Checking if server is running...${NC}"
if ! curl -s "$BASE_URL/health" > /dev/null 2>&1; then
    echo -e "${RED}✗ Server is not running!${NC}"
    echo -e "${YELLOW}Please start the server first:${NC}"
    echo -e "  go run cmd/server/main.go"
    exit 1
fi
echo -e "${GREEN}✓ Server is running${NC}\n"

# Check if MongoDB has test data
echo -e "${YELLOW}Checking for test data...${NC}"
RESTAURANT_COUNT=$(mongosh restaurant_ordering_system --quiet --eval "db.restaurants.countDocuments()" 2>/dev/null || echo "0")

if [ "$RESTAURANT_COUNT" = "0" ]; then
    echo -e "${YELLOW}No test data found. Setting up test data...${NC}"
    mongosh restaurant_ordering_system < setup_test_data.js
    echo -e "${GREEN}✓ Test data created${NC}\n"
else
    echo -e "${GREEN}✓ Test data exists ($RESTAURANT_COUNT restaurants)${NC}\n"
fi

# Get test data IDs
echo -e "${YELLOW}Fetching test data IDs...${NC}"

RESTAURANT_ID=$(mongosh restaurant_ordering_system --quiet --eval "db.restaurants.findOne({name: 'The Golden Spoon'})._id.toString()" 2>/dev/null)
MENU_ITEM_ID=$(mongosh restaurant_ordering_system --quiet --eval "db.menu_items.findOne({name: 'Grilled Salmon'})._id.toString()" 2>/dev/null)

echo -e "${GREEN}✓ Restaurant ID: $RESTAURANT_ID${NC}"
echo -e "${GREEN}✓ Menu Item ID: $MENU_ITEM_ID${NC}\n"

# Start automated tests
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Running Automated Tests${NC}"
echo -e "${BLUE}========================================${NC}\n"

TEST_PASSED=0
TEST_FAILED=0

# Test 1: Health Check
echo -e "${YELLOW}Test 1: Health Check${NC}"
RESPONSE=$(curl -s -X GET "$BASE_URL/health")
if echo "$RESPONSE" | grep -q "healthy"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
fi

# Test 2: List Restaurants
echo -e "${YELLOW}Test 2: List Restaurants${NC}"
RESPONSE=$(curl -s -X GET "$API_URL/public/restaurants?page=1&limit=10")
if echo "$RESPONSE" | grep -q "success"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
fi

# Test 3: Get Restaurant Details
echo -e "${YELLOW}Test 3: Get Restaurant Details${NC}"
RESPONSE=$(curl -s -X GET "$API_URL/public/restaurant/$RESTAURANT_ID")
if echo "$RESPONSE" | grep -q "The Golden Spoon"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
fi

# Test 4: Get Restaurant Menu
echo -e "${YELLOW}Test 4: Get Restaurant Menu${NC}"
RESPONSE=$(curl -s -X GET "$API_URL/public/restaurant/$RESTAURANT_ID/menu")
if echo "$RESPONSE" | grep -q "Grilled Salmon"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
fi

# Test 5: Send OTP
echo -e "${YELLOW}Test 5: Send OTP (Customer)${NC}"
PHONE="+1987654321"
RESPONSE=$(curl -s -X POST "$API_URL/auth/send-otp" \
    -H "Content-Type: application/json" \
    -d "{\"phone_number\": \"$PHONE\"}")
if echo "$RESPONSE" | grep -q "success"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
fi

# Extract OTP from server logs (this is a mock, in real scenario check logs)
echo -e "${BLUE}Note: OTP is printed in server console logs${NC}"
echo -e "${YELLOW}Enter the OTP from server console:${NC}"
read OTP

# Test 6: Verify OTP
echo -e "${YELLOW}Test 6: Verify OTP${NC}"
RESPONSE=$(curl -s -X POST "$API_URL/auth/verify-otp" \
    -H "Content-Type: application/json" \
    -d "{\"phone_number\": \"$PHONE\", \"otp\": \"$OTP\"}")

if echo "$RESPONSE" | grep -q "token"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))

    # Extract token
    TOKEN=$(echo "$RESPONSE" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    echo -e "${GREEN}✓ Token obtained${NC}\n"
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
    TOKEN=""
fi

if [ ! -z "$TOKEN" ]; then
    # Test 7: Get Profile
    echo -e "${YELLOW}Test 7: Get Profile${NC}"
    RESPONSE=$(curl -s -X GET "$API_URL/profile" \
        -H "Authorization: Bearer $TOKEN")
    if echo "$RESPONSE" | grep -q "phone_number"; then
        echo -e "${GREEN}✓ PASSED${NC}\n"
        ((TEST_PASSED++))
    else
        echo -e "${RED}✗ FAILED${NC}"
        echo "$RESPONSE"
        echo
        ((TEST_FAILED++))
    fi

    # Test 8: Create Order
    echo -e "${YELLOW}Test 8: Create Order${NC}"
    RESPONSE=$(curl -s -X POST "$API_URL/order" \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d "{
            \"restaurant_id\": \"$RESTAURANT_ID\",
            \"items\": [
                {
                    \"item_id\": \"$MENU_ITEM_ID\",
                    \"quantity\": 2,
                    \"notes\": \"No onions\"
                }
            ],
            \"delivery_type\": \"dine_in\",
            \"table_number\": \"A5\",
            \"customer_notes\": \"Test order\"
        }")

    if echo "$RESPONSE" | grep -q "order_number"; then
        echo -e "${GREEN}✓ PASSED${NC}\n"
        ((TEST_PASSED++))

        # Extract order ID
        ORDER_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
        echo -e "${GREEN}✓ Order ID: $ORDER_ID${NC}\n"
    else
        echo -e "${RED}✗ FAILED${NC}"
        echo "$RESPONSE"
        echo
        ((TEST_FAILED++))
        ORDER_ID=""
    fi

    if [ ! -z "$ORDER_ID" ]; then
        # Test 9: Get Order Details
        echo -e "${YELLOW}Test 9: Get Order Details${NC}"
        RESPONSE=$(curl -s -X GET "$API_URL/order/$ORDER_ID" \
            -H "Authorization: Bearer $TOKEN")
        if echo "$RESPONSE" | grep -q "order_number"; then
            echo -e "${GREEN}✓ PASSED${NC}\n"
            ((TEST_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            echo "$RESPONSE"
            echo
            ((TEST_FAILED++))
        fi

        # Test 10: Payment Webhook
        echo -e "${YELLOW}Test 10: Payment Webhook${NC}"
        RESPONSE=$(curl -s -X POST "$API_URL/payment/webhook" \
            -H "Content-Type: application/json" \
            -d "{
                \"order_id\": \"$ORDER_ID\",
                \"payment_status\": \"completed\",
                \"payment_method\": \"card\",
                \"transaction_id\": \"TXN-$(date +%s)\"
            }")
        if echo "$RESPONSE" | grep -q "success"; then
            echo -e "${GREEN}✓ PASSED${NC}\n"
            ((TEST_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            echo "$RESPONSE"
            echo
            ((TEST_FAILED++))
        fi

        # Test 11: Verify Order Status Updated
        echo -e "${YELLOW}Test 11: Verify Order Status Updated to 'paid'${NC}"
        RESPONSE=$(curl -s -X GET "$API_URL/order/$ORDER_ID" \
            -H "Authorization: Bearer $TOKEN")
        if echo "$RESPONSE" | grep -q "paid"; then
            echo -e "${GREEN}✓ PASSED${NC}\n"
            ((TEST_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            echo "$RESPONSE"
            echo
            ((TEST_FAILED++))
        fi

        # Test 12: Get User Orders
        echo -e "${YELLOW}Test 12: Get User Orders${NC}"
        RESPONSE=$(curl -s -X GET "$API_URL/orders?page=1&limit=10" \
            -H "Authorization: Bearer $TOKEN")
        if echo "$RESPONSE" | grep -q "orders"; then
            echo -e "${GREEN}✓ PASSED${NC}\n"
            ((TEST_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            echo "$RESPONSE"
            echo
            ((TEST_FAILED++))
        fi
    fi
fi

# Test Restaurant Owner Features
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Restaurant Owner Features${NC}"
echo -e "${BLUE}========================================${NC}\n"

# Test 13: Owner Authentication
echo -e "${YELLOW}Test 13: Owner Send OTP${NC}"
OWNER_PHONE="+1234567890"
RESPONSE=$(curl -s -X POST "$API_URL/auth/send-otp" \
    -H "Content-Type: application/json" \
    -d "{\"phone_number\": \"$OWNER_PHONE\"}")
if echo "$RESPONSE" | grep -q "success"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
fi

echo -e "${YELLOW}Enter the OTP for restaurant owner:${NC}"
read OWNER_OTP

echo -e "${YELLOW}Test 14: Owner Verify OTP${NC}"
RESPONSE=$(curl -s -X POST "$API_URL/auth/verify-otp" \
    -H "Content-Type: application/json" \
    -d "{\"phone_number\": \"$OWNER_PHONE\", \"otp\": \"$OWNER_OTP\"}")

if echo "$RESPONSE" | grep -q "token"; then
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((TEST_PASSED++))

    OWNER_TOKEN=$(echo "$RESPONSE" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    echo -e "${GREEN}✓ Owner token obtained${NC}\n"
else
    echo -e "${RED}✗ FAILED${NC}"
    echo "$RESPONSE"
    echo
    ((TEST_FAILED++))
    OWNER_TOKEN=""
fi

if [ ! -z "$OWNER_TOKEN" ]; then
    # Test 15: Get Restaurant Orders
    echo -e "${YELLOW}Test 15: Get Restaurant Orders${NC}"
    RESPONSE=$(curl -s -X GET "$API_URL/admin/orders?restaurant_id=$RESTAURANT_ID" \
        -H "Authorization: Bearer $OWNER_TOKEN")
    if echo "$RESPONSE" | grep -q "orders"; then
        echo -e "${GREEN}✓ PASSED${NC}\n"
        ((TEST_PASSED++))
    else
        echo -e "${RED}✗ FAILED${NC}"
        echo "$RESPONSE"
        echo
        ((TEST_FAILED++))
    fi

    if [ ! -z "$ORDER_ID" ]; then
        # Test 16: Update Order Status
        echo -e "${YELLOW}Test 16: Update Order Status to 'preparing'${NC}"
        RESPONSE=$(curl -s -X PATCH "$API_URL/admin/order/$ORDER_ID/status" \
            -H "Authorization: Bearer $OWNER_TOKEN" \
            -H "Content-Type: application/json" \
            -d '{"status": "preparing"}')
        if echo "$RESPONSE" | grep -q "success"; then
            echo -e "${GREEN}✓ PASSED${NC}\n"
            ((TEST_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            echo "$RESPONSE"
            echo
            ((TEST_FAILED++))
        fi
    fi

    # Test 17: Create Menu Item
    echo -e "${YELLOW}Test 17: Create Menu Item${NC}"
    RESPONSE=$(curl -s -X POST "$API_URL/admin/restaurant/item" \
        -H "Authorization: Bearer $OWNER_TOKEN" \
        -H "Content-Type: application/json" \
        -d "{
            \"restaurant_id\": \"$RESTAURANT_ID\",
            \"name\": \"Test Dish $(date +%s)\",
            \"description\": \"Automated test dish\",
            \"price\": 19.99,
            \"category\": \"Test Category\",
            \"is_in_stock\": true,
            \"is_vegetarian\": false
        }")
    if echo "$RESPONSE" | grep -q "success"; then
        echo -e "${GREEN}✓ PASSED${NC}\n"
        ((TEST_PASSED++))

        NEW_ITEM_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
        echo -e "${GREEN}✓ New Item ID: $NEW_ITEM_ID${NC}\n"
    else
        echo -e "${RED}✗ FAILED${NC}"
        echo "$RESPONSE"
        echo
        ((TEST_FAILED++))
        NEW_ITEM_ID=""
    fi

    if [ ! -z "$NEW_ITEM_ID" ]; then
        # Test 18: Update Menu Item
        echo -e "${YELLOW}Test 18: Update Menu Item Stock${NC}"
        RESPONSE=$(curl -s -X PATCH "$API_URL/admin/restaurant/item/$NEW_ITEM_ID" \
            -H "Authorization: Bearer $OWNER_TOKEN" \
            -H "Content-Type: application/json" \
            -d '{"is_in_stock": false}')
        if echo "$RESPONSE" | grep -q "success"; then
            echo -e "${GREEN}✓ PASSED${NC}\n"
            ((TEST_PASSED++))
        else
            echo -e "${RED}✗ FAILED${NC}"
            echo "$RESPONSE"
            echo
            ((TEST_FAILED++))
        fi
    fi
fi

# Summary
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Test Summary${NC}"
echo -e "${BLUE}========================================${NC}\n"

TOTAL=$((TEST_PASSED + TEST_FAILED))
echo -e "Total Tests: $TOTAL"
echo -e "${GREEN}Passed: $TEST_PASSED${NC}"
echo -e "${RED}Failed: $TEST_FAILED${NC}\n"

if [ $TEST_FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ ALL TESTS PASSED!${NC}\n"
    exit 0
else
    echo -e "${RED}✗ SOME TESTS FAILED${NC}\n"
    exit 1
fi
