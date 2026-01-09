#!/bin/bash

# Quick Test Script for Restaurant Ordering System
# This script helps you quickly test the API endpoints

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}Restaurant Ordering System Test${NC}"
echo -e "${BLUE}================================${NC}\n"

# 1. Health Check
echo -e "${GREEN}[1/8] Testing Health Check...${NC}"
curl -s -X GET "$BASE_URL/health" | jq '.'
echo -e "\n"

# 2. List Restaurants
echo -e "${GREEN}[2/8] Testing List Restaurants...${NC}"
curl -s -X GET "$API_URL/public/restaurants?page=1&limit=10" | jq '.'
echo -e "\n"

# Get restaurant ID from user
echo -e "${BLUE}Enter Restaurant ID from above (or press Enter to skip):${NC}"
read RESTAURANT_ID

if [ ! -z "$RESTAURANT_ID" ]; then
    # 3. Get Restaurant Details
    echo -e "${GREEN}[3/8] Testing Get Restaurant Details...${NC}"
    curl -s -X GET "$API_URL/public/restaurant/$RESTAURANT_ID" | jq '.'
    echo -e "\n"

    # 4. Get Restaurant Menu
    echo -e "${GREEN}[4/8] Testing Get Restaurant Menu...${NC}"
    curl -s -X GET "$API_URL/public/restaurant/$RESTAURANT_ID/menu" | jq '.'
    echo -e "\n"
fi

# 5. Send OTP
echo -e "${GREEN}[5/8] Testing Send OTP...${NC}"
echo -e "${BLUE}Enter phone number (e.g., +1234567890):${NC}"
read PHONE_NUMBER

if [ ! -z "$PHONE_NUMBER" ]; then
    curl -s -X POST "$API_URL/auth/send-otp" \
      -H "Content-Type: application/json" \
      -d "{\"phone_number\": \"$PHONE_NUMBER\"}" | jq '.'
    echo -e "\n"

    # 6. Verify OTP
    echo -e "${GREEN}[6/8] Testing Verify OTP...${NC}"
    echo -e "${BLUE}Check console logs for OTP and enter it here:${NC}"
    read OTP_CODE

    if [ ! -z "$OTP_CODE" ]; then
        VERIFY_RESPONSE=$(curl -s -X POST "$API_URL/auth/verify-otp" \
          -H "Content-Type: application/json" \
          -d "{\"phone_number\": \"$PHONE_NUMBER\", \"otp\": \"$OTP_CODE\"}")

        echo $VERIFY_RESPONSE | jq '.'
        echo -e "\n"

        # Extract token
        TOKEN=$(echo $VERIFY_RESPONSE | jq -r '.data.token')

        if [ "$TOKEN" != "null" ] && [ ! -z "$TOKEN" ]; then
            # 7. Get Profile
            echo -e "${GREEN}[7/8] Testing Get Profile...${NC}"
            curl -s -X GET "$API_URL/profile" \
              -H "Authorization: Bearer $TOKEN" | jq '.'
            echo -e "\n"

            # 8. Create Order (if we have restaurant and item IDs)
            if [ ! -z "$RESTAURANT_ID" ]; then
                echo -e "${GREEN}[8/8] Testing Create Order...${NC}"
                echo -e "${BLUE}Enter Menu Item ID (or press Enter to skip):${NC}"
                read ITEM_ID

                if [ ! -z "$ITEM_ID" ]; then
                    ORDER_RESPONSE=$(curl -s -X POST "$API_URL/order" \
                      -H "Authorization: Bearer $TOKEN" \
                      -H "Content-Type: application/json" \
                      -d "{
                        \"restaurant_id\": \"$RESTAURANT_ID\",
                        \"items\": [
                          {
                            \"item_id\": \"$ITEM_ID\",
                            \"quantity\": 2,
                            \"notes\": \"No onions\"
                          }
                        ],
                        \"delivery_type\": \"dine_in\",
                        \"table_number\": \"A5\",
                        \"customer_notes\": \"Please make it spicy\"
                      }")

                    echo $ORDER_RESPONSE | jq '.'
                    echo -e "\n"

                    # Extract order ID for webhook test
                    ORDER_ID=$(echo $ORDER_RESPONSE | jq -r '.data.id')

                    if [ "$ORDER_ID" != "null" ] && [ ! -z "$ORDER_ID" ]; then
                        echo -e "${GREEN}Testing Payment Webhook...${NC}"
                        curl -s -X POST "$API_URL/payment/webhook" \
                          -H "Content-Type: application/json" \
                          -d "{
                            \"order_id\": \"$ORDER_ID\",
                            \"payment_status\": \"completed\",
                            \"payment_method\": \"card\",
                            \"transaction_id\": \"TXN-$(date +%s)\"
                          }" | jq '.'
                        echo -e "\n"

                        echo -e "${GREEN}Checking Order Status...${NC}"
                        curl -s -X GET "$API_URL/order/$ORDER_ID" \
                          -H "Authorization: Bearer $TOKEN" | jq '.'
                        echo -e "\n"
                    fi
                fi
            fi
        fi
    fi
fi

echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}Testing Complete!${NC}"
echo -e "${BLUE}================================${NC}\n"
echo -e "For detailed testing instructions, see: TESTING_GUIDE.md"
echo -e "For API documentation, see: docs/API_ROUTES_SUMMARY.md"
