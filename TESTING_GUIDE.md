# Complete Testing Guide

This guide will walk you through testing the entire Restaurant Ordering System from scratch.

---

## Prerequisites

Before testing, ensure you have:

1. **MongoDB** running locally or connection URI
2. **Go 1.21+** installed
3. **.env file** configured

---

## Step 1: Environment Setup

### 1.1 Configure .env file

Open `.env` and verify/update these settings:

```env
MONGO_URI=mongodb://localhost:27017
JWT_SECRET=your-super-secret-jwt-key-change-in-production
TWILIO_SID=
TWILIO_TOKEN=
REDIS_URL=redis://localhost:6379
PORT=8080
GIN_MODE=debug
```

**Important:**
- Change `JWT_SECRET` to a random secure string
- Ensure `MONGO_URI` points to your MongoDB instance

### 1.2 Start MongoDB

**Windows:**
```bash
# If MongoDB is installed as a service
net start MongoDB

# Or run mongod directly
mongod --dbpath="C:\data\db"
```

**Linux/Mac:**
```bash
# If installed as service
sudo systemctl start mongod

# Or run directly
mongod --dbpath=/data/db
```

**Verify MongoDB is running:**
```bash
mongosh
# Should connect successfully
```

---

## Step 2: Install Dependencies & Start Server

### 2.1 Install Go Dependencies

```bash
cd d:\project\Restrauntorder
go mod download
go mod tidy
```

### 2.2 Setup MongoDB Indexes (Optional but Recommended)

```bash
mongosh < scripts/setup_indexes.js
```

### 2.3 Start the Server

```bash
go run cmd/server/main.go
```

**Expected Output:**
```
Configuration loaded successfully
MongoDB initialized successfully
Auth service initialized successfully
Restaurant services initialized successfully
Order service initialized successfully
Starting server on :8080
```

**Keep this terminal open!**

---

## Step 3: Test System Health

Open a **new terminal** and run:

```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "healthy",
  "database": "connected",
  "service": "restaurant-ordering-system"
}
```

✅ **If you see this, your system is running correctly!**

---

## Step 4: Setup Test Data

We need to manually create test data in MongoDB since we haven't implemented restaurant creation endpoints yet.

### 4.1 Create Test Restaurant & Menu Items

Open `mongosh` and run:

```javascript
use restaurant_ordering_system

// Create a test restaurant
db.restaurants.insertOne({
  _id: ObjectId(),
  name: "Test Pizza Place",
  owner_user_id: ObjectId("507f1f77bcf86cd799439011"),
  whatsapp_number: "+1234567890",
  phone_number: "+1234567890",
  email: "test@pizzaplace.com",
  address: "123 Test Street, Test City",
  description: "Best pizza in town",
  qr_code_link: "https://yourapp.com/r/" + ObjectId().toString(),
  logo_url: "",
  is_active: true,
  business_hours: {
    monday: { open: "09:00", close: "22:00", is_closed: false }
  },
  created_at: new Date(),
  updated_at: new Date()
})

// Save the restaurant ID (you'll need it)
var restaurantId = db.restaurants.findOne({name: "Test Pizza Place"})._id
print("Restaurant ID: " + restaurantId)

// Create menu items
db.menu_items.insertMany([
  {
    _id: ObjectId(),
    restaurant_id: restaurantId,
    name: "Margherita Pizza",
    description: "Classic pizza with tomato and mozzarella",
    price: 12.99,
    image_url: "",
    category: "main_course",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: false,
    spiciness: "mild",
    prep_time: 20,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    _id: ObjectId(),
    restaurant_id: restaurantId,
    name: "Caesar Salad",
    description: "Fresh romaine lettuce with caesar dressing",
    price: 8.99,
    image_url: "",
    category: "appetizer",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: false,
    spiciness: "mild",
    prep_time: 10,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    _id: ObjectId(),
    restaurant_id: restaurantId,
    name: "Coca Cola",
    description: "Refreshing soft drink",
    price: 2.99,
    image_url: "",
    category: "beverage",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: true,
    spiciness: "",
    prep_time: 1,
    created_at: new Date(),
    updated_at: new Date()
  }
])

// Get menu item IDs (you'll need these)
db.menu_items.find({restaurant_id: restaurantId}, {_id: 1, name: 1}).forEach(function(item) {
  print(item.name + ": " + item._id)
})
```

**Save these IDs!** You'll need them for testing.

---

## Step 5: Test Public Endpoints (No Auth)

### 5.1 List All Restaurants

```bash
curl -X GET "http://localhost:8080/api/v1/public/restaurants"
```

**Expected Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "...",
      "name": "Test Pizza Place",
      "address": "123 Test Street, Test City",
      ...
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 10
}
```

### 5.2 Get Restaurant Details

```bash
# Replace RESTAURANT_ID with your actual ID
curl -X GET "http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID"
```

### 5.3 Get Restaurant Menu (QR Code Endpoint)

```bash
curl -X GET "http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu"
```

**Expected Response:**
```json
{
  "success": true,
  "restaurant": {
    "id": "...",
    "name": "Test Pizza Place"
  },
  "menu": {
    "appetizer": [
      {
        "name": "Caesar Salad",
        "price": 8.99,
        ...
      }
    ],
    "main_course": [
      {
        "name": "Margherita Pizza",
        "price": 12.99,
        ...
      }
    ],
    "beverage": [...]
  },
  "total_items": 3
}
```

✅ **If you see menu items, public endpoints are working!**

---

## Step 6: Test Authentication

### 6.1 Send OTP

```bash
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "OTP sent successfully to your WhatsApp"
}
```

**Check your server console** - you should see:
```
📱 [WhatsApp Mock] Sending OTP to +1234567890
📱 [WhatsApp Mock] Your OTP is: 123456
```

**Copy the OTP code!**

### 6.2 Verify OTP

```bash
# Replace 123456 with your actual OTP from console
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'
```

**Expected Response:**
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

**Save the token!** Copy the entire `token` value - you'll need it for all authenticated requests.

```bash
# For easier testing, save it to a variable (PowerShell)
$TOKEN = "eyJhbGciOiJIUzI1NiIs..."

# Or in bash
TOKEN="eyJhbGciOiJIUzI1NiIs..."
```

---

## Step 7: Test Protected Endpoints

### 7.1 Get User Profile

```bash
# PowerShell
curl -X GET http://localhost:8080/api/v1/profile `
  -H "Authorization: Bearer $TOKEN"

# Bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response:**
```json
{
  "success": true,
  "user": {
    "user_id": "...",
    "phone": "+1234567890",
    "role": "customer"
  }
}
```

✅ **If this works, authentication is working correctly!**

---

## Step 8: Test Order Creation

### 8.1 Create an Order

**Replace the IDs with your actual values:**

```bash
# PowerShell
curl -X POST http://localhost:8080/api/v1/order `
  -H "Authorization: Bearer $TOKEN" `
  -H "Content-Type: application/json" `
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [
      {
        "item_id": "PIZZA_ITEM_ID",
        "quantity": 2,
        "notes": "Extra cheese please"
      },
      {
        "item_id": "SALAD_ITEM_ID",
        "quantity": 1
      }
    ],
    "delivery_type": "dine_in",
    "table_number": "A5",
    "customer_notes": "Please serve quickly"
  }'

# Bash
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [
      {"item_id": "PIZZA_ITEM_ID", "quantity": 2, "notes": "Extra cheese please"},
      {"item_id": "SALAD_ITEM_ID", "quantity": 1}
    ],
    "delivery_type": "dine_in",
    "table_number": "A5",
    "customer_notes": "Please serve quickly"
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Order created successfully",
  "data": {
    "id": "ORDER_ID",
    "order_number": "ORD-20240115-143022-456",
    "items": [
      {
        "item_name": "Margherita Pizza",
        "quantity": 2,
        "unit_price": 12.99,
        "total_price": 25.98
      },
      {
        "item_name": "Caesar Salad",
        "quantity": 1,
        "unit_price": 8.99,
        "total_price": 8.99
      }
    ],
    "total_amount": 34.97,
    "tax_amount": 3.50,
    "delivery_fee": 0.00,
    "grand_total": 38.47,
    "status": "pending",
    "payment_status": "pending"
  }
}
```

**Save the ORDER_ID!**

✅ **Notice:** Prices are calculated SERVER-SIDE! The client only sent item IDs and quantities.

### 8.2 Get User's Orders

```bash
curl -X GET http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN"
```

### 8.3 Get Order Details

```bash
curl -X GET "http://localhost:8080/api/v1/order/ORDER_ID" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Step 9: Test Payment Webhook

### 9.1 Simulate Payment Success

```bash
curl -X POST http://localhost:8080/api/v1/payment/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORDER_ID",
    "payment_status": "completed",
    "payment_method": "card",
    "transaction_id": "TXN123456789",
    "amount": 38.47
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Payment status updated successfully"
}
```

**Check server logs** - should see:
```
Payment webhook processed for order ORDER_ID: completed
```

### 9.2 Verify Order Status Changed

```bash
curl -X GET "http://localhost:8080/api/v1/order/ORDER_ID" \
  -H "Authorization: Bearer $TOKEN"
```

**Expected:** `status` should now be `"paid"` and `payment_status` should be `"completed"`

✅ **Payment webhook is working!**

---

## Step 10: Test Restaurant Owner Functions

### 10.1 Change User Role to Restaurant Owner

In `mongosh`:

```javascript
use restaurant_ordering_system

// Update user role
db.users.updateOne(
  {phone_number: "+1234567890"},
  {$set: {role: "restaurant_owner"}}
)

// Update restaurant owner to match user
var userId = db.users.findOne({phone_number: "+1234567890"})._id
db.restaurants.updateOne(
  {name: "Test Pizza Place"},
  {$set: {owner_user_id: userId}}
)

print("User is now restaurant owner")
```

### 10.2 Re-authenticate to Get New Token

```bash
# Send OTP again
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Verify with OTP from console
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "OTP_CODE"}'
```

**Save the new OWNER_TOKEN!**

### 10.3 Get Restaurant Orders

```bash
curl -X GET "http://localhost:8080/api/v1/admin/orders?restaurant_id=RESTAURANT_ID" \
  -H "Authorization: Bearer OWNER_TOKEN"
```

**Expected:** Should see the order you created!

### 10.4 Update Order Status

```bash
curl -X PATCH "http://localhost:8080/api/v1/admin/order/ORDER_ID/status" \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "preparing"}'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Order status updated successfully"
}
```

### 10.5 Mark Order as Completed

```bash
curl -X PATCH "http://localhost:8080/api/v1/admin/order/ORDER_ID/status" \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

✅ **Restaurant owner functions are working!**

---

## Step 11: Test Menu Management

### 11.1 Create New Menu Item

```bash
curl -X POST http://localhost:8080/api/v1/admin/restaurant/item \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "name": "Pepperoni Pizza",
    "description": "Pizza with pepperoni",
    "price": 14.99,
    "category": "main_course",
    "is_vegetarian": false
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Menu item created successfully",
  "data": {
    "id": "NEW_ITEM_ID",
    "name": "Pepperoni Pizza",
    "price": 14.99,
    ...
  }
}
```

### 11.2 Update Menu Item Stock

```bash
curl -X PATCH "http://localhost:8080/api/v1/admin/restaurant/item/NEW_ITEM_ID" \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"is_in_stock": false}'
```

### 11.3 Verify Item Hidden from Public Menu

```bash
curl -X GET "http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu"
```

**Expected:** New item should NOT appear (because `is_in_stock: false`)

---

## Step 12: Test Error Handling

### 12.1 Test Invalid Token

```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer invalid_token"
```

**Expected:** 401 Unauthorized

### 12.2 Test Accessing Other User's Order

Create another user, then try to access first user's order with second user's token.

**Expected:** 403 Forbidden

### 12.3 Test Order with Invalid Item

```bash
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [{"item_id": "507f1f77bcf86cd799439999", "quantity": 1}],
    "delivery_type": "dine_in",
    "table_number": "A1"
  }'
```

**Expected:** 400 Bad Request - Item not found

---

## Common Issues & Solutions

### Issue 1: "Connection refused" on MongoDB
**Solution:** Ensure MongoDB is running
```bash
mongod --dbpath=/data/db
```

### Issue 2: "Failed to load configuration"
**Solution:** Ensure `.env` file exists with `JWT_SECRET` set

### Issue 3: OTP not showing in console
**Solution:** Ensure server is running in debug mode (`GIN_MODE=debug` in `.env`)

### Issue 4: "Restaurant not found"
**Solution:** Ensure you created test data in Step 4

### Issue 5: "Invalid token"
**Solution:** Token may have expired (24h), re-authenticate to get new token

---

## Success Checklist

✅ Server starts without errors
✅ Health check returns "healthy"
✅ Can list restaurants
✅ Can view menu
✅ Can send and verify OTP
✅ Can get user profile
✅ Can create order with server-side pricing
✅ Payment webhook updates order status
✅ Restaurant owner can view orders
✅ Restaurant owner can update order status
✅ Restaurant owner can manage menu items
✅ Error handling works correctly

---

## Next Steps

1. **Test with Postman** - Import the API routes and test interactively
2. **Load Testing** - Test with multiple concurrent orders
3. **Integration Testing** - Write automated tests
4. **Production Deployment** - Deploy to a server
5. **Add Real Payment Gateway** - Integrate Razorpay/Stripe

Congratulations! Your Restaurant Ordering System is fully tested and working! 🎉
