# Restaurant & Menu API Documentation

## Overview

This document covers all restaurant and menu management endpoints. The system supports:
- **Public access** to restaurant listings and menus (for QR code scanning)
- **Protected access** for restaurant owners to manage their menu items
- **Multi-tenancy** with strict restaurant isolation

---

## Base URL
```
http://localhost:8080/api/v1
```

---

## Public Endpoints

### 1. List All Restaurants

Get a paginated list of all active restaurants.

**Endpoint:** `GET /public/restaurants`

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| page | int | 1 | Page number |
| limit | int | 10 | Items per page (max 100) |

**Request Example:**
```bash
curl -X GET "http://localhost:8080/api/v1/public/restaurants?page=1&limit=10"
```

**Response (200 OK):**
```json
{
  "success": true,
  "data": [
    {
      "id": "507f1f77bcf86cd799439011",
      "name": "The Great Restaurant",
      "address": "123 Main St, City",
      "phone_number": "+1234567890",
      "whatsapp_number": "+1234567890",
      "description": "Fine dining experience",
      "qr_code_link": "https://yourapp.com/r/507f1f77bcf86cd799439011",
      "logo_url": "https://example.com/logo.png",
      "is_active": true,
      "business_hours": {
        "monday": {
          "open": "09:00",
          "close": "22:00",
          "is_closed": false
        }
      },
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 25,
  "page": 1,
  "limit": 10
}
```

---

### 2. Get Restaurant Details

Get detailed information about a specific restaurant.

**Endpoint:** `GET /public/restaurant/:id`

**URL Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Restaurant ObjectID |

**Request Example:**
```bash
curl -X GET "http://localhost:8080/api/v1/public/restaurant/507f1f77bcf86cd799439011"
```

**Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "id": "507f1f77bcf86cd799439011",
    "name": "The Great Restaurant",
    "address": "123 Main St, City",
    "phone_number": "+1234567890",
    "whatsapp_number": "+1234567890",
    "email": "contact@restaurant.com",
    "description": "Fine dining experience",
    "qr_code_link": "https://yourapp.com/r/507f1f77bcf86cd799439011",
    "logo_url": "https://example.com/logo.png",
    "is_active": true,
    "business_hours": {...},
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Responses:**

404 Not Found - Restaurant not found or inactive:
```json
{
  "error": "restaurant_not_found",
  "message": "Restaurant not found or is not active"
}
```

---

### 3. Get Restaurant Menu (QR Code Endpoint)

**This is the primary endpoint for QR code scans!**

Get the complete menu for a restaurant, organized by category. Only returns items that are in stock by default.

**Endpoint:** `GET /public/restaurant/:id/menu`

**URL Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Restaurant ObjectID |

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| in_stock_only | boolean | true | Filter to show only in-stock items |

**Request Example:**
```bash
# Get only in-stock items (default)
curl -X GET "http://localhost:8080/api/v1/public/restaurant/507f1f77bcf86cd799439011/menu"

# Get all items including out of stock
curl -X GET "http://localhost:8080/api/v1/public/restaurant/507f1f77bcf86cd799439011/menu?in_stock_only=false"
```

**Response (200 OK):**
```json
{
  "success": true,
  "restaurant": {
    "id": "507f1f77bcf86cd799439011",
    "name": "The Great Restaurant",
    "address": "123 Main St, City",
    "phone_number": "+1234567890"
  },
  "menu": {
    "appetizer": [
      {
        "id": "507f1f77bcf86cd799439012",
        "restaurant_id": "507f1f77bcf86cd799439011",
        "name": "Spring Rolls",
        "description": "Crispy vegetable spring rolls",
        "price": 5.99,
        "image_url": "https://example.com/spring-rolls.jpg",
        "category": "appetizer",
        "is_in_stock": true,
        "is_vegetarian": true,
        "is_vegan": false,
        "spiciness": "mild",
        "prep_time": 10,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "main_course": [
      {
        "id": "507f1f77bcf86cd799439013",
        "restaurant_id": "507f1f77bcf86cd799439011",
        "name": "Butter Chicken",
        "description": "Creamy tomato-based curry",
        "price": 15.99,
        "image_url": "https://example.com/butter-chicken.jpg",
        "category": "main_course",
        "is_in_stock": true,
        "is_vegetarian": false,
        "is_vegan": false,
        "spiciness": "medium",
        "prep_time": 20,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "dessert": [...]
  },
  "total_items": 25
}
```

**Error Responses:**

400 Bad Request - Invalid restaurant ID:
```json
{
  "error": "invalid_restaurant_id",
  "message": "Invalid restaurant ID format"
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

## Protected Endpoints (Restaurant Owner/Admin)

All protected endpoints require authentication via JWT token.

**Authentication Header:**
```
Authorization: Bearer {your_jwt_token}
```

**Required Role:** `restaurant_owner` or `admin`

---

### 4. Create Menu Item

Add a new item to your restaurant's menu.

**Endpoint:** `POST /admin/restaurant/item`

**Request Headers:**
```
Authorization: Bearer {your_jwt_token}
Content-Type: application/json
```

**Request Body:**
```json
{
  "restaurant_id": "507f1f77bcf86cd799439011",
  "name": "Margherita Pizza",
  "description": "Classic pizza with tomato and mozzarella",
  "price": 12.99,
  "image_url": "https://example.com/pizza.jpg",
  "category": "main_course",
  "is_vegetarian": true,
  "is_vegan": false,
  "spiciness": "mild",
  "prep_time": 15
}
```

**Required Fields:**
- `restaurant_id` (string) - Must own this restaurant
- `name` (string)
- `price` (float64) - Must be > 0
- `category` (string)

**Optional Fields:**
- `description` (string)
- `image_url` (string)
- `is_vegetarian` (boolean)
- `is_vegan` (boolean)
- `spiciness` (string) - "mild", "medium", "hot"
- `prep_time` (int) - In minutes

**Response (201 Created):**
```json
{
  "success": true,
  "message": "Menu item created successfully",
  "data": {
    "id": "507f1f77bcf86cd799439014",
    "restaurant_id": "507f1f77bcf86cd799439011",
    "name": "Margherita Pizza",
    "description": "Classic pizza with tomato and mozzarella",
    "price": 12.99,
    "image_url": "https://example.com/pizza.jpg",
    "category": "main_course",
    "is_in_stock": true,
    "is_vegetarian": true,
    "is_vegan": false,
    "spiciness": "mild",
    "prep_time": 15,
    "created_at": "2024-01-15T12:00:00Z",
    "updated_at": "2024-01-15T12:00:00Z"
  }
}
```

**Error Responses:**

401 Unauthorized - Not authenticated:
```json
{
  "error": "unauthorized",
  "message": "User not authenticated"
}
```

403 Forbidden - Don't own restaurant:
```json
{
  "error": "forbidden",
  "message": "You don't own this restaurant"
}
```

400 Bad Request - Invalid data:
```json
{
  "error": "invalid_request",
  "message": "Price must be greater than 0"
}
```

---

### 5. Update Menu Item

Update an existing menu item (price, stock, etc.).

**Endpoint:** `PATCH /admin/restaurant/item/:id`

**URL Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Menu item ObjectID |

**Request Headers:**
```
Authorization: Bearer {your_jwt_token}
Content-Type: application/json
```

**Request Body (all fields optional):**
```json
{
  "name": "Margherita Pizza (Large)",
  "price": 14.99,
  "is_in_stock": true,
  "description": "Updated description",
  "image_url": "https://example.com/new-pizza.jpg",
  "category": "main_course",
  "is_vegetarian": true,
  "is_vegan": false,
  "spiciness": "mild",
  "prep_time": 20
}
```

**Note:** Only include fields you want to update. All fields are optional.

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Menu item updated successfully"
}
```

**Common Update Scenarios:**

**Update only stock status:**
```json
{
  "is_in_stock": false
}
```

**Update only price:**
```json
{
  "price": 15.99
}
```

**Update multiple fields:**
```json
{
  "price": 16.99,
  "is_in_stock": true,
  "prep_time": 25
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

404 Not Found - Item doesn't exist:
```json
{
  "error": "item_not_found",
  "message": "Menu item not found"
}
```

400 Bad Request - No fields to update:
```json
{
  "error": "no_updates",
  "message": "No fields to update"
}
```

---

### 6. Delete Menu Item

Permanently delete a menu item.

**Endpoint:** `DELETE /admin/restaurant/item/:id`

**URL Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Menu item ObjectID |

**Request Headers:**
```
Authorization: Bearer {your_jwt_token}
```

**Request Example:**
```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/restaurant/item/507f1f77bcf86cd799439014" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Menu item deleted successfully"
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

404 Not Found - Item doesn't exist:
```json
{
  "error": "item_not_found",
  "message": "Menu item not found"
}
```

---

## Security & Authorization

### Ownership Verification

All protected endpoints verify that:
1. User is authenticated (valid JWT token)
2. User has role `restaurant_owner` or `admin`
3. User owns the restaurant associated with the menu item

**Ownership Check Flow:**
```
1. Extract userID from JWT token
2. Get menu item from database
3. Get restaurant_id from menu item
4. Verify user owns restaurant with restaurant_id
5. If verified, allow operation
6. If not, return 403 Forbidden
```

### Multi-Tenancy Isolation

When fetching menu items:
- **Always** filter by `restaurant_id`
- Public endpoints only show active restaurants
- Menu items are strictly filtered by restaurant

**Example:**
```javascript
// MongoDB Query
db.menu_items.find({
  restaurant_id: ObjectId("507f1f77bcf86cd799439011"),
  is_in_stock: true
})
```

---

## Common Use Cases

### Use Case 1: Customer Scans QR Code

```
1. Customer scans QR code: https://yourapp.com/r/507f1f77bcf86cd799439011
2. Frontend extracts restaurant ID
3. Call GET /public/restaurant/507f1f77bcf86cd799439011/menu
4. Display menu grouped by category
5. Customer selects items and places order
```

### Use Case 2: Owner Updates Item Stock

```
1. Owner logs in (gets JWT token)
2. Owner marks item as out of stock
3. Call PATCH /admin/restaurant/item/{item_id}
   Body: { "is_in_stock": false }
4. Item immediately hidden from public menu
```

### Use Case 3: Owner Adds New Item

```
1. Owner logs in
2. Owner fills out form with item details
3. Call POST /admin/restaurant/item
4. Item immediately appears in public menu
```

---

## Testing Examples

### Test Public Access (No Auth)

```bash
# List restaurants
curl -X GET "http://localhost:8080/api/v1/public/restaurants"

# Get specific restaurant
curl -X GET "http://localhost:8080/api/v1/public/restaurant/507f1f77bcf86cd799439011"

# Get restaurant menu (QR code endpoint)
curl -X GET "http://localhost:8080/api/v1/public/restaurant/507f1f77bcf86cd799439011/menu"
```

### Test Protected Access (With Auth)

First, authenticate and get token:
```bash
# Send OTP
curl -X POST http://localhost:8080/api/v1/auth/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}'

# Verify OTP (get token from response)
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890", "otp": "123456"}'
```

Then use the token for protected endpoints:

```bash
TOKEN="your_jwt_token_here"

# Create menu item
curl -X POST http://localhost:8080/api/v1/admin/restaurant/item \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "507f1f77bcf86cd799439011",
    "name": "Test Pizza",
    "price": 10.99,
    "category": "main_course"
  }'

# Update menu item
curl -X PATCH "http://localhost:8080/api/v1/admin/restaurant/item/507f1f77bcf86cd799439014" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"is_in_stock": false}'

# Delete menu item
curl -X DELETE "http://localhost:8080/api/v1/admin/restaurant/item/507f1f77bcf86cd799439014" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Error Codes Reference

| Code | Status | Description |
|------|--------|-------------|
| `invalid_restaurant_id` | 400 | Restaurant ID format is invalid |
| `invalid_item_id` | 400 | Menu item ID format is invalid |
| `invalid_request` | 400 | Request body validation failed |
| `invalid_price` | 400 | Price must be > 0 |
| `no_updates` | 400 | No fields provided to update |
| `unauthorized` | 401 | Not authenticated |
| `forbidden` | 403 | Don't own this restaurant |
| `restaurant_not_found` | 404 | Restaurant not found or inactive |
| `item_not_found` | 404 | Menu item not found |
| `fetch_failed` | 500 | Database query failed |
| `creation_failed` | 500 | Failed to create item |
| `update_failed` | 500 | Failed to update item |
| `delete_failed` | 500 | Failed to delete item |

---

## Menu Categories

Suggested categories (you can use custom ones):
- `appetizer` - Starters, appetizers
- `main_course` - Main dishes, entrees
- `dessert` - Sweets, desserts
- `beverage` - Drinks, beverages
- `side_dish` - Side dishes, accompaniments
- `salad` - Salads
- `soup` - Soups
- `other` - Other items

---

## Next Steps

1. **Implement Restaurant CRUD** - Create, update, delete restaurants
2. **Add QR Code Generation** - Generate actual QR codes for restaurants
3. **Implement Order Management** - Allow customers to place orders
4. **Add Payment Integration** - Process payments for orders
5. **Build Real-time Updates** - WebSocket for live order updates

See [ROADMAP.md](../ROADMAP.md) for the complete development plan.
