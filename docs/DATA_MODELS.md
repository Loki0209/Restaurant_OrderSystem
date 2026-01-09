# Data Models Documentation

## Overview
This document describes all the data models used in the Restaurant Ordering System. All models are defined in [internal/models/models.go](../internal/models/models.go).

---

## User Model

Represents customers and restaurant owners in the system.

### Fields

| Field | Type | BSON Tag | JSON Tag | Description | Required |
|-------|------|----------|----------|-------------|----------|
| ID | primitive.ObjectID | `_id` | `id` | MongoDB ObjectID | Auto-generated |
| PhoneNumber | string | `phone_number` | `phone_number` | User's phone number (unique) | ✓ |
| Name | string | `name` | `name` | User's full name | ✓ |
| Email | string | `email` | `email` | User's email address | ✗ |
| Role | string | `role` | `role` | User role: "customer", "restaurant_owner", "admin" | ✓ |
| CreatedAt | time.Time | `created_at` | `created_at` | Account creation timestamp | Auto-generated |
| UpdatedAt | time.Time | `updated_at` | `updated_at` | Last update timestamp | Auto-generated |

### Example JSON
```json
{
  "id": "507f1f77bcf86cd799439011",
  "phone_number": "+1234567890",
  "name": "John Doe",
  "email": "john@example.com",
  "role": "customer",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### MongoDB Collection
`users`

### Indexes
- `phone_number` (unique)
- `email` (unique, sparse)
- `role`
- `created_at` (descending)

---

## Restaurant Model

Represents a restaurant in the multi-tenant system.

### Fields

| Field | Type | BSON Tag | JSON Tag | Description | Required |
|-------|------|----------|----------|-------------|----------|
| ID | primitive.ObjectID | `_id` | `id` | MongoDB ObjectID | Auto-generated |
| Name | string | `name` | `name` | Restaurant name | ✓ |
| OwnerUserID | primitive.ObjectID | `owner_user_id` | `owner_user_id` | Reference to User._id | ✓ |
| WhatsAppNumber | string | `whatsapp_number` | `whatsapp_number` | WhatsApp business number | ✗ |
| PhoneNumber | string | `phone_number` | `phone_number` | Contact phone number | ✗ |
| Email | string | `email` | `email` | Restaurant email | ✗ |
| Address | string | `address` | `address` | Physical address | ✗ |
| Description | string | `description` | `description` | Restaurant description | ✗ |
| QRCodeLink | string | `qr_code_link` | `qr_code_link` | Link to QR code for ordering | ✓ |
| LogoURL | string | `logo_url` | `logo_url` | Restaurant logo image URL | ✗ |
| IsActive | bool | `is_active` | `is_active` | Restaurant active status | ✓ |
| BusinessHours | BusinessHours | `business_hours` | `business_hours` | Operating hours | ✗ |
| CreatedAt | time.Time | `created_at` | `created_at` | Creation timestamp | Auto-generated |
| UpdatedAt | time.Time | `updated_at` | `updated_at` | Last update timestamp | Auto-generated |

### BusinessHours Structure
```go
type BusinessHours struct {
    Monday    DayHours
    Tuesday   DayHours
    Wednesday DayHours
    Thursday  DayHours
    Friday    DayHours
    Saturday  DayHours
    Sunday    DayHours
}

type DayHours struct {
    Open     string // "09:00"
    Close    string // "22:00"
    IsClosed bool
}
```

### Example JSON
```json
{
  "id": "507f1f77bcf86cd799439012",
  "name": "The Great Restaurant",
  "owner_user_id": "507f1f77bcf86cd799439011",
  "whatsapp_number": "+1234567890",
  "phone_number": "+1234567891",
  "email": "contact@greatrestaurant.com",
  "address": "123 Main St, City, Country",
  "description": "Fine dining experience",
  "qr_code_link": "https://yourapp.com/r/507f1f77bcf86cd799439012",
  "logo_url": "https://cdn.example.com/logo.png",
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
```

### MongoDB Collection
`restaurants`

### Indexes
- `owner_user_id`
- `is_active`
- `name`
- `is_active` + `created_at` (compound)

---

## MenuItem Model

Represents a menu item in a restaurant.

### Fields

| Field | Type | BSON Tag | JSON Tag | Description | Required |
|-------|------|----------|----------|-------------|----------|
| ID | primitive.ObjectID | `_id` | `id` | MongoDB ObjectID | Auto-generated |
| RestaurantID | primitive.ObjectID | `restaurant_id` | `restaurant_id` | Reference to Restaurant._id | ✓ |
| Name | string | `name` | `name` | Item name | ✓ |
| Description | string | `description` | `description` | Item description | ✗ |
| Price | float64 | `price` | `price` | Item price (must be > 0) | ✓ |
| ImageURL | string | `image_url` | `image_url` | Item image URL | ✗ |
| Category | string | `category` | `category` | Item category | ✓ |
| IsInStock | bool | `is_in_stock` | `is_in_stock` | Stock availability | ✓ |
| IsVegetarian | bool | `is_vegetarian` | `is_vegetarian` | Vegetarian flag | ✗ |
| IsVegan | bool | `is_vegan` | `is_vegan` | Vegan flag | ✗ |
| Spiciness | string | `spiciness` | `spiciness` | Spice level: "mild", "medium", "hot" | ✗ |
| PrepTime | int | `prep_time` | `prep_time` | Preparation time in minutes | ✗ |
| CreatedAt | time.Time | `created_at` | `created_at` | Creation timestamp | Auto-generated |
| UpdatedAt | time.Time | `updated_at` | `updated_at` | Last update timestamp | Auto-generated |

### Categories (Suggested)
- `appetizer`
- `main_course`
- `dessert`
- `beverage`
- `side_dish`
- `salad`
- `soup`

### Example JSON
```json
{
  "id": "507f1f77bcf86cd799439013",
  "restaurant_id": "507f1f77bcf86cd799439012",
  "name": "Margherita Pizza",
  "description": "Classic pizza with tomato sauce and mozzarella",
  "price": 12.99,
  "image_url": "https://cdn.example.com/pizza.jpg",
  "category": "main_course",
  "is_in_stock": true,
  "is_vegetarian": true,
  "is_vegan": false,
  "spiciness": "mild",
  "prep_time": 20,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### MongoDB Collection
`menu_items`

### Indexes
- `restaurant_id`
- `category`
- `is_in_stock`
- `restaurant_id` + `category` + `is_in_stock` (compound)
- Text index on `name` and `description`

---

## Order Model

Represents a customer order.

### Fields

| Field | Type | BSON Tag | JSON Tag | Description | Required |
|-------|------|----------|----------|-------------|----------|
| ID | primitive.ObjectID | `_id` | `id` | MongoDB ObjectID | Auto-generated |
| OrderNumber | string | `order_number` | `order_number` | Human-readable order number | Auto-generated |
| UserID | primitive.ObjectID | `user_id` | `user_id` | Reference to User._id | ✓ |
| RestaurantID | primitive.ObjectID | `restaurant_id` | `restaurant_id` | Reference to Restaurant._id | ✓ |
| Items | []OrderItem | `items` | `items` | Array of order items | ✓ |
| TotalAmount | float64 | `total_amount` | `total_amount` | Subtotal (items only) | Calculated |
| TaxAmount | float64 | `tax_amount` | `tax_amount` | Tax amount | ✗ |
| DeliveryFee | float64 | `delivery_fee` | `delivery_fee` | Delivery fee | ✗ |
| GrandTotal | float64 | `grand_total` | `grand_total` | Total + Tax + Delivery | Calculated |
| Status | OrderStatus | `status` | `status` | Order status | ✓ |
| PaymentStatus | PaymentStatus | `payment_status` | `payment_status` | Payment status | ✓ |
| PaymentMethod | string | `payment_method` | `payment_method` | "cash", "card", "upi", etc. | ✗ |
| DeliveryType | string | `delivery_type` | `delivery_type` | "dine_in", "takeaway", "delivery" | ✓ |
| TableNumber | string | `table_number` | `table_number` | Table number (for dine-in) | ✗ |
| DeliveryAddress | string | `delivery_address` | `delivery_address` | Delivery address | ✗ |
| CustomerNotes | string | `customer_notes` | `customer_notes` | Special instructions | ✗ |
| CreatedAt | time.Time | `created_at` | `created_at` | Order creation timestamp | Auto-generated |
| UpdatedAt | time.Time | `updated_at` | `updated_at` | Last update timestamp | Auto-generated |
| CompletedAt | *time.Time | `completed_at` | `completed_at` | Order completion timestamp | ✗ |

### OrderStatus Enum
- `pending` - Order placed, awaiting payment
- `paid` - Payment received
- `preparing` - Kitchen is preparing the order
- `completed` - Order completed
- `cancelled` - Order cancelled

### PaymentStatus Enum
- `pending` - Payment not yet received
- `completed` - Payment successful
- `failed` - Payment failed
- `refunded` - Payment refunded

### OrderItem Structure
```go
type OrderItem struct {
    ItemID     primitive.ObjectID
    ItemName   string      // Denormalized for historical reference
    Quantity   int
    UnitPrice  float64     // Price at time of order
    TotalPrice float64     // Quantity * UnitPrice
    Notes      string      // Special instructions
}
```

### Example JSON
```json
{
  "id": "507f1f77bcf86cd799439014",
  "order_number": "ORD-20240115-001",
  "user_id": "507f1f77bcf86cd799439011",
  "restaurant_id": "507f1f77bcf86cd799439012",
  "items": [
    {
      "item_id": "507f1f77bcf86cd799439013",
      "item_name": "Margherita Pizza",
      "quantity": 2,
      "unit_price": 12.99,
      "total_price": 25.98,
      "notes": "Extra cheese"
    }
  ],
  "total_amount": 25.98,
  "tax_amount": 2.60,
  "delivery_fee": 5.00,
  "grand_total": 33.58,
  "status": "pending",
  "payment_status": "pending",
  "payment_method": "card",
  "delivery_type": "delivery",
  "delivery_address": "456 Oak St, City, Country",
  "customer_notes": "Ring doorbell twice",
  "created_at": "2024-01-15T12:30:00Z",
  "updated_at": "2024-01-15T12:30:00Z"
}
```

### MongoDB Collection
`orders`

### Indexes
- `order_number` (unique)
- `user_id`
- `restaurant_id`
- `status`
- `payment_status`
- `created_at` (descending)
- `user_id` + `created_at` (compound)
- `restaurant_id` + `status` + `created_at` (compound)

---

## Helper Functions

### Order Calculations

```go
// Calculate total price for an order item
func (oi *OrderItem) CalculateTotalPrice() {
    oi.TotalPrice = oi.UnitPrice * float64(oi.Quantity)
}

// Calculate total amount from order items
func (o *Order) CalculateTotalAmount() {
    total := 0.0
    for _, item := range o.Items {
        total += item.TotalPrice
    }
    o.TotalAmount = total
}

// Calculate grand total (total + tax + delivery)
func (o *Order) CalculateGrandTotal() {
    o.GrandTotal = o.TotalAmount + o.TaxAmount + o.DeliveryFee
}
```

### Validation Functions

```go
// Validate order status
func IsValidOrderStatus(status OrderStatus) bool

// Validate payment status
func IsValidPaymentStatus(status PaymentStatus) bool
```

---

## Collection Names

| Model | Collection Name |
|-------|----------------|
| User | `users` |
| Restaurant | `restaurants` |
| MenuItem | `menu_items` |
| Order | `orders` |

---

## Relationships

```
User (1) ─────< Restaurant (many)
  │                  │
  │                  │
  │                  │
  │                  ├─────< MenuItem (many)
  │                  │
  │                  │
  └──────< Order >───┘
              │
              │
              └─────< OrderItem (many)
```

### Relationship Details

1. **User → Restaurant**: One-to-Many
   - A user can own multiple restaurants
   - Reference: `Restaurant.OwnerUserID` → `User.ID`

2. **Restaurant → MenuItem**: One-to-Many
   - A restaurant can have multiple menu items
   - Reference: `MenuItem.RestaurantID` → `Restaurant.ID`

3. **User → Order**: One-to-Many
   - A user can place multiple orders
   - Reference: `Order.UserID` → `User.ID`

4. **Restaurant → Order**: One-to-Many
   - A restaurant can receive multiple orders
   - Reference: `Order.RestaurantID` → `Restaurant.ID`

5. **Order → OrderItem**: One-to-Many
   - An order contains multiple order items
   - Embedded relationship (OrderItem is embedded in Order)

6. **MenuItem → OrderItem**: Referenced
   - OrderItems reference MenuItems but store denormalized data
   - Reference: `OrderItem.ItemID` → `MenuItem.ID`

---

## Best Practices

### 1. Timestamps
Always set `CreatedAt` and `UpdatedAt` timestamps:
```go
now := time.Now()
user.CreatedAt = now
user.UpdatedAt = now
```

### 2. Order Number Generation
Generate unique order numbers using timestamp + random string:
```go
orderNumber := fmt.Sprintf("ORD-%s-%s",
    time.Now().Format("20060102"),
    generateRandomString(6))
```

### 3. Price Denormalization
Store prices in OrderItem at order time to maintain historical accuracy:
```go
orderItem.UnitPrice = menuItem.Price  // Snapshot price
orderItem.ItemName = menuItem.Name    // Snapshot name
```

### 4. Multi-tenancy
Always filter by `RestaurantID` when querying menu items or restaurant-specific orders:
```go
filter := bson.M{"restaurant_id": restaurantID}
```

### 5. Soft Deletes
Instead of deleting, set `IsActive = false` for restaurants and `IsInStock = false` for menu items.

---

## Data Integrity Rules

1. **Phone Numbers**: Must be unique across users
2. **Order Numbers**: Must be unique across all orders
3. **Restaurant Ownership**: OwnerUserID must reference a valid user with role "restaurant_owner"
4. **Menu Items**: RestaurantID must reference an active restaurant
5. **Orders**: Both UserID and RestaurantID must reference valid documents
6. **Prices**: Must be greater than 0
7. **Quantities**: Must be greater than 0

---

This documentation provides a complete overview of all data models in the Restaurant Ordering System. For implementation details, see [internal/models/models.go](../internal/models/models.go).
