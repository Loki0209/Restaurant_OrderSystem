# Getting Started Guide

This guide will help you quickly set up and test the Restaurant Ordering System.

## Prerequisites

1. **Go** (version 1.21 or higher)
   ```bash
   go version
   ```

2. **MongoDB** (version 6.0 or higher)
   ```bash
   mongod --version
   ```

3. **curl** (for API testing)
   ```bash
   curl --version
   ```

## Quick Start (5 Minutes)

### Step 1: Start MongoDB

**Windows:**
```bash
# Start MongoDB service
net start MongoDB

# Or run MongoDB directly
"C:\Program Files\MongoDB\Server\7.0\bin\mongod.exe" --dbpath="C:\data\db"
```

**macOS/Linux:**
```bash
# Start MongoDB service
sudo systemctl start mongod

# Or run MongoDB directly
mongod --dbpath=/data/db
```

### Step 2: Verify MongoDB is Running

```bash
mongosh
# You should see MongoDB shell prompt
# Type 'exit' to quit
```

### Step 3: Set Up Test Data

```bash
# Load test data into MongoDB
mongosh restaurant_ordering_system < setup_test_data.js
```

This creates:
- 2 test users (owner and customer)
- 2 restaurants (The Golden Spoon and Burger Palace)
- 9 menu items across both restaurants
- Necessary database indexes

**Test Phone Numbers:**
- Restaurant Owner: `+1234567890`
- Customer: `+1987654321`

### Step 4: Install Go Dependencies

```bash
go mod download
```

### Step 5: Configure Environment

The `.env` file is already configured with default values:

```env
MONGO_URI=mongodb://localhost:27017
JWT_SECRET=your-secret-key-change-this-in-production
PORT=8080
GIN_MODE=debug
```

**Note:** For production, change the `JWT_SECRET` to a secure random string.

### Step 6: Start the Server

```bash
go run cmd/server/main.go
```

You should see:
```
Configuration loaded successfully
MongoDB initialized successfully
Auth service initialized successfully
Restaurant services initialized successfully
Order service initialized successfully
Starting server on :8080
```

### Step 7: Test the System

**Option A: Using the Quick Test Script (Recommended)**

**Linux/macOS:**
```bash
chmod +x quick_test.sh
./quick_test.sh
```

**Windows:**
```bash
quick_test.bat
```

**Option B: Manual Testing with curl**

1. **Health Check:**
   ```bash
   curl http://localhost:8080/health
   ```

2. **List Restaurants:**
   ```bash
   curl http://localhost:8080/api/v1/public/restaurants
   ```

3. **Get Restaurant Menu:**
   ```bash
   # Replace RESTAURANT_ID with actual ID from step 2
   curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu
   ```

4. **Authenticate (Send OTP):**
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/send-otp \
     -H "Content-Type: application/json" \
     -d '{"phone_number": "+1234567890"}'
   ```

5. **Check Server Console for OTP** (e.g., `123456`)

6. **Verify OTP:**
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
     -H "Content-Type: application/json" \
     -d '{"phone_number": "+1234567890", "otp": "123456"}'
   ```

   Save the `token` from the response.

7. **Create an Order:**
   ```bash
   curl -X POST http://localhost:8080/api/v1/order \
     -H "Authorization: Bearer YOUR_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
       "restaurant_id": "RESTAURANT_ID",
       "items": [
         {"item_id": "ITEM_ID", "quantity": 2}
       ],
       "delivery_type": "dine_in",
       "table_number": "A5"
     }'
   ```

8. **Simulate Payment:**
   ```bash
   curl -X POST http://localhost:8080/api/v1/payment/webhook \
     -H "Content-Type: application/json" \
     -d '{
       "order_id": "ORDER_ID",
       "payment_status": "completed",
       "payment_method": "card"
     }'
   ```

## Getting IDs for Testing

### Get Restaurant IDs

```bash
# Using mongosh
mongosh restaurant_ordering_system --eval "db.restaurants.find({}, {name: 1})"
```

**Or with curl:**
```bash
curl http://localhost:8080/api/v1/public/restaurants | jq '.data[].id'
```

### Get Menu Item IDs

```bash
# Using mongosh (replace RESTAURANT_ID)
mongosh restaurant_ordering_system --eval "db.menu_items.find({restaurant_id: ObjectId('RESTAURANT_ID')}, {name: 1})"
```

**Or with curl:**
```bash
curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu | jq '.data[].id'
```

## Complete Testing Flow

Here's a complete flow from browsing to ordering:

```bash
# 1. Browse restaurants
curl http://localhost:8080/api/v1/public/restaurants

# 2. View menu (copy a restaurant_id from step 1)
curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu

# 3. Authenticate
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# 4. Check console for OTP, then verify (e.g., OTP: 123456)
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'

# Save the token from response

# 5. Create order (copy item_id from step 2)
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [{"item_id": "ITEM_ID", "quantity": 2}],
    "delivery_type": "dine_in",
    "table_number": "A5"
  }'

# Save the order_id from response

# 6. Pay for order (simulate payment)
curl -X POST http://localhost:8080/api/v1/payment/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORDER_ID",
    "payment_status": "completed",
    "payment_method": "card"
  }'

# 7. Check order status
curl http://localhost:8080/api/v1/order/ORDER_ID \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Testing Restaurant Owner Features

```bash
# 1. Authenticate as restaurant owner
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Check console for OTP
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "OTP_CODE"}'

# Save the token

# 2. View restaurant orders
curl "http://localhost:8080/api/v1/admin/orders?restaurant_id=RESTAURANT_ID" \
  -H "Authorization: Bearer OWNER_TOKEN"

# 3. Update order status
curl -X PATCH http://localhost:8080/api/v1/admin/order/ORDER_ID/status \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "preparing"}'

# 4. Add menu item
curl -X POST http://localhost:8080/api/v1/admin/restaurant/item \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "name": "New Dish",
    "description": "Delicious new item",
    "price": 15.99,
    "category": "Main Course",
    "is_in_stock": true
  }'

# 5. Update menu item stock
curl -X PATCH http://localhost:8080/api/v1/admin/restaurant/item/ITEM_ID \
  -H "Authorization: Bearer OWNER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"is_in_stock": false}'
```

## Common Issues and Solutions

### Issue 1: "Failed to connect to MongoDB"

**Solution:**
```bash
# Check if MongoDB is running
mongosh

# If not, start MongoDB
# Windows:
net start MongoDB

# macOS/Linux:
sudo systemctl start mongod
```

### Issue 2: "Port 8080 already in use"

**Solution:**
```bash
# Change port in .env file
PORT=3000

# Or kill process using port 8080
# Windows:
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# macOS/Linux:
lsof -i :8080
kill -9 <PID>
```

### Issue 3: "Invalid JWT token"

**Solution:**
- Make sure you're using the correct token format: `Bearer TOKEN`
- Token expires after 24 hours - get a new one by logging in again
- Check that JWT_SECRET in .env matches the one used to generate the token

### Issue 4: "Order creation fails - item not found"

**Solution:**
- Make sure you're using valid ObjectIDs for restaurant_id and item_id
- Run the test data setup script again: `mongosh restaurant_ordering_system < setup_test_data.js`
- Verify items exist: `curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu`

## Next Steps

1. **Explore the API**: See [docs/API_ROUTES_SUMMARY.md](docs/API_ROUTES_SUMMARY.md) for all 27 endpoints

2. **Read Detailed Testing Guide**: See [TESTING_GUIDE.md](TESTING_GUIDE.md) for comprehensive testing scenarios

3. **Review Architecture**: See [ROADMAP.md](ROADMAP.md) for project structure and future enhancements

4. **Check Data Models**: See [docs/DATA_MODELS.md](docs/DATA_MODELS.md) for database schema

## Production Considerations

Before deploying to production:

1. **Change JWT_SECRET** to a secure random string
2. **Set GIN_MODE=release** for production mode
3. **Use proper MongoDB authentication** (username/password)
4. **Enable HTTPS** for all endpoints
5. **Implement rate limiting** on authentication endpoints
6. **Set up proper logging** and monitoring
7. **Implement webhook signature verification** for payment callbacks
8. **Use environment-specific configurations**

## Support

For issues or questions:
1. Check [TESTING_GUIDE.md](TESTING_GUIDE.md) for detailed troubleshooting
2. Review [docs/API_ROUTES_SUMMARY.md](docs/API_ROUTES_SUMMARY.md) for API reference
3. See [ROADMAP.md](ROADMAP.md) for planned features

---

**Happy Testing!** 🚀
