package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusPreparing OrderStatus = "preparing"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// PaymentStatus represents the payment status of an order
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

// User represents a customer or restaurant owner in the system
type User struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	PhoneNumber string             `bson:"phone_number" json:"phone_number" binding:"required"`
	Name        string             `bson:"name" json:"name" binding:"required"`
	Email       string             `bson:"email,omitempty" json:"email,omitempty"`
	Role        string             `bson:"role" json:"role"` // "customer", "restaurant_owner", "admin"
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// Restaurant represents a restaurant in the multi-tenant system
type Restaurant struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name            string             `bson:"name" json:"name" binding:"required"`
	OwnerUserID     primitive.ObjectID `bson:"owner_user_id" json:"owner_user_id" binding:"required"`
	WhatsAppNumber  string             `bson:"whatsapp_number" json:"whatsapp_number"`
	PhoneNumber     string             `bson:"phone_number" json:"phone_number"`
	Email           string             `bson:"email,omitempty" json:"email,omitempty"`
	Address         string             `bson:"address" json:"address"`
	Description     string             `bson:"description,omitempty" json:"description,omitempty"`
	QRCodeLink      string             `bson:"qr_code_link" json:"qr_code_link"`
	LogoURL         string             `bson:"logo_url,omitempty" json:"logo_url,omitempty"`
	IsActive        bool               `bson:"is_active" json:"is_active"`
	BusinessHours   BusinessHours      `bson:"business_hours,omitempty" json:"business_hours,omitempty"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

// BusinessHours represents the operating hours of a restaurant
type BusinessHours struct {
	Monday    DayHours `bson:"monday,omitempty" json:"monday,omitempty"`
	Tuesday   DayHours `bson:"tuesday,omitempty" json:"tuesday,omitempty"`
	Wednesday DayHours `bson:"wednesday,omitempty" json:"wednesday,omitempty"`
	Thursday  DayHours `bson:"thursday,omitempty" json:"thursday,omitempty"`
	Friday    DayHours `bson:"friday,omitempty" json:"friday,omitempty"`
	Saturday  DayHours `bson:"saturday,omitempty" json:"saturday,omitempty"`
	Sunday    DayHours `bson:"sunday,omitempty" json:"sunday,omitempty"`
}

// DayHours represents opening and closing hours for a specific day
type DayHours struct {
	Open  string `bson:"open" json:"open"`   // Format: "09:00"
	Close string `bson:"close" json:"close"` // Format: "22:00"
	IsClosed bool `bson:"is_closed" json:"is_closed"`
}

// MenuItem represents a menu item in a restaurant
type MenuItem struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	RestaurantID primitive.ObjectID `bson:"restaurant_id" json:"restaurant_id" binding:"required"`
	Name         string             `bson:"name" json:"name" binding:"required"`
	Description  string             `bson:"description,omitempty" json:"description,omitempty"`
	Price        float64            `bson:"price" json:"price" binding:"required,gt=0"`
	ImageURL     string             `bson:"image_url,omitempty" json:"image_url,omitempty"`
	Category     string             `bson:"category" json:"category"` // "appetizer", "main_course", "dessert", "beverage", etc.
	IsInStock    bool               `bson:"is_in_stock" json:"is_in_stock"`
	IsVegetarian bool               `bson:"is_vegetarian,omitempty" json:"is_vegetarian,omitempty"`
	IsVegan      bool               `bson:"is_vegan,omitempty" json:"is_vegan,omitempty"`
	Spiciness    string             `bson:"spiciness,omitempty" json:"spiciness,omitempty"` // "mild", "medium", "hot"
	PrepTime     int                `bson:"prep_time,omitempty" json:"prep_time,omitempty"` // in minutes
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

// OrderItem represents an item within an order
type OrderItem struct {
	ItemID      primitive.ObjectID `bson:"item_id" json:"item_id"`
	ItemName    string             `bson:"item_name" json:"item_name"`     // Denormalized for historical reference
	Quantity    int                `bson:"quantity" json:"quantity" binding:"required,gt=0"`
	UnitPrice   float64            `bson:"unit_price" json:"unit_price"`   // Price at time of order
	TotalPrice  float64            `bson:"total_price" json:"total_price"` // Quantity * UnitPrice
	Notes       string             `bson:"notes,omitempty" json:"notes,omitempty"` // Special instructions
}

// Order represents a customer order in the system
type Order struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	OrderNumber     string             `bson:"order_number" json:"order_number"` // Human-readable order number
	UserID          primitive.ObjectID `bson:"user_id" json:"user_id" binding:"required"`
	RestaurantID    primitive.ObjectID `bson:"restaurant_id" json:"restaurant_id" binding:"required"`
	Items           []OrderItem        `bson:"items" json:"items" binding:"required,dive"`
	TotalAmount     float64            `bson:"total_amount" json:"total_amount"`
	TaxAmount       float64            `bson:"tax_amount,omitempty" json:"tax_amount,omitempty"`
	DeliveryFee     float64            `bson:"delivery_fee,omitempty" json:"delivery_fee,omitempty"`
	GrandTotal      float64            `bson:"grand_total" json:"grand_total"` // TotalAmount + TaxAmount + DeliveryFee
	Status          OrderStatus        `bson:"status" json:"status"`
	PaymentStatus   PaymentStatus      `bson:"payment_status" json:"payment_status"`
	PaymentMethod   string             `bson:"payment_method,omitempty" json:"payment_method,omitempty"` // "cash", "card", "upi", etc.
	DeliveryType    string             `bson:"delivery_type" json:"delivery_type"` // "dine_in", "takeaway", "delivery"
	TableNumber     string             `bson:"table_number,omitempty" json:"table_number,omitempty"`
	DeliveryAddress string             `bson:"delivery_address,omitempty" json:"delivery_address,omitempty"`
	CustomerNotes   string             `bson:"customer_notes,omitempty" json:"customer_notes,omitempty"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
	CompletedAt     *time.Time         `bson:"completed_at,omitempty" json:"completed_at,omitempty"`
}

// IsValidOrderStatus checks if the provided status is valid
func IsValidOrderStatus(status OrderStatus) bool {
	switch status {
	case OrderStatusPending, OrderStatusPaid, OrderStatusPreparing, OrderStatusCompleted, OrderStatusCancelled:
		return true
	default:
		return false
	}
}

// IsValidPaymentStatus checks if the provided payment status is valid
func IsValidPaymentStatus(status PaymentStatus) bool {
	switch status {
	case PaymentStatusPending, PaymentStatusCompleted, PaymentStatusFailed, PaymentStatusRefunded:
		return true
	default:
		return false
	}
}

// CalculateTotalPrice calculates the total price for an order item
func (oi *OrderItem) CalculateTotalPrice() {
	oi.TotalPrice = oi.UnitPrice * float64(oi.Quantity)
}

// CalculateGrandTotal calculates the grand total for an order
func (o *Order) CalculateGrandTotal() {
	o.GrandTotal = o.TotalAmount + o.TaxAmount + o.DeliveryFee
}

// CalculateTotalAmount calculates the total amount from order items
func (o *Order) CalculateTotalAmount() {
	total := 0.0
	for _, item := range o.Items {
		total += item.TotalPrice
	}
	o.TotalAmount = total
}
