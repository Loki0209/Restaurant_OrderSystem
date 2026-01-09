# Authentication Implementation Guide

## Quick Start

### 1. Start the Server

```bash
# Make sure MongoDB is running
# Make sure .env is configured with JWT_SECRET

go run cmd/server/main.go
```

### 2. Test Authentication Flow

```bash
# Send OTP
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Check console logs for OTP code (e.g., "123456")

# Verify OTP
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'
```

---

## Architecture Overview

### Components

```
┌─────────────────────────────────────────────────────────────┐
│                     Client Application                       │
│                    (Mobile/Web Frontend)                     │
└────────────────────────┬────────────────────────────────────┘
                         │
                         │ HTTP Requests
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                      Gin HTTP Router                         │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  Public Routes         │  Protected Routes           │  │
│  │  - /auth/send-otp      │  - /profile (AuthMiddleware)│  │
│  │  - /auth/verify-otp    │  - /orders  (AuthMiddleware)│  │
│  │  - /auth/refresh       │  - /admin/* (RoleMiddleware)│  │
│  └──────────────────────────────────────────────────────┘  │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                     Auth Handlers                            │
│  - SendOTPHandler                                            │
│  - VerifyOTPHandler                                          │
│  - RefreshTokenHandler                                       │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                     Auth Service                             │
│  - SendOTP(phone)        → WhatsApp Client                  │
│  - VerifyOTP(phone, otp) → JWT Utils + MongoDB             │
│  - RefreshToken(token)   → JWT Utils + MongoDB             │
│  - OTP Store (in-memory map with cleanup)                   │
└────────────────────────┬────────────────────────────────────┘
                         │
          ┌──────────────┴──────────────┐
          │                             │
          ▼                             ▼
┌──────────────────┐          ┌──────────────────┐
│  WhatsApp Client │          │   JWT Utils      │
│  - SendOTP()     │          │  - GenerateToken │
│  (Mock)          │          │  - ValidateToken │
└──────────────────┘          └──────────────────┘
                                        │
                                        ▼
                              ┌──────────────────┐
                              │    MongoDB       │
                              │  users collection│
                              └──────────────────┘
```

---

## File Structure

```
.
├── cmd/server/main.go                    # Server entry point, route setup
├── internal/
│   ├── auth/
│   │   ├── service.go                    # Auth business logic
│   │   └── handler.go                    # HTTP handlers
│   ├── middleware/
│   │   └── auth.go                       # JWT & role middleware
│   └── models/
│       └── models.go                     # User model
├── pkg/
│   ├── whatsapp/
│   │   └── whatsapp.go                   # WhatsApp/SMS client
│   └── utils/
│       ├── jwt.go                        # JWT utilities
│       └── helpers.go                    # OTP generation, phone validation
└── docs/
    ├── AUTH_API.md                       # API documentation
    └── AUTHENTICATION_GUIDE.md           # This file
```

---

## How It Works

### 1. OTP Generation and Storage

```go
// internal/auth/service.go

func (s *AuthService) SendOTP(ctx context.Context, phoneNumber string) error {
    // 1. Validate phone format (+1234567890)
    // 2. Generate 6-digit OTP
    otp, _ := utils.GenerateOTP()

    // 3. Store in memory with 5-minute expiration
    s.otpStore[phoneNumber] = &OTPData{
        Code:      otp,
        ExpiresAt: time.Now().Add(5 * time.Minute),
        Attempts:  0,
    }

    // 4. Send via WhatsApp (currently mock)
    s.whatsappClient.SendOTP(phoneNumber, otp)
}
```

### 2. OTP Verification

```go
func (s *AuthService) VerifyOTP(ctx context.Context, phoneNumber, code string) (*AuthResponse, error) {
    // 1. Retrieve OTP from store
    otpData := s.otpStore[phoneNumber]

    // 2. Check expiration
    if time.Now().After(otpData.ExpiresAt) {
        return nil, ErrExpiredOTP
    }

    // 3. Verify code (max 3 attempts)
    if otpData.Code != code {
        otpData.Attempts++
        return nil, ErrInvalidOTP
    }

    // 4. Find or create user
    user := s.findOrCreateUser(ctx, phoneNumber)

    // 5. Generate JWT tokens
    token := utils.GenerateToken(user.ID, user.Phone, user.Role, jwtSecret)
    refreshToken := utils.GenerateRefreshToken(user.ID, user.Phone, user.Role, jwtSecret)

    return &AuthResponse{Token: token, RefreshToken: refreshToken, User: user}
}
```

### 3. JWT Token Validation (Middleware)

```go
// internal/middleware/auth.go

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Extract token from Authorization header
        authHeader := c.GetHeader("Authorization")
        token := strings.TrimPrefix(authHeader, "Bearer ")

        // 2. Validate token
        claims, err := utils.ValidateToken(token, jwtSecret)
        if err != nil {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort()
            return
        }

        // 3. Set user info in context
        c.Set("userID", claims.UserID)
        c.Set("role", claims.Role)

        c.Next()
    }
}
```

---

## Key Features

### 1. Passwordless Authentication
- No password storage or management
- Reduced security risks
- Better UX for mobile users

### 2. Automatic User Creation
```go
// New users are created automatically on first OTP verification
func (s *AuthService) findOrCreateUser(ctx context.Context, phoneNumber string) (*models.User, error) {
    user := findUserByPhone(phoneNumber)
    if user == nil {
        user = &models.User{
            PhoneNumber: phoneNumber,
            Role:        "customer",
            CreatedAt:   time.Now(),
        }
        insertUser(user)
    }
    return user, nil
}
```

### 3. Role-Based Access Control (RBAC)
```go
// Protect routes by role
owner := router.Group("/api/v1/owner")
owner.Use(middleware.AuthMiddleware())
owner.Use(middleware.RequireRole("restaurant_owner", "admin"))
{
    owner.POST("/restaurants", createRestaurant)
}
```

### 4. Token Refresh
- Access tokens expire in 24 hours
- Refresh tokens expire in 7 days
- Clients can get new access tokens without re-authentication

### 5. OTP Security
- 6-digit random codes
- 5-minute expiration
- Maximum 3 verification attempts
- Automatic cleanup of expired OTPs

---

## Usage Examples

### Frontend Integration

#### React Example

```javascript
// 1. Send OTP
const sendOTP = async (phoneNumber) => {
  const response = await fetch('http://localhost:8080/api/v1/auth/send-otp', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ phone_number: phoneNumber })
  });
  return response.json();
};

// 2. Verify OTP
const verifyOTP = async (phoneNumber, otp) => {
  const response = await fetch('http://localhost:8080/api/v1/auth/verify-otp', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ phone_number: phoneNumber, otp: otp })
  });
  const data = await response.json();

  // Store tokens
  localStorage.setItem('access_token', data.token);
  localStorage.setItem('refresh_token', data.refresh_token);

  return data;
};

// 3. Make authenticated requests
const getProfile = async () => {
  const token = localStorage.getItem('access_token');
  const response = await fetch('http://localhost:8080/api/v1/profile', {
    headers: { 'Authorization': `Bearer ${token}` }
  });
  return response.json();
};

// 4. Refresh token
const refreshAccessToken = async () => {
  const refreshToken = localStorage.getItem('refresh_token');
  const response = await fetch('http://localhost:8080/api/v1/auth/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshToken })
  });
  const data = await response.json();

  localStorage.setItem('access_token', data.token);
  localStorage.setItem('refresh_token', data.refresh_token);

  return data;
};
```

---

## Extending the System

### Adding Twilio WhatsApp Integration

Replace the mock client with real Twilio implementation:

```go
// pkg/whatsapp/whatsapp.go

import "github.com/twilio/twilio-go"

func (c *TwilioWhatsAppClient) SendOTP(phoneNumber, otp string) error {
    client := twilio.NewRestClientWithParams(twilio.ClientParams{
        Username: c.AccountSID,
        Password: c.AuthToken,
    })

    params := &api.CreateMessageParams{}
    params.SetFrom("whatsapp:" + c.FromNumber)
    params.SetTo("whatsapp:" + phoneNumber)
    params.SetBody(fmt.Sprintf("Your OTP is: %s", otp))

    _, err := client.Api.CreateMessage(params)
    return err
}
```

Then update the auth service initialization:

```go
// internal/auth/service.go

func InitAuthService() {
    cfg := config.GetConfig()

    var whatsappClient whatsapp.WhatsAppClient
    if cfg.TwilioSID != "" && cfg.TwilioToken != "" {
        whatsappClient = whatsapp.NewTwilioWhatsAppClient(
            cfg.TwilioSID,
            cfg.TwilioToken,
            cfg.TwilioFromNumber,
        )
    } else {
        whatsappClient = whatsapp.NewMockWhatsAppClient()
    }

    authServiceInstance = NewAuthService(whatsappClient, cfg.JWTSecret)
}
```

### Adding Redis for OTP Storage

For production, use Redis instead of in-memory storage:

```go
// pkg/cache/redis.go

type RedisOTPStore struct {
    client *redis.Client
}

func (s *RedisOTPStore) Set(phone, otp string, expiration time.Duration) error {
    return s.client.Set(context.Background(), "otp:"+phone, otp, expiration).Err()
}

func (s *RedisOTPStore) Get(phone string) (string, error) {
    return s.client.Get(context.Background(), "otp:"+phone).Result()
}

func (s *RedisOTPStore) Delete(phone string) error {
    return s.client.Del(context.Background(), "otp:"+phone).Err()
}
```

### Adding Rate Limiting

Prevent abuse with rate limiting middleware:

```go
// internal/middleware/ratelimit.go

func RateLimitMiddleware(requests int, duration time.Duration) gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Every(duration), requests)

    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(429, gin.H{"error": "too_many_requests"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

Apply to OTP routes:

```go
authRoutes.POST("/send-otp",
    middleware.RateLimitMiddleware(3, time.Minute),
    auth.SendOTPHandler,
)
```

---

## Security Best Practices

1. **Use HTTPS in Production**
   - Never transmit tokens over HTTP
   - Use TLS 1.2 or higher

2. **Secure Token Storage**
   - Client-side: Use HttpOnly cookies or secure storage
   - Never store tokens in localStorage for sensitive apps
   - Consider using secure, encrypted storage on mobile

3. **Validate All Inputs**
   - Phone numbers are validated and normalized
   - OTP format is strictly enforced (6 digits)

4. **Implement Rate Limiting**
   - Limit OTP requests per phone number
   - Limit verification attempts
   - Protect against brute force attacks

5. **Monitor and Log**
   - Log all authentication attempts
   - Monitor for suspicious patterns
   - Alert on unusual activity

6. **Token Blacklisting**
   - Implement Redis-based token blacklist for logout
   - Invalidate all tokens on password change
   - Set up token revocation endpoint

---

## Troubleshooting

### OTP Not Received
- Check server console logs (mock client prints to console)
- Verify phone number format (+country_code + number)
- Ensure WhatsApp client is properly configured

### "Invalid Token" Error
- Check token expiration (24 hours for access token)
- Verify Authorization header format: `Bearer {token}`
- Ensure JWT_SECRET matches between token generation and validation

### "User Not Found" After OTP Verification
- Verify MongoDB connection
- Check user creation in auth service
- Ensure database write permissions

---

## Testing

Run the test script:

```bash
chmod +x scripts/test_auth.sh
./scripts/test_auth.sh
```

Or test manually with cURL (see AUTH_API.md for examples).

---

## Next Steps

1. **Implement Restaurant Management APIs**
2. **Add Menu Item CRUD Operations**
3. **Build Order Management System**
4. **Integrate Real Payment Gateway**
5. **Add WebSocket for Real-time Updates**
6. **Implement Analytics Dashboard**

Refer to [ROADMAP.md](../ROADMAP.md) for the complete development plan.
