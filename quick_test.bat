@echo off
REM Quick Test Script for Restaurant Ordering System (Windows)
REM This script helps you quickly test the API endpoints

setlocal enabledelayedexpansion

set BASE_URL=http://localhost:8080
set API_URL=%BASE_URL%/api/v1

echo ================================
echo Restaurant Ordering System Test
echo ================================
echo.

REM 1. Health Check
echo [1/4] Testing Health Check...
curl -s -X GET "%BASE_URL%/health"
echo.
echo.

REM 2. List Restaurants
echo [2/4] Testing List Restaurants...
curl -s -X GET "%API_URL%/public/restaurants?page=1&limit=10"
echo.
echo.

REM 3. Send OTP
echo [3/4] Testing Send OTP...
set /p PHONE_NUMBER="Enter phone number (e.g., +1234567890): "

if not "%PHONE_NUMBER%"=="" (
    curl -s -X POST "%API_URL%/auth/send-otp" ^
      -H "Content-Type: application/json" ^
      -d "{\"phone_number\": \"%PHONE_NUMBER%\"}"
    echo.
    echo.

    REM 4. Verify OTP
    echo [4/4] Check console logs for OTP
    set /p OTP_CODE="Enter OTP code: "

    if not "!OTP_CODE!"=="" (
        curl -s -X POST "%API_URL%/auth/verify-otp" ^
          -H "Content-Type: application/json" ^
          -d "{\"phone_number\": \"%PHONE_NUMBER%\", \"otp\": \"!OTP_CODE!\"}"
        echo.
        echo.
    )
)

echo ================================
echo Testing Complete!
echo ================================
echo.
echo For detailed testing instructions, see: TESTING_GUIDE.md
echo For API documentation, see: docs\API_ROUTES_SUMMARY.md

pause
