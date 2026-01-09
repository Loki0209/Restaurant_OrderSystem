# Quick Start Guide

Get your Restaurant Ordering System up and running in 5 minutes!

## Prerequisites

- Go 1.21 or higher
- MongoDB running locally or connection URI
- Terminal/Command Prompt

## Step 1: Configure Environment

The `.env` file is already created with default values. Update if needed:

```env
MONGO_URI=mongodb://localhost:27017
JWT_SECRET=your-secret-key-change-this-in-production
PORT=8080
```

**Important:** Change `JWT_SECRET` to a secure random string in production!

## Step 2: Start MongoDB

Make sure MongoDB is running:

```bash
# If using local MongoDB
mongod

# Or verify connection
mongosh mongodb://localhost:27017
```

## Step 3: Install Dependencies

```bash
go mod download
```

## Step 4: Run the Server

```bash
go run cmd/server/main.go
```

You should see:

```
Configuration loaded successfully
MongoDB initialized successfully
Auth service initialized successfully
Starting server on :8080
```

## Step 5: Test Authentication

### Option A: Using the Test Script

```bash
chmod +x scripts/test_auth.sh
./scripts/test_auth.sh
```

### Option B: Manual Testing

**1. Send OTP:**

```bash
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'
```

**2. Check server console for OTP** (look for a line like):
```
📱 [WhatsApp Mock] Your OTP is: 123456
```

**3. Verify OTP:**

```bash
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'
```

**Response:**
```json
{
  "success": true,
  "message": "Authentication successful",
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "...",
    "phone_number": "+1234567890",
    "role": "customer"
  }
}
```

**4. Get Profile (use token from step 3):**

```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                    Mobile/Web Client                     │
└──────────────────────┬──────────────────────────────────┘
                       │
                       │ HTTPS
                       │
┌──────────────────────▼──────────────────────────────────┐
│                  Gin HTTP Server                         │
│  ┌────────────────────────────────────────────────────┐ │
│  │  Routes:                                           │ │
│  │  • POST /auth/send-otp    (public)                │ │
│  │  • POST /auth/verify-otp  (public)                │ │
│  │  • GET  /profile          (protected)             │ │
│  └────────────────────────────────────────────────────┘ │
└──────────────────────┬──────────────────────────────────┘
                       │
        ┌──────────────┴──────────────┐
        │                             │
        ▼                             ▼
┌──────────────────┐        ┌──────────────────┐
│  Auth Service    │        │  JWT Middleware  │
│  • SendOTP       │        │  • ValidateToken │
│  • VerifyOTP     │        │  • CheckRole     │
└────────┬─────────┘        └──────────────────┘
         │
         ▼
┌──────────────────┐
│    MongoDB       │
│  • users         │
│  • restaurants   │
│  • menu_items    │
│  • orders        │
└──────────────────┘
```

## What's Included

### ✅ Completed Features

1. **Authentication System**
   - WhatsApp OTP login (mock for testing)
   - JWT token generation and validation
   - Refresh token mechanism
   - Automatic user creation

2. **Authorization**
   - Role-based access control (customer, restaurant_owner, admin)
   - Protected routes with middleware
   - Token validation

3. **Data Models**
   - User model
   - Restaurant model
   - MenuItem model
   - Order model with OrderItem

4. **API Structure**
   - RESTful API design
   - Consistent error handling
   - Health check endpoint

## Available Endpoints

### Public Endpoints
- `POST /api/v1/auth/send-otp` - Send OTP
- `POST /api/v1/auth/verify-otp` - Verify OTP and login
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - Logout
- `GET /health` - Health check

### Protected Endpoints (Requires JWT)
- `GET /api/v1/profile` - Get user profile

### Coming Soon
- Restaurant CRUD operations
- Menu management
- Order processing
- Payment integration

See [ROADMAP.md](ROADMAP.md) for the complete development plan.

## Next Steps

### 1. Implement Restaurant Management

Create restaurant CRUD handlers:

```go
// internal/handlers/restaurant_handler.go

func CreateRestaurant(c *gin.Context) {
    // Get userID from context (set by auth middleware)
    userID := c.GetString("userID")

    // Create restaurant
    // Save to MongoDB
}
```

### 2. Add Menu Management

Create menu item handlers:

```go
// internal/handlers/menu_handler.go

func CreateMenuItem(c *gin.Context) {
    // Verify restaurant ownership
    // Create menu item
}
```

### 3. Build Order System

Create order processing:

```go
// internal/handlers/order_handler.go

func CreateOrder(c *gin.Context) {
    // Validate items
    // Calculate totals
    // Process payment
    // Create order
}
```

## Troubleshooting

### "Connection refused" on MongoDB

**Solution:** Make sure MongoDB is running:
```bash
# Start MongoDB
mongod

# Or check if it's running
mongosh mongodb://localhost:27017
```

### "Failed to load configuration"

**Solution:** Make sure `.env` file exists with required variables:
```bash
cp .env.example .env
# Edit .env and set JWT_SECRET
```

### OTP not appearing

**Solution:** The OTP is printed to the console (server logs). Look for:
```
📱 [WhatsApp Mock] Your OTP is: 123456
```

### "Invalid token" error

**Solution:**
- Check token format: `Authorization: Bearer {token}`
- Verify token hasn't expired (24 hours)
- Ensure JWT_SECRET is the same between runs

## Development Workflow

1. **Start MongoDB**
   ```bash
   mongod
   ```

2. **Run Server** (in separate terminal)
   ```bash
   go run cmd/server/main.go
   ```

3. **Test API** (in separate terminal)
   ```bash
   ./scripts/test_auth.sh
   ```

4. **Make Changes**
   - Edit code
   - Save file
   - Restart server (Ctrl+C, then run again)

5. **Check Logs**
   - Server prints helpful logs
   - OTP codes appear in console
   - Errors are logged with context

## Project Structure

```
restaurant-ordering-system/
├── cmd/server/main.go              # Server entry point
├── config/config.go                # Configuration loader
├── internal/
│   ├── auth/                       # Authentication logic
│   │   ├── service.go              # Business logic
│   │   └── handler.go              # HTTP handlers
│   ├── middleware/                 # HTTP middleware
│   │   └── auth.go                 # JWT validation
│   └── models/                     # Data models
│       └── models.go               # All MongoDB models
├── pkg/
│   ├── database/mongo.go           # MongoDB connection
│   ├── utils/
│   │   ├── jwt.go                  # JWT utilities
│   │   └── helpers.go              # Helper functions
│   └── whatsapp/whatsapp.go        # WhatsApp client
├── docs/                           # Documentation
├── scripts/                        # Utility scripts
├── .env                            # Environment config
└── README.md                       # Main documentation
```

## Resources

- **API Documentation:** [docs/AUTH_API.md](docs/AUTH_API.md)
- **Implementation Guide:** [docs/AUTHENTICATION_GUIDE.md](docs/AUTHENTICATION_GUIDE.md)
- **Data Models:** [docs/DATA_MODELS.md](docs/DATA_MODELS.md)
- **Roadmap:** [ROADMAP.md](ROADMAP.md)

## Support

If you encounter issues:

1. Check the [Troubleshooting](#troubleshooting) section
2. Review the logs in your terminal
3. Verify MongoDB is running
4. Ensure all environment variables are set

## What to Build Next?

Pick a feature from the [ROADMAP.md](ROADMAP.md):

- ⭐ **Restaurant Management** (High Priority)
- ⭐ **Menu Item CRUD** (High Priority)
- ⭐ **Order Processing** (High Priority)
- 🔧 **Payment Integration** (Medium Priority)
- 🔧 **Real-time Updates** (Medium Priority)

Happy coding! 🚀
