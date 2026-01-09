# Quick Reference Card

## Essential Commands

### Start MongoDB
```bash
# Windows
net start MongoDB

# macOS/Linux
sudo systemctl start mongod
```

### Setup Test Data (First Time Only)
```bash
mongosh restaurant_ordering_system < setup_test_data.js
```

### Start Server
```bash
go run cmd/server/main.go
```

### Run Tests
```bash
# Full test suite (Linux/Mac)
./run_tests.sh

# Quick test (Windows)
quick_test.bat

# Health check
curl http://localhost:8080/health
```

## Test Credentials

| User Type | Phone Number | Role |
|-----------|--------------|------|
| Restaurant Owner | `+1234567890` | `restaurant_owner` |
| Customer | `+1987654321` | `customer` |

**Note:** OTP is printed in server console logs

## Quick API Test Flow

```bash
# 1. Get restaurants
curl http://localhost:8080/api/v1/public/restaurants

# 2. Get menu (copy restaurant_id from step 1)
curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu

# 3. Send OTP
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# 4. Verify OTP (check console for OTP)
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "YOUR_OTP"}'

# Save the token from response!

# 5. Create order
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "RESTAURANT_ID",
    "items": [{"item_id": "ITEM_ID", "quantity": 2}],
    "delivery_type": "dine_in",
    "table_number": "A5"
  }'

# Save the order_id from response!

# 6. Simulate payment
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

## Getting IDs

### Get Restaurant ID
```bash
curl http://localhost:8080/api/v1/public/restaurants | jq '.data[0].id' -r
```

### Get Menu Item ID
```bash
curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu | jq '.data[0].id' -r
```

### MongoDB Query
```bash
mongosh restaurant_ordering_system --eval "db.restaurants.findOne({}, {_id: 1})"
```

## Common Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/health` | No | Health check |
| GET | `/api/v1/public/restaurants` | No | List restaurants |
| GET | `/api/v1/public/restaurant/:id/menu` | No | Get menu |
| POST | `/api/v1/auth/send-otp` | No | Send OTP |
| POST | `/api/v1/auth/verify-otp` | No | Verify OTP |
| GET | `/api/v1/profile` | Yes | User profile |
| POST | `/api/v1/order` | Yes | Create order |
| GET | `/api/v1/orders` | Yes | User orders |
| POST | `/api/v1/payment/webhook` | No | Payment callback |

## Troubleshooting

### Server won't start
```bash
# Check MongoDB is running
mongosh

# Check port is free
netstat -ano | findstr :8080   # Windows
lsof -i :8080                   # Linux/Mac
```

### No test data
```bash
mongosh restaurant_ordering_system < setup_test_data.js
```

### Invalid token error
- Check format: `Authorization: Bearer TOKEN`
- Token expires in 24 hours - login again
- Ensure JWT_SECRET hasn't changed

### Order creation fails
```bash
# Verify restaurant and item exist
curl http://localhost:8080/api/v1/public/restaurant/RESTAURANT_ID/menu

# Check item is in stock
```

## Environment Variables

Located in `.env`:

```env
MONGO_URI=mongodb://localhost:27017
JWT_SECRET=your-secret-key-change-this-in-production
PORT=8080
GIN_MODE=debug
```

## Project Files

| File | Purpose |
|------|---------|
| [GET_STARTED.md](GET_STARTED.md) | Quick start guide |
| [TESTING_GUIDE.md](TESTING_GUIDE.md) | Comprehensive testing |
| [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) | Project overview |
| [docs/API_ROUTES_SUMMARY.md](docs/API_ROUTES_SUMMARY.md) | All 27 endpoints |
| [run_tests.sh](run_tests.sh) | Automated tests |
| [setup_test_data.js](setup_test_data.js) | Test data script |

## Server Output

When server starts successfully:
```
Configuration loaded successfully
MongoDB initialized successfully
Auth service initialized successfully
Restaurant services initialized successfully
Order service initialized successfully
Starting server on :8080
```

When OTP is sent:
```
📱 [WhatsApp Mock] Sending OTP to +1234567890
📱 [WhatsApp Mock] Your OTP is: 123456
📱 [WhatsApp Mock] This OTP will expire in 5 minutes
```

## Order Status Flow

```
pending → paid → preparing → completed
         ↓
    cancelled (if payment pending)
```

## Payment Status Flow

```
pending → completed
        ↓
      failed → refunded
```

## Quick Tips

1. **Always start MongoDB first** before running the server
2. **Run test data setup once** after installing MongoDB
3. **Check server console** for OTP codes during testing
4. **Save tokens and IDs** when testing manually
5. **Use automated tests** for faster validation

## Need Help?

- **Setup Issues**: See [GET_STARTED.md](GET_STARTED.md)
- **Testing**: See [TESTING_GUIDE.md](TESTING_GUIDE.md)
- **API Reference**: See [docs/API_ROUTES_SUMMARY.md](docs/API_ROUTES_SUMMARY.md)
- **Architecture**: See [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)

---

**Base URL:** `http://localhost:8080`

**API Base:** `http://localhost:8080/api/v1`
