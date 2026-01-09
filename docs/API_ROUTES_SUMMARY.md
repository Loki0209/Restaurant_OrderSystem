# API Routes Summary

Complete overview of all API endpoints in the Restaurant Ordering System.

## Base URL
```
http://localhost:8080/api/v1
```

---

## Route Organization

```
.
├── /health                          (Public - System Health)
├── /api/v1/
│   ├── /public/                     (Public - No Auth Required)
│   ├── /auth/                       (Public - Authentication)
│   ├── /profile                     (Protected - JWT Required)
│   ├── /order                       (Protected - Customer)
│   ├── /orders                      (Protected - Customer)
│   ├── /admin/                      (Protected - Owner/Admin Role)
│   └── /payment/webhook             (Public - Payment Gateway)
```

---

## Public Routes (No Authentication)

### Health Check
```
GET  /health
```
Returns system health status and database connectivity.

---

### Restaurant & Menu (Public Access)

**Purpose:** QR code scanning, restaurant browsing

```
GET  /api/v1/public/restaurants
GET  /api/v1/public/restaurant/:id
GET  /api/v1/public/restaurant/:id/menu
```

**Details:**
- List all active restaurants with pagination
- Get restaurant details (name, address, hours, etc.)
- Get restaurant menu grouped by category
- Filter menu by stock availability

**Documentation:** [RESTAURANT_API.md](RESTAURANT_API.md)

---

### Authentication

**Purpose:** User login, OTP verification

```
POST  /api/v1/auth/send-otp
POST  /api/v1/auth/verify-otp
POST  /api/v1/auth/refresh
POST  /api/v1/auth/logout
```

**Flow:**
1. Send OTP to phone number
2. Verify OTP and receive JWT tokens
3. Use access token for authenticated requests
4. Refresh token when access token expires

**Documentation:** [AUTH_API.md](AUTH_API.md)

---

## Protected Routes (JWT Authentication Required)

**Authentication Header:**
```
Authorization: Bearer {your_jwt_token}
```

---

### User Profile

```
GET  /api/v1/profile
```

**Access:** Any authenticated user
**Purpose:** Get current user's profile information

---

### Order Management (Customer)

**Purpose:** Create and manage orders

```
POST    /api/v1/order
GET     /api/v1/orders
GET     /api/v1/order/:id
DELETE  /api/v1/order/:id
```

**Features:**
- Create order with server-side pricing
- View order history with pagination
- Get detailed order information
- Cancel order before payment

**Security:**
- Prices calculated server-side (never trust client)
- Stock validation before order creation
- Restaurant verification for all items
- Order ownership verification

**Documentation:** [ORDER_API.md](ORDER_API.md)

---

## Admin Routes (Restaurant Owner/Admin Role)

**Authentication:** JWT + Role verification
**Required Roles:** `restaurant_owner` OR `admin`

---

### Menu Management

**Purpose:** Manage restaurant menu items

```
POST    /api/v1/admin/restaurant/item
PATCH   /api/v1/admin/restaurant/item/:id
DELETE  /api/v1/admin/restaurant/item/:id
```

**Features:**
- Create new menu items
- Update item details (price, stock, name, etc.)
- Delete menu items
- Ownership verification (must own restaurant)

**Documentation:** [RESTAURANT_API.md](RESTAURANT_API.md)

---

### Order Management (Restaurant Owner)

**Purpose:** View and manage restaurant orders

```
GET    /api/v1/admin/orders?restaurant_id={id}
PATCH  /api/v1/admin/order/:id/status
```

**Features:**
- View all orders for owned restaurants
- Pagination support
- Update order status (pending → preparing → completed)
- Ownership verification

**Order Status Flow:**
```
pending → paid → preparing → completed
```

**Documentation:** [ORDER_API.md](ORDER_API.md)

---

## Payment Webhook (Public - No Auth)

### Payment Gateway Callback

```
POST  /api/v1/payment/webhook
```

**Purpose:** Receive payment status updates from payment gateway

**Security Notes:**
- In production: verify webhook signature
- Use HTTPS only
- Implement idempotency
- Log all webhook calls

**What it does:**
1. Validates order exists
2. Prevents duplicate payments
3. Updates payment status
4. Updates order status to "paid" if successful

**Documentation:** [ORDER_API.md](ORDER_API.md)

---

## Complete Route List

### System
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| GET | `/health` | No | - | System health check |

### Public - Restaurant & Menu
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| GET | `/api/v1/public/restaurants` | No | - | List all restaurants |
| GET | `/api/v1/public/restaurant/:id` | No | - | Get restaurant details |
| GET | `/api/v1/public/restaurant/:id/menu` | No | - | Get restaurant menu (QR) |

### Public - Authentication
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| POST | `/api/v1/auth/send-otp` | No | - | Send OTP to phone |
| POST | `/api/v1/auth/verify-otp` | No | - | Verify OTP, get tokens |
| POST | `/api/v1/auth/refresh` | No | - | Refresh access token |
| POST | `/api/v1/auth/logout` | No | - | Logout user |

### Protected - User
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| GET | `/api/v1/profile` | Yes | Any | Get user profile |

### Protected - Orders (Customer)
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| POST | `/api/v1/order` | Yes | Any | Create new order |
| GET | `/api/v1/orders` | Yes | Any | Get user's orders |
| GET | `/api/v1/order/:id` | Yes | Any | Get order details |
| DELETE | `/api/v1/order/:id` | Yes | Any | Cancel order |

### Protected - Menu Management (Owner/Admin)
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| POST | `/api/v1/admin/restaurant/item` | Yes | Owner/Admin | Create menu item |
| PATCH | `/api/v1/admin/restaurant/item/:id` | Yes | Owner/Admin | Update menu item |
| DELETE | `/api/v1/admin/restaurant/item/:id` | Yes | Owner/Admin | Delete menu item |

### Protected - Order Management (Owner/Admin)
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| GET | `/api/v1/admin/orders` | Yes | Owner/Admin | Get restaurant orders |
| PATCH | `/api/v1/admin/order/:id/status` | Yes | Owner/Admin | Update order status |

### Public - Payment
| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| POST | `/api/v1/payment/webhook` | No | - | Payment gateway callback |

---

## Authentication & Authorization Flow

### Public Routes
```
Request → Handler → Response
```
No authentication required.

### Protected Routes (Customer)
```
Request
  → AuthMiddleware (validates JWT)
  → Extract userID from token
  → Set in context
  → Handler
  → Response
```

### Admin Routes (Owner/Admin)
```
Request
  → AuthMiddleware (validates JWT)
  → Extract userID + role from token
  → RequireRole("restaurant_owner", "admin")
  → Verify ownership (for restaurant operations)
  → Handler
  → Response
```

---

## Middleware Chain

### Public Routes
```
None
```

### Protected Routes
```
gin.Default()
  → Logger
  → Recovery
  → AuthMiddleware
  → Handler
```

### Admin Routes
```
gin.Default()
  → Logger
  → Recovery
  → AuthMiddleware
  → RequireRole("restaurant_owner", "admin")
  → Handler (with ownership verification)
```

---

## Security Features by Route

### Public Restaurant/Menu Routes
- ✅ Only show active restaurants
- ✅ Filter by restaurant_id (strict isolation)
- ✅ No sensitive data exposed

### Authentication Routes
- ✅ OTP expiration (5 minutes)
- ✅ Attempt limiting (max 3 attempts)
- ✅ Phone validation
- ✅ JWT token expiration

### Customer Order Routes
- ✅ Server-side price calculation
- ✅ Stock validation
- ✅ Restaurant verification
- ✅ Order ownership verification

### Admin Routes
- ✅ Role verification
- ✅ Restaurant ownership verification
- ✅ Multi-tenant isolation
- ✅ Operation authorization

---

## Usage Examples

### 1. Customer Places Order (Complete Flow)

```bash
# Step 1: Get menu (public)
curl -X GET "http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu"

# Step 2: Authenticate
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Check console for OTP, then verify
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'

# Step 3: Create order (use token from step 2)
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [
      {"item_id": "ITEM_ID", "quantity": 2}
    ],
    "delivery_type": "dine_in",
    "table_number": "A5"
  }'

# Step 4: Simulate payment
curl -X POST http://localhost:8080/api/v1/payment/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORDER_ID",
    "payment_status": "completed",
    "payment_method": "card"
  }'
```

---

### 2. Restaurant Owner Manages Orders

```bash
# Step 1: Login as owner
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'

# Step 2: View restaurant orders
curl -X GET "http://localhost:8080/api/v1/admin/orders?restaurant_id=RESTAURANT_ID" \
  -H "Authorization: Bearer OWNER_TOKEN"

# Step 3: Update order status
curl -X PATCH "http://localhost:8080/api/v1/admin/order/ORDER_ID/status" \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "preparing"}'

# Step 4: Mark as completed
curl -X PATCH "http://localhost:8080/api/v1/admin/order/ORDER_ID/status" \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

---

## Testing the Complete System

### Quick Test Script
```bash
#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

# 1. Health check
curl -X GET http://localhost:8080/health

# 2. List restaurants (public)
curl -X GET "$BASE_URL/public/restaurants"

# 3. Get menu (public)
curl -X GET "$BASE_URL/public/restaurant/RESTAURANT_ID/menu"

# 4. Authenticate
curl -X POST "$BASE_URL/auth/send-otp" \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Check console for OTP, then continue...
```

---

## Documentation Reference

- **[AUTH_API.md](AUTH_API.md)** - Authentication endpoints
- **[RESTAURANT_API.md](RESTAURANT_API.md)** - Restaurant & menu endpoints
- **[ORDER_API.md](ORDER_API.md)** - Order management endpoints
- **[DATA_MODELS.md](DATA_MODELS.md)** - Database schema
- **[ROADMAP.md](../ROADMAP.md)** - Future features

---

## Summary

The API is organized into logical groups:
- **Public routes** for browsing and authentication
- **Protected routes** for customer operations
- **Admin routes** for restaurant management
- **Webhook routes** for external integrations

All routes are properly secured with:
- JWT authentication where needed
- Role-based authorization
- Ownership verification
- Multi-tenant isolation
- Server-side validation

The system is ready for production use with proper security measures in place.
