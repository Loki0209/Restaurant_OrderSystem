# Restaurant Ordering System

A Multi-tenant Restaurant Ordering System built with Go (Gin Framework) and MongoDB.

**Status:** ✅ Complete and Ready for Testing | 27 API Endpoints | Full Documentation

## Project Structure

This project follows the Standard Go Project Layout:

```
.
├── cmd/
│   └── server/          # Main application entry point
├── config/              # Configuration management
├── pkg/                 # Public libraries
│   └── database/        # Database connections
├── internal/            # Private application code
│   └── models/          # Data models (User, Restaurant, MenuItem, Order)
├── go.mod              # Go module definition
├── .env.example        # Environment variables template
└── ROADMAP.md          # Development roadmap and future features
```

## Prerequisites

- Go 1.21 or higher
- MongoDB
- Redis (optional, for future features)

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your environment variables:
   ```bash
   cp .env.example .env
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Run the application:
   ```bash
   go run cmd/server/main.go
   ```

## Environment Variables

- `MONGO_URI` - MongoDB connection string
- `JWT_SECRET` - Secret key for JWT token generation
- `TWILIO_SID` - Twilio Account SID (for SMS notifications)
- `TWILIO_TOKEN` - Twilio Auth Token
- `REDIS_URL` - Redis connection URL
- `PORT` - Server port (default: 8080)

## Data Models

The system includes the following MongoDB models (see [internal/models/models.go](internal/models/models.go)):

- **User** - Customer and restaurant owner profiles with phone authentication
- **Restaurant** - Multi-tenant restaurant data with QR codes and business hours
- **MenuItem** - Menu items with pricing, categories, and inventory tracking
- **Order** - Order management with status tracking and payment integration
- **OrderItem** - Individual items within orders with historical pricing

## Features

### ✅ Implemented
- **WhatsApp OTP Authentication** - Passwordless authentication via OTP
- **JWT Token Management** - Secure access and refresh tokens
- **Role-Based Access Control** - Customer, restaurant owner, and admin roles
- **User Management** - Automatic user creation and profile management
- **Restaurant & Menu Management** - Full CRUD operations for menus
- **Order Management System** - Complete order processing with server-side pricing
- **Payment Webhook** - Simulated payment gateway integration
- **Multi-Tenancy Support** - Strict restaurant isolation and ownership verification
- **Public QR Code Access** - Public endpoints for menu viewing
- **MongoDB Integration** - Complete data models and database layer
- **Middleware** - Authentication and authorization middleware

### 🚧 Coming Soon
See [ROADMAP.md](ROADMAP.md) for planned features and development phases.

## API Endpoints

### Authentication (Public)
- `POST /api/v1/auth/send-otp` - Send OTP to phone number
- `POST /api/v1/auth/verify-otp` - Verify OTP and get JWT tokens
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - Logout user

### Restaurant & Menu (Public)
- `GET /api/v1/public/restaurants` - List all active restaurants
- `GET /api/v1/public/restaurant/:id` - Get restaurant details
- `GET /api/v1/public/restaurant/:id/menu` - Get restaurant menu (QR code endpoint)

### Menu Management (Protected - Restaurant Owner/Admin)
- `POST /api/v1/admin/restaurant/item` - Create menu item
- `PATCH /api/v1/admin/restaurant/item/:id` - Update menu item (stock, price, etc.)
- `DELETE /api/v1/admin/restaurant/item/:id` - Delete menu item

### Order Management (Protected - Customer)
- `POST /api/v1/order` - Create new order (server-side pricing)
- `GET /api/v1/orders` - Get user's orders
- `GET /api/v1/order/:id` - Get order details
- `DELETE /api/v1/order/:id` - Cancel order (before payment)

### Order Management (Protected - Restaurant Owner/Admin)
- `GET /api/v1/admin/orders?restaurant_id=xxx` - Get restaurant orders
- `PATCH /api/v1/admin/order/:id/status` - Update order status

### Payment Webhook (Public)
- `POST /api/v1/payment/webhook` - Payment gateway callback

### User Profile (Protected)
- `GET /api/v1/profile` - Get current user profile

### Health Check
- `GET /health` - Returns the health status of the service and database connection

For detailed API documentation:
- **Authentication:** [docs/AUTH_API.md](docs/AUTH_API.md)
- **Restaurant & Menu:** [docs/RESTAURANT_API.md](docs/RESTAURANT_API.md)
- **Order Management:** [docs/ORDER_API.md](docs/ORDER_API.md)

## Quick Start (5 Minutes)

### 1. Start MongoDB
```bash
# Windows
net start MongoDB

# macOS/Linux
sudo systemctl start mongod
```

### 2. Set Up Test Data
```bash
mongosh restaurant_ordering_system < setup_test_data.js
```

This creates:
- 2 test users (owner: `+1234567890`, customer: `+1987654321`)
- 2 restaurants with 9 menu items
- Database indexes

### 3. Install Dependencies
```bash
go mod download
```

### 4. Start the Server
```bash
go run cmd/server/main.go
```

Server will start on `http://localhost:8080`

### 5. Run Tests
```bash
# Automated test suite (Linux/Mac)
chmod +x run_tests.sh
./run_tests.sh

# Quick interactive test (Windows)
quick_test.bat

# Manual testing
curl http://localhost:8080/health
```

## Testing

### Automated Testing
The project includes comprehensive test scripts:

- **[run_tests.sh](run_tests.sh)** - Full automated test suite (18 tests)
  - Tests all API endpoints
  - Validates authentication flow
  - Tests order creation and payment
  - Tests restaurant owner features

- **[quick_test.sh](quick_test.sh)** / **[quick_test.bat](quick_test.bat)** - Quick interactive tests
  - Fast verification of key endpoints
  - Interactive OTP entry
  - Works on both Linux/Mac and Windows

### Manual Testing

See **[TESTING_GUIDE.md](TESTING_GUIDE.md)** for comprehensive testing instructions including:
- Step-by-step testing scenarios
- Complete order flow testing
- Restaurant owner functionality testing
- Error handling tests
- Common issues and solutions

### Test Credentials

After running `setup_test_data.js`:
- **Restaurant Owner**: `+1234567890`
- **Customer**: `+1987654321`
- **OTP**: Printed in server console logs

### Quick Test Example

```bash
# 1. Get restaurants
curl http://localhost:8080/api/v1/public/restaurants

# 2. Get menu (use restaurant_id from step 1)
curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu

# 3. Authenticate
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Check console for OTP, then verify
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'

# 4. Create order (use token from step 3)
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [{"item_id": "ITEM_ID", "quantity": 2}],
    "delivery_type": "dine_in",
    "table_number": "A5"
  }'
```

## Development

### Running the server
```bash
go run cmd/server/main.go
```

### Building the binary
```bash
go build -o bin/server cmd/server/main.go
```

### Development Mode
The server runs in debug mode by default (configured in `.env`):
```env
GIN_MODE=debug
```

For production, change to:
```env
GIN_MODE=release
```

## Documentation

### Getting Started
- **[GET_STARTED.md](GET_STARTED.md)** - Quick start guide (5 minutes)
- **[TESTING_GUIDE.md](TESTING_GUIDE.md)** - Comprehensive testing instructions
- **[PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)** - Complete project overview

### API Documentation
- **[docs/API_ROUTES_SUMMARY.md](docs/API_ROUTES_SUMMARY.md)** - Complete API reference (27 endpoints)
- **[docs/AUTH_API.md](docs/AUTH_API.md)** - Authentication endpoints
- **[docs/RESTAURANT_API.md](docs/RESTAURANT_API.md)** - Restaurant & menu endpoints
- **[docs/ORDER_API.md](docs/ORDER_API.md)** - Order management endpoints

### Technical Documentation
- **[docs/DATA_MODELS.md](docs/DATA_MODELS.md)** - Database schema and models
- **[docs/AUTHENTICATION_GUIDE.md](docs/AUTHENTICATION_GUIDE.md)** - Auth implementation details
- **[ROADMAP.md](ROADMAP.md)** - Future features and architecture

## Key Features

- ✅ **Server-Side Price Calculation** - Prevents price manipulation
- ✅ **Multi-Tenant Architecture** - Complete restaurant isolation
- ✅ **WhatsApp OTP Authentication** - Passwordless login
- ✅ **JWT Token Management** - Secure access control
- ✅ **Role-Based Authorization** - Customer, Owner, Admin roles
- ✅ **Order Processing** - Complete order lifecycle management
- ✅ **Payment Integration** - Webhook support for payment gateways
- ✅ **Stock Management** - Real-time inventory tracking

## Security Features

- Server-side price calculation (never trust client)
- JWT authentication for protected routes
- Role-based access control
- Multi-tenant data isolation
- Stock validation before orders
- Order ownership verification
- Restaurant ownership verification

## Production Checklist

Before deploying to production:

- [ ] Change `JWT_SECRET` to a secure random string
- [ ] Set `GIN_MODE=release` in `.env`
- [ ] Enable MongoDB authentication
- [ ] Implement rate limiting
- [ ] Set up HTTPS/TLS
- [ ] Implement webhook signature verification
- [ ] Configure proper logging and monitoring
- [ ] Set up backup strategy for MongoDB

## License

MIT
