#!/bin/bash

# Test script for Authentication API
# Usage: ./test_auth.sh

BASE_URL="http://localhost:8080/api/v1"
PHONE_NUMBER="+1234567890"

echo "========================================="
echo "Restaurant Ordering System - Auth Test"
echo "========================================="
echo ""

# Test 1: Health Check
echo "1. Testing Health Check..."
curl -s -X GET http://localhost:8080/health | jq '.'
echo ""
echo ""

# Test 2: Send OTP
echo "2. Sending OTP to ${PHONE_NUMBER}..."
SEND_OTP_RESPONSE=$(curl -s -X POST ${BASE_URL}/auth/send-otp \
  -H "Content-Type: application/json" \
  -d "{\"phone_number\": \"${PHONE_NUMBER}\"}")

echo "$SEND_OTP_RESPONSE" | jq '.'
echo ""
echo "⚠️  Check the server console logs for the OTP code"
echo ""

# Prompt user for OTP
read -p "Enter the OTP from console: " OTP
echo ""

# Test 3: Verify OTP
echo "3. Verifying OTP..."
VERIFY_RESPONSE=$(curl -s -X POST ${BASE_URL}/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d "{\"phone_number\": \"${PHONE_NUMBER}\", \"otp\": \"${OTP}\"}")

echo "$VERIFY_RESPONSE" | jq '.'
echo ""

# Extract token
TOKEN=$(echo "$VERIFY_RESPONSE" | jq -r '.token')
REFRESH_TOKEN=$(echo "$VERIFY_RESPONSE" | jq -r '.refresh_token')

if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
  echo "❌ Authentication failed. Please check the OTP and try again."
  exit 1
fi

echo "✅ Authentication successful!"
echo "Access Token: ${TOKEN:0:50}..."
echo "Refresh Token: ${REFRESH_TOKEN:0:50}..."
echo ""

# Test 4: Get Profile
echo "4. Getting user profile..."
curl -s -X GET ${BASE_URL}/profile \
  -H "Authorization: Bearer ${TOKEN}" | jq '.'
echo ""
echo ""

# Test 5: Test invalid token
echo "5. Testing with invalid token (should fail)..."
curl -s -X GET ${BASE_URL}/profile \
  -H "Authorization: Bearer invalid_token_here" | jq '.'
echo ""
echo ""

# Test 6: Refresh Token
echo "6. Refreshing access token..."
REFRESH_RESPONSE=$(curl -s -X POST ${BASE_URL}/auth/refresh \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\": \"${REFRESH_TOKEN}\"}")

echo "$REFRESH_RESPONSE" | jq '.'
echo ""

# Extract new token
NEW_TOKEN=$(echo "$REFRESH_RESPONSE" | jq -r '.token')
echo "✅ New Access Token: ${NEW_TOKEN:0:50}..."
echo ""

# Test 7: Logout
echo "7. Testing logout..."
curl -s -X POST ${BASE_URL}/auth/logout \
  -H "Authorization: Bearer ${TOKEN}" | jq '.'
echo ""
echo ""

echo "========================================="
echo "All tests completed!"
echo "========================================="
