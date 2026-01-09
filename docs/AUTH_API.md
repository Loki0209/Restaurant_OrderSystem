# Authentication API Documentation

## Overview

The Restaurant Ordering System uses WhatsApp OTP-based authentication with JWT tokens. This provides a passwordless, secure authentication flow.

## Authentication Flow

```
1. User enters phone number
2. System sends 6-digit OTP via WhatsApp
3. User enters OTP
4. System verifies OTP
5. System creates/retrieves user account
6. System returns JWT access token + refresh token
7. Client uses access token for authenticated requests
```

---

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

---

## 1. Send OTP

Sends a 6-digit OTP to the provided phone number via WhatsApp.

**Endpoint:** `POST /auth/send-otp`

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "phone_number": "+1234567890"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "OTP sent successfully to your WhatsApp"
}
```

**Error Responses:**

400 Bad Request - Invalid phone number:
```json
{
  "error": "invalid_phone_number",
  "message": "Phone number must be in international format (e.g., +1234567890)"
}
```

500 Internal Server Error - OTP send failed:
```json
{
  "error": "otp_send_failed",
  "message": "Failed to send OTP. Please try again."
}
```

**Notes:**
- Phone number must be in international format with country code (e.g., +1234567890)
- OTP is valid for 5 minutes
- Maximum 3 verification attempts per OTP
- For testing, check console logs for the OTP code

---

## 2. Verify OTP

Verifies the OTP and returns authentication tokens.

**Endpoint:** `POST /auth/verify-otp`

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "phone_number": "+1234567890",
  "otp": "123456"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Authentication successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "phone_number": "+1234567890",
    "name": "",
    "role": "customer",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Responses:**

401 Unauthorized - Invalid OTP:
```json
{
  "error": "invalid_otp",
  "message": "The OTP you entered is incorrect"
}
```

401 Unauthorized - Expired OTP:
```json
{
  "error": "expired_otp",
  "message": "The OTP has expired. Please request a new one."
}
```

401 Unauthorized - OTP not found:
```json
{
  "error": "otp_not_found",
  "message": "No OTP found for this phone number. Please request a new one."
}
```

429 Too Many Requests - Too many attempts:
```json
{
  "error": "too_many_attempts",
  "message": "Too many failed attempts. Please request a new OTP."
}
```

**Notes:**
- OTP must be exactly 6 digits
- New users are automatically created on first successful verification
- Default role is "customer"
- Access token expires in 24 hours
- Refresh token expires in 7 days

---

## 3. Refresh Token

Generates a new access token using a valid refresh token.

**Endpoint:** `POST /auth/refresh`

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "phone_number": "+1234567890",
    "name": "John Doe",
    "role": "customer",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Responses:**

401 Unauthorized - Invalid refresh token:
```json
{
  "error": "refresh_failed",
  "message": "Failed to refresh token. Please login again."
}
```

---

## 4. Logout

Logs out the user (client-side token removal).

**Endpoint:** `POST /auth/logout`

**Request Headers:**
```
Content-Type: application/json
Authorization: Bearer {access_token}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

**Notes:**
- In this stateless JWT implementation, logout is primarily handled client-side
- Client should remove both access and refresh tokens
- Future implementations may include token blacklisting in Redis

---

## 5. Get Profile

Retrieves the current user's profile information.

**Endpoint:** `GET /profile`

**Request Headers:**
```
Authorization: Bearer {access_token}
```

**Response (200 OK):**
```json
{
  "success": true,
  "user": {
    "user_id": "507f1f77bcf86cd799439011",
    "phone": "+1234567890",
    "role": "customer"
  }
}
```

**Error Responses:**

401 Unauthorized - Missing or invalid token:
```json
{
  "error": "unauthorized",
  "message": "Authorization header is required"
}
```

---

## Protected Routes

All protected routes require authentication via JWT token.

### Adding Authorization Header

**Format:**
```
Authorization: Bearer {access_token}
```

**Example:**
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiNTA3ZjFmNzdiY2Y4NmNkNzk5NDM5MDExIiwicGhvbmUiOiIrMTIzNDU2Nzg5MCIsInJvbGUiOiJjdXN0b21lciIsImV4cCI6MTcwNTMyMDAwMH0.abcdef123456
```

---

## Role-Based Access Control

The system supports three user roles:

### 1. Customer (default)
- Can place orders
- Can view own orders
- Can manage profile
- Access to public and customer routes

### 2. Restaurant Owner
- All customer permissions
- Can create/manage restaurants
- Can manage menu items
- Can view restaurant orders
- Access to owner routes

### 3. Admin
- All permissions
- Can manage all users
- Can manage all restaurants
- Platform-wide analytics
- Access to admin routes

---

## Route Groups

### Public Routes (No authentication)
- `POST /api/v1/auth/send-otp`
- `POST /api/v1/auth/verify-otp`
- `POST /api/v1/auth/refresh`
- `GET /health`

### Protected Routes (Requires authentication)
- `GET /api/v1/profile`
- All routes under `/api/v1/orders`
- All routes under `/api/v1/restaurants` (read operations)

### Owner Routes (Requires restaurant_owner or admin role)
- `POST /api/v1/owner/restaurants`
- `PUT /api/v1/owner/restaurants/:id`
- `POST /api/v1/owner/restaurants/:id/menu`
- All routes under `/api/v1/owner/`

### Admin Routes (Requires admin role)
- `GET /api/v1/admin/users`
- `GET /api/v1/admin/restaurants`
- `GET /api/v1/admin/orders`
- All routes under `/api/v1/admin/`

---

## JWT Token Structure

### Access Token Claims
```json
{
  "user_id": "507f1f77bcf86cd799439011",
  "phone": "+1234567890",
  "role": "customer",
  "exp": 1705320000,
  "iat": 1705233600,
  "nbf": 1705233600,
  "iss": "restaurant-ordering-system"
}
```

### Token Expiration
- **Access Token:** 24 hours
- **Refresh Token:** 7 days

---

## Error Handling

All API errors follow a consistent format:

```json
{
  "error": "error_code",
  "message": "Human-readable error message"
}
```

### Common Error Codes

| Code | Status | Description |
|------|--------|-------------|
| `invalid_request` | 400 | Invalid request body or parameters |
| `invalid_phone_number` | 400 | Phone number format is invalid |
| `unauthorized` | 401 | Missing or invalid authentication token |
| `invalid_otp` | 401 | OTP code is incorrect |
| `expired_otp` | 401 | OTP has expired |
| `otp_not_found` | 401 | No OTP found for phone number |
| `forbidden` | 403 | User doesn't have required permissions |
| `too_many_attempts` | 429 | Too many failed OTP attempts |
| `otp_send_failed` | 500 | Failed to send OTP |
| `service_unavailable` | 500 | Service is temporarily unavailable |

---

## Testing the API

### Using cURL

**1. Send OTP:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'
```

**2. Check console logs for OTP, then verify:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'
```

**3. Get profile (use token from step 2):**
```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Using Postman

1. Import the Postman collection (see `docs/postman_collection.json`)
2. Set environment variable `base_url` to `http://localhost:8080`
3. Test the authentication flow

---

## Security Considerations

1. **HTTPS Only:** In production, always use HTTPS
2. **Token Storage:** Store tokens securely (HttpOnly cookies or secure storage)
3. **Phone Validation:** All phone numbers are validated and normalized
4. **OTP Expiration:** OTPs expire after 5 minutes
5. **Rate Limiting:** Implement rate limiting for OTP requests (future)
6. **Token Blacklisting:** Consider Redis-based token blacklisting (future)

---

## Implementation Details

### OTP Storage
- OTPs are stored in memory (Map) with mutex protection
- Expired OTPs are cleaned up automatically every minute
- In production, consider using Redis for distributed systems

### Phone Number Format
- Must start with `+` followed by country code
- Total length: 11-16 characters
- Example: `+1234567890`

### User Creation
- New users are automatically created on first successful OTP verification
- Default role: "customer"
- Name field is empty initially (can be updated later)

---

## Next Steps

For implementing additional features:
1. Add user profile update endpoints
2. Implement password-based authentication (optional)
3. Add social authentication (Google, Facebook)
4. Implement Redis-based OTP storage for scalability
5. Add rate limiting middleware
6. Implement token blacklisting for logout
7. Add email verification as secondary authentication

For the complete API documentation including restaurant and order management, see the main API documentation.
