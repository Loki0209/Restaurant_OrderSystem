# Order Management API Documentation

## Overview

The Order Management System provides complete order processing with:
- **Server-side price calculation** - Never trusts client pricing
- **Stock validation** - Checks item availability
- **Multi-tenant isolation** - Strict restaurant filtering
- **Payment webhook** - Simulated payment gateway integration
- **Order status tracking** - From pending to completed

---

## Base URL
```
http://localhost:8080/api/v1
```

---

## Customer Endpoints (Protected - Authentication Required)

All customer endpoints require JWT authentication.

**Authentication Header:**
```
Authorization: Bearer {your_jwt_token}
```

---

### 1. Create Order

Create a new order with server-side price calculation.

**Endpoint:** `POST /order`

**Security:** Prices are ALWAYS calculated server-side from the database. Client-provided prices are completely ignored.

**Request Headers:**
```
Authorization: Bearer {your_jwt_token}
Content-Type: application/json
```

**Request Body:**
```json
{
  "restaurant_id": "507f1f77bcf86cd799439011",
  "items": [
    {
      "item_id": "507f1f77bcf86cd799439012",
      "quantity": 2,
      "notes": "Extra cheese please"
    },
    {
      "item_id": "507f1f77bcf86cd799439013",
      "quantity": 1,
      "notes": "No onions"
    }
  ],
  "delivery_type": "dine_in",
  "table_number": "A5",
  "customer_notes": "Please serve quickly"
}
```

**Required Fields:**
- `restaurant_id` (string) - Restaurant ObjectID
- `items` (array) - At least one item required
  - `item_id` (string) - Menu item ObjectID
  - `quantity` (int) - Must be > 0
  - `notes` (string) - Optional special instructions
- `delivery_type` (string) - Must be: "dine_in", "takeaway", or "delivery"

**Conditional Requirements:**
- If `delivery_type` is "dine_in": `table_number` is required
- If `delivery_type` is "delivery": `delivery_address` is required

**Response (201 Created):**
```json
{
  "success": true,
  "message": "Order created successfully",
  "data": {
    "id": "507f1f77bcf86cd799439020",
    "order_number": "ORD-20240115-143022-456",
    "user_id": "507f1f77bcf86cd799439010",
    "restaurant_id": "507f1f77bcf86cd799439011",
    "items": [
      {
        "item_id": "507f1f77bcf86cd799439012",
        "item_name": "Margherita Pizza",
        "quantity": 2,
        "unit_price": 12.99,
        "total_price": 25.98,
        "notes": "Extra cheese please"
      },
      {
        "item_id": "507f1f77bcf86cd799439013",
        "item_name": "Caesar Salad",
        "quantity": 1,
        "unit_price": 8.99,
        "total_price": 8.99,
        "notes": "No onions"
      }
    ],
    "total_amount": 34.97,
    "tax_amount": 3.50,
    "delivery_fee": 0.00,
    "grand_total": 38.47,
    "status": "pending",
    "payment_status": "pending",
    "delivery_type": "dine_in",
    "table_number": "A5",
    "customer_notes": "Please serve quickly",
    "created_at": "2024-01-15T14:30:22Z",
    "updated_at": "2024-01-15T14:30:22Z"
  }
}
```

**Price Calculation Logic:**
```
1. Fetch each item from database
2. Use server-side price (menuItem.Price)
3. Calculate item total: quantity * unit_price
4. Sum all items = total_amount
5. Calculate tax: total_amount * 0.10 (10%)
6. Add delivery fee: $5.00 if delivery_type = "delivery"
7. grand_total = total_amount + tax_amount + delivery_fee
```

**Error Responses:**

400 Bad Request - Missing required field:
```json
{
  "error": "missing_table_number",
  "message": "Table number is required for dine-in orders"
}
```

400 Bad Request - Item out of stock:
```json
{
  "error": "order_creation_failed",
  "message": "item Margherita Pizza is out of stock"
}
```

400 Bad Request - Item doesn't belong to restaurant:
```json
{
  "error": "order_creation_failed",
  "message": "item 507f1f77bcf86cd799439012 does not belong to this restaurant"
}
```

404 Not Found - Restaurant not found:
```json
{
  "error": "restaurant_not_found",
  "message": "Restaurant not found or is not active"
}
```

---

### 2. Get User Orders

Retrieve all orders for the authenticated user.

**Endpoint:** `GET /orders`

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| page | int | 1 | Page number |
| limit | int | 10 | Items per page (max 100) |

**Request Example:**
```bash
curl -X GET "http://localhost:8080/api/v1/orders?page=1&limit=10" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**
```json
{
  "success": true,
  "data": [
    {
      "id": "507f1f77bcf86cd799439020",
      "order_number": "ORD-20240115-143022-456",
      "user_id": "507f1f77bcf86cd799439010",
      "restaurant_id": "507f1f77bcf86cd799439011",
      "items": [...],
      "total_amount": 34.97,
      "grand_total": 38.47,
      "status": "paid",
      "payment_status": "completed",
      "created_at": "2024-01-15T14:30:22Z"
    }
  ],
  "total": 25,
  "page": 1,
  "limit": 10
}
```

---

### 3. Get Order Details

Retrieve detailed information about a specific order.

**Endpoint:** `GET /order/:id`

**URL Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Order ObjectID |

**Request Example:**
```bash
curl -X GET "http://localhost:8080/api/v1/order/507f1f77bcf86cd799439020" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "id": "507f1f77bcf86cd799439020",
    "order_number": "ORD-20240115-143022-456",
    "user_id": "507f1f77bcf86cd799439010",
    "restaurant_id": "507f1f77bcf86cd799439011",
    "items": [
      {
        "item_id": "507f1f77bcf86cd799439012",
        "item_name": "Margherita Pizza",
        "quantity": 2,
        "unit_price": 12.99,
        "total_price": 25.98,
        "notes": "Extra cheese please"
      }
    ],
    "total_amount": 34.97,
    "tax_amount": 3.50,
    "delivery_fee": 0.00,
    "grand_total": 38.47,
    "status": "preparing",
    "payment_status": "completed",
    "payment_method": "card",
    "delivery_type": "dine_in",
    "table_number": "A5",
    "customer_notes": "Please serve quickly",
    "created_at": "2024-01-15T14:30:22Z",
    "updated_at": "2024-01-15T14:35:00Z"
  }
}
```

**Error Responses:**

403 Forbidden - Don't own order:
```json
{
  "error": "forbidden",
  "message": "You don't have access to this order"
}
```

404 Not Found:
```json
{
  "error": "order_not_found",
  "message": "Order not found"
}
```

---

### 4. Cancel Order

Cancel an order (only if payment is pending).

**Endpoint:** `DELETE /order/:id`

**Request Example:**
```bash
curl -X DELETE "http://localhost:8080/api/v1/order/507f1f77bcf86cd799439020" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Order cancelled successfully"
}
```

**Error Responses:**

400 Bad Request - Already paid:
```json
{
  "error": "cancel_failed",
  "message": "cannot cancel order that has been paid"
}
```

---

## Restaurant Owner Endpoints (Protected - Owner/Admin Role)

Requires authentication + `restaurant_owner` or `admin` role.

---

### 5. Get Restaurant Orders

Retrieve all orders for a specific restaurant.

**Endpoint:** `GET /admin/orders`

**Query Parameters:**
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| restaurant_id | string | Yes | Restaurant ObjectID |
| page | int | No | Page number (default: 1) |
| limit | int | No | Items per page (default: 20, max: 100) |

**Request Example:**
```bash
curl -X GET "http://localhost:8080/api/v1/admin/orders?restaurant_id=507f1f77bcf86cd799439011&page=1&limit=20" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**
```json
{
  "success": true,
  "data": [
    {
      "id": "507f1f77bcf86cd799439020",
      "order_number": "ORD-20240115-143022-456",
      "user_id": "507f1f77bcf86cd799439010",
      "restaurant_id": "507f1f77bcf86cd799439011",
      "items": [...],
      "grand_total": 38.47,
      "status": "preparing",
      "payment_status": "completed",
      "delivery_type": "dine_in",
      "table_number": "A5",
      "created_at": "2024-01-15T14:30:22Z"
    }
  ],
  "total": 150,
  "page": 1,
  "limit": 20
}
```

**Error Responses:**

403 Forbidden - Don't own restaurant:
```json
{
  "error": "forbidden",
  "message": "You don't own this restaurant"
}
```

---

### 6. Update Order Status

Update the status of an order (restaurant owner only).

**Endpoint:** `PATCH /admin/order/:id/status`

**Request Headers:**
```
Authorization: Bearer {your_jwt_token}
Content-Type: application/json
```

**Request Body:**
```json
{
  "status": "preparing"
}
```

**Valid Status Values:**
- `pending` - Order placed, awaiting payment
- `paid` - Payment received
- `preparing` - Kitchen is preparing
- `completed` - Order ready/delivered
- `cancelled` - Order cancelled

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/admin/order/507f1f77bcf86cd799439020/status" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "preparing"}'
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Order status updated successfully"
}
```

**Error Responses:**

403 Forbidden - Don't own restaurant:
```json
{
  "error": "forbidden",
  "message": "You don't own this restaurant"
}
```

---

## Payment Webhook (Public - No Authentication)

Simulates a payment gateway callback.

---

### 7. Payment Webhook

Receives payment status updates from payment gateway.

**Endpoint:** `POST /payment/webhook`

**⚠️ Important:** In production, this endpoint should:
1. Verify webhook signature from payment gateway
2. Use HTTPS only
3. Log all webhook calls
4. Handle idempotency

**Request Body:**
```json
{
  "order_id": "507f1f77bcf86cd799439020",
  "payment_status": "completed",
  "payment_method": "card",
  "transaction_id": "TXN123456789",
  "amount": 38.47
}
```

**Required Fields:**
- `order_id` (string) - Order ObjectID
- `payment_status` (string) - Must be: "pending", "completed", "failed", or "refunded"

**Optional Fields:**
- `payment_method` (string) - e.g., "card", "upi", "cash"
- `transaction_id` (string) - Payment gateway transaction ID
- `amount` (float64) - Payment amount

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Payment status updated successfully"
}
```

**What Happens:**
1. Validates order exists
2. Checks if already paid (prevents duplicate payments)
3. Updates `payment_status` field
4. Updates `payment_method` if provided
5. If payment_status = "completed", updates `status` to "paid"
6. Sets `updated_at` timestamp

**Error Responses:**

400 Bad Request - Already paid:
```json
{
  "error": "already_paid",
  "message": "Order has already been paid"
}
```

404 Not Found:
```json
{
  "error": "order_not_found",
  "message": "Order not found"
}
```

---

## Order Status Flow

```
┌─────────┐
│ PENDING │  Order created, awaiting payment
└────┬────┘
     │ (Payment webhook: status=completed)
     ▼
┌─────────┐
│  PAID   │  Payment received
└────┬────┘
     │ (Restaurant updates status)
     ▼
┌──────────┐
│PREPARING │  Kitchen is preparing order
└────┬─────┘
     │ (Restaurant marks complete)
     ▼
┌──────────┐
│COMPLETED │  Order ready/delivered
└──────────┘

     OR

┌──────────┐
│CANCELLED │  Order cancelled (before payment)
└──────────┘
```

---

## Testing Scenarios

### Scenario 1: Complete Order Flow

**Step 1: Create Order**
```bash
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [
      {"item_id": "ITEM_ID_1", "quantity": 2},
      {"item_id": "ITEM_ID_2", "quantity": 1}
    ],
    "delivery_type": "dine_in",
    "table_number": "A5"
  }'
```

**Step 2: Simulate Payment (Copy order_id from response)**
```bash
curl -X POST http://localhost:8080/api/v1/payment/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORDER_ID_FROM_STEP_1",
    "payment_status": "completed",
    "payment_method": "card",
    "transaction_id": "TXN123",
    "amount": 38.47
  }'
```

**Step 3: Restaurant Updates Status**
```bash
curl -X PATCH http://localhost:8080/api/v1/admin/order/ORDER_ID/status \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "preparing"}'
```

**Step 4: Mark as Completed**
```bash
curl -X PATCH http://localhost:8080/api/v1/admin/order/ORDER_ID/status \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

---

### Scenario 2: Cancel Before Payment

```bash
# Create order
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{...}'

# Cancel immediately (before payment)
curl -X DELETE http://localhost:8080/api/v1/order/ORDER_ID \
  -H "Authorization: Bearer USER_TOKEN"
```

---

## Security Features

### 1. Server-Side Price Calculation
```go
// NEVER trust client prices
for _, reqItem := range req.Items {
    // Fetch from database
    menuItem := database.GetMenuItem(reqItem.ItemID)

    // Use server-side price
    orderItem.UnitPrice = menuItem.Price  // ← From DB
    orderItem.TotalPrice = menuItem.Price * quantity
}
```

### 2. Stock Validation
```go
// Check stock before accepting order
if !menuItem.IsInStock {
    return error("item is out of stock")
}
```

### 3. Restaurant Verification
```go
// Ensure item belongs to restaurant
if menuItem.RestaurantID != order.RestaurantID {
    return error("item doesn't belong to restaurant")
}
```

### 4. Ownership Verification
```go
// Restaurant owner can only see their own orders
verifyOwnership(restaurantID, userID)
```

---

## Error Codes Reference

| Code | Status | Description |
|------|--------|-------------|
| `invalid_request` | 400 | Request validation failed |
| `invalid_order_id` | 400 | Order ID format invalid |
| `invalid_restaurant_id` | 400 | Restaurant ID format invalid |
| `missing_table_number` | 400 | Table number required for dine-in |
| `missing_delivery_address` | 400 | Address required for delivery |
| `invalid_order_items` | 400 | No items in order |
| `order_creation_failed` | 400 | Order creation failed (see message) |
| `cancel_failed` | 400 | Cannot cancel (usually already paid) |
| `already_paid` | 400 | Order already paid |
| `unauthorized` | 401 | Not authenticated |
| `forbidden` | 403 | Don't have access to resource |
| `order_not_found` | 404 | Order doesn't exist |
| `restaurant_not_found` | 404 | Restaurant doesn't exist or inactive |
| `fetch_failed` | 500 | Database query failed |
| `update_failed` | 500 | Update operation failed |

---

## Next Steps

1. **Implement Real Payment Gateway** - Razorpay/Stripe integration
2. **Add Order Notifications** - SMS/Email/WhatsApp to customer
3. **Real-time Updates** - WebSocket for live order tracking
4. **Kitchen Display System** - Real-time order queue for restaurant
5. **Order History Export** - CSV/PDF reports
6. **Delivery Tracking** - GPS tracking for delivery orders

See [ROADMAP.md](../ROADMAP.md) for the complete development plan.
