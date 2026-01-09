package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yourusername/restaurant-ordering-system/internal/models"
	"github.com/yourusername/restaurant-ordering-system/pkg/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrInvalidOrderItems  = errors.New("order must contain at least one item")
	ErrItemNotFound       = errors.New("menu item not found")
	ErrItemOutOfStock     = errors.New("menu item is out of stock")
	ErrInvalidOrderStatus = errors.New("invalid order status")
	ErrOrderAlreadyPaid   = errors.New("order has already been paid")
)

// OrderService handles order-related business logic
type OrderService struct {
	restaurantService *RestaurantService
	menuService       *MenuService
}

// NewOrderService creates a new order service
func NewOrderService(restaurantService *RestaurantService, menuService *MenuService) *OrderService {
	return &OrderService{
		restaurantService: restaurantService,
		menuService:       menuService,
	}
}

// OrderItemRequest represents an item in the order request
type OrderItemRequest struct {
	ItemID   primitive.ObjectID `json:"item_id"`
	Quantity int                `json:"quantity"`
	Notes    string             `json:"notes"`
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	RestaurantID    primitive.ObjectID `json:"restaurant_id"`
	Items           []OrderItemRequest `json:"items"`
	DeliveryType    string             `json:"delivery_type"` // "dine_in", "takeaway", "delivery"
	TableNumber     string             `json:"table_number"`
	DeliveryAddress string             `json:"delivery_address"`
	CustomerNotes   string             `json:"customer_notes"`
}

// CreateOrder creates a new order with server-side price calculation
func (s *OrderService) CreateOrder(ctx context.Context, req CreateOrderRequest, userID primitive.ObjectID) (*models.Order, error) {
	// Validate items
	if len(req.Items) == 0 {
		return nil, ErrInvalidOrderItems
	}

	// Verify restaurant exists and is active
	restaurant, err := s.restaurantService.GetRestaurantByIDPublic(ctx, req.RestaurantID)
	if err != nil {
		return nil, err
	}

	// Validate and build order items with server-side pricing
	orderItems := []models.OrderItem{}
	totalAmount := 0.0

	for _, reqItem := range req.Items {
		if reqItem.Quantity <= 0 {
			return nil, fmt.Errorf("invalid quantity for item %s", reqItem.ItemID.Hex())
		}

		// Get menu item from database (server-side price lookup)
		menuItem, err := s.menuService.GetMenuItemByID(ctx, reqItem.ItemID)
		if err != nil {
			if err == ErrMenuItemNotFound {
				return nil, fmt.Errorf("item %s not found", reqItem.ItemID.Hex())
			}
			return nil, err
		}

		// Verify item belongs to this restaurant
		if menuItem.RestaurantID != req.RestaurantID {
			return nil, fmt.Errorf("item %s does not belong to this restaurant", reqItem.ItemID.Hex())
		}

		// Check if item is in stock
		if !menuItem.IsInStock {
			return nil, fmt.Errorf("item %s is out of stock", menuItem.Name)
		}

		// Create order item with server-side pricing
		orderItem := models.OrderItem{
			ItemID:     menuItem.ID,
			ItemName:   menuItem.Name,
			Quantity:   reqItem.Quantity,
			UnitPrice:  menuItem.Price, // Server-side price - never trust client
			Notes:      reqItem.Notes,
		}

		// Calculate total price for this item
		orderItem.CalculateTotalPrice()
		totalAmount += orderItem.TotalPrice

		orderItems = append(orderItems, orderItem)
	}

	// Generate unique order number
	orderNumber := generateOrderNumber()

	// Calculate tax (10% for example)
	taxAmount := totalAmount * 0.10

	// Calculate delivery fee (if applicable)
	deliveryFee := 0.0
	if req.DeliveryType == "delivery" {
		deliveryFee = 5.0 // Fixed delivery fee for now
	}

	// Calculate grand total
	grandTotal := totalAmount + taxAmount + deliveryFee

	// Create order
	now := time.Now()
	order := &models.Order{
		ID:              primitive.NewObjectID(),
		OrderNumber:     orderNumber,
		UserID:          userID,
		RestaurantID:    restaurant.ID,
		Items:           orderItems,
		TotalAmount:     totalAmount,
		TaxAmount:       taxAmount,
		DeliveryFee:     deliveryFee,
		GrandTotal:      grandTotal,
		Status:          models.OrderStatusPending,
		PaymentStatus:   models.PaymentStatusPending,
		DeliveryType:    req.DeliveryType,
		TableNumber:     req.TableNumber,
		DeliveryAddress: req.DeliveryAddress,
		CustomerNotes:   req.CustomerNotes,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	// Save to database
	collection := database.GetCollection("orders")
	_, err = collection.InsertOne(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return order, nil
}

// GetOrderByID retrieves an order by ID
func (s *OrderService) GetOrderByID(ctx context.Context, orderID primitive.ObjectID) (*models.Order, error) {
	collection := database.GetCollection("orders")

	var order models.Order
	err := collection.FindOne(ctx, bson.M{"_id": orderID}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	return &order, nil
}

// GetUserOrders retrieves orders for a specific user
func (s *OrderService) GetUserOrders(ctx context.Context, userID primitive.ObjectID, page, limit int64) ([]models.Order, int64, error) {
	collection := database.GetCollection("orders")

	// Calculate skip
	skip := (page - 1) * limit

	// Count total documents
	total, err := collection.CountDocuments(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Find with pagination
	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// GetRestaurantOrders retrieves orders for a specific restaurant
func (s *OrderService) GetRestaurantOrders(ctx context.Context, restaurantID, ownerID primitive.ObjectID, page, limit int64) ([]models.Order, int64, error) {
	// Verify ownership
	if err := s.restaurantService.VerifyOwnership(ctx, restaurantID, ownerID); err != nil {
		return nil, 0, err
	}

	collection := database.GetCollection("orders")

	// Calculate skip
	skip := (page - 1) * limit

	// Count total documents
	total, err := collection.CountDocuments(ctx, bson.M{"restaurant_id": restaurantID})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Find with pagination
	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(ctx, bson.M{"restaurant_id": restaurantID}, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// UpdateOrderStatus updates the status of an order
func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID, ownerID primitive.ObjectID, status models.OrderStatus) error {
	// Validate status
	if !models.IsValidOrderStatus(status) {
		return ErrInvalidOrderStatus
	}

	// Get order to verify restaurant ownership
	order, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	// Verify ownership of the restaurant
	if err := s.restaurantService.VerifyOwnership(ctx, order.RestaurantID, ownerID); err != nil {
		return err
	}

	collection := database.GetCollection("orders")

	update := bson.M{
		"status":     status,
		"updated_at": time.Now(),
	}

	// If status is completed, set completed_at timestamp
	if status == models.OrderStatusCompleted {
		now := time.Now()
		update["completed_at"] = &now
	}

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": orderID},
		bson.M{"$set": update},
	)

	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrOrderNotFound
	}

	return nil
}

// UpdatePaymentStatus updates the payment status of an order (webhook)
func (s *OrderService) UpdatePaymentStatus(ctx context.Context, orderID primitive.ObjectID, paymentStatus models.PaymentStatus, paymentMethod string) error {
	// Validate payment status
	if !models.IsValidPaymentStatus(paymentStatus) {
		return fmt.Errorf("invalid payment status")
	}

	collection := database.GetCollection("orders")

	// Get current order
	order, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	// Check if order is already paid
	if order.PaymentStatus == models.PaymentStatusCompleted {
		return ErrOrderAlreadyPaid
	}

	update := bson.M{
		"payment_status": paymentStatus,
		"updated_at":     time.Now(),
	}

	if paymentMethod != "" {
		update["payment_method"] = paymentMethod
	}

	// If payment is successful, update order status to paid
	if paymentStatus == models.PaymentStatusCompleted {
		update["status"] = models.OrderStatusPaid
	}

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": orderID},
		bson.M{"$set": update},
	)

	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrOrderNotFound
	}

	return nil
}

// GetOrderByNumber retrieves an order by order number
func (s *OrderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	collection := database.GetCollection("orders")

	var order models.Order
	err := collection.FindOne(ctx, bson.M{"order_number": orderNumber}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	return &order, nil
}

// generateOrderNumber generates a unique order number
func generateOrderNumber() string {
	// Format: ORD-YYYYMMDD-HHMMSS-XXX
	now := time.Now()
	dateStr := now.Format("20060102")
	timeStr := now.Format("150405")
	randomNum := now.UnixNano() % 1000

	return fmt.Sprintf("ORD-%s-%s-%03d", dateStr, timeStr, randomNum)
}

// CancelOrder cancels an order (only if not yet paid)
func (s *OrderService) CancelOrder(ctx context.Context, orderID, userID primitive.ObjectID) error {
	order, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	// Verify user owns this order
	if order.UserID != userID {
		return ErrUnauthorized
	}

	// Can only cancel if payment is pending
	if order.PaymentStatus != models.PaymentStatusPending {
		return fmt.Errorf("cannot cancel order that has been paid")
	}

	// Update status to cancelled
	collection := database.GetCollection("orders")
	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": orderID},
		bson.M{"$set": bson.M{
			"status":     models.OrderStatusCancelled,
			"updated_at": time.Now(),
		}},
	)

	if err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrOrderNotFound
	}

	return nil
}
