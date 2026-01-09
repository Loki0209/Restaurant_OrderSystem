package order

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/restaurant-ordering-system/internal/models"
	"github.com/yourusername/restaurant-ordering-system/internal/services"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	orderService *services.OrderService
)

// InitServices initializes order service
func InitServices(restaurantService *services.RestaurantService, menuService *services.MenuService) {
	orderService = services.NewOrderService(restaurantService, menuService)
	log.Println("Order service initialized")
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Total   int64       `json:"total"`
	Page    int64       `json:"page"`
	Limit   int64       `json:"limit"`
}

// ============================================================================
// CUSTOMER ENDPOINTS
// ============================================================================

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	RestaurantID    string                          `json:"restaurant_id" binding:"required"`
	Items           []services.OrderItemRequest     `json:"items" binding:"required,dive"`
	DeliveryType    string                          `json:"delivery_type" binding:"required,oneof=dine_in takeaway delivery"`
	TableNumber     string                          `json:"table_number"`
	DeliveryAddress string                          `json:"delivery_address"`
	CustomerNotes   string                          `json:"customer_notes"`
}

// CreateOrderHandler handles POST /order
// Creates a new order with server-side price calculation
func CreateOrderHandler(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Invalid user ID format",
		})
		return
	}

	// Parse request body
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Validate delivery type requirements
	if req.DeliveryType == "dine_in" && req.TableNumber == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_table_number",
			Message: "Table number is required for dine-in orders",
		})
		return
	}

	if req.DeliveryType == "delivery" && req.DeliveryAddress == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_delivery_address",
			Message: "Delivery address is required for delivery orders",
		})
		return
	}

	// Parse restaurant ID
	restaurantID, err := primitive.ObjectIDFromHex(req.RestaurantID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_restaurant_id",
			Message: "Invalid restaurant ID format",
		})
		return
	}

	// Parse item IDs
	var items []services.OrderItemRequest
	for _, item := range req.Items {
		// ItemID should already be ObjectID from the request
		items = append(items, item)
	}

	// Create order request
	orderReq := services.CreateOrderRequest{
		RestaurantID:    restaurantID,
		Items:           items,
		DeliveryType:    req.DeliveryType,
		TableNumber:     req.TableNumber,
		DeliveryAddress: req.DeliveryAddress,
		CustomerNotes:   req.CustomerNotes,
	}

	// Create order (with server-side pricing)
	order, err := orderService.CreateOrder(c.Request.Context(), orderReq, userID)
	if err != nil {
		if err == services.ErrRestaurantNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "restaurant_not_found",
				Message: "Restaurant not found or is not active",
			})
			return
		}
		if err == services.ErrInvalidOrderItems {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_order_items",
				Message: "Order must contain at least one item",
			})
			return
		}
		log.Printf("Failed to create order: %v", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "order_creation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, SuccessResponse{
		Success: true,
		Message: "Order created successfully",
		Data:    order,
	})
}

// GetUserOrdersHandler handles GET /orders
// Retrieves orders for the authenticated user
func GetUserOrdersHandler(c *gin.Context) {
	// Get user ID from context
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Invalid user ID format",
		})
		return
	}

	// Get pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.ParseInt(pageStr, 10, 64)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	// Get user orders
	orders, total, err := orderService.GetUserOrders(c.Request.Context(), userID, page, limit)
	if err != nil {
		log.Printf("Failed to fetch user orders: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch orders",
		})
		return
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Data:    orders,
		Total:   total,
		Page:    page,
		Limit:   limit,
	})
}

// GetOrderDetailsHandler handles GET /order/:id
// Retrieves details of a specific order
func GetOrderDetailsHandler(c *gin.Context) {
	// Get user ID from context
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Invalid user ID format",
		})
		return
	}

	// Get order ID from URL
	orderIDStr := c.Param("id")
	orderID, err := primitive.ObjectIDFromHex(orderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
		return
	}

	// Get order
	order, err := orderService.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "order_not_found",
				Message: "Order not found",
			})
			return
		}
		log.Printf("Failed to fetch order: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch order",
		})
		return
	}

	// Verify user owns this order
	if order.UserID != userID {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error:   "forbidden",
			Message: "You don't have access to this order",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    order,
	})
}

// CancelOrderHandler handles DELETE /order/:id
// Cancels an order (only if not paid)
func CancelOrderHandler(c *gin.Context) {
	// Get user ID from context
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Invalid user ID format",
		})
		return
	}

	// Get order ID from URL
	orderIDStr := c.Param("id")
	orderID, err := primitive.ObjectIDFromHex(orderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
		return
	}

	// Cancel order
	if err := orderService.CancelOrder(c.Request.Context(), orderID, userID); err != nil {
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "order_not_found",
				Message: "Order not found",
			})
			return
		}
		if err == services.ErrUnauthorized {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "forbidden",
				Message: "You don't have access to this order",
			})
			return
		}
		log.Printf("Failed to cancel order: %v", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "cancel_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Order cancelled successfully",
	})
}

// ============================================================================
// RESTAURANT OWNER ENDPOINTS
// ============================================================================

// GetRestaurantOrdersHandler handles GET /admin/orders
// Retrieves orders for the restaurant owner's restaurant
func GetRestaurantOrdersHandler(c *gin.Context) {
	// Get user ID from context
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Invalid user ID format",
		})
		return
	}

	// Get restaurant ID from query parameter
	restaurantIDStr := c.Query("restaurant_id")
	if restaurantIDStr == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_restaurant_id",
			Message: "Restaurant ID is required",
		})
		return
	}

	restaurantID, err := primitive.ObjectIDFromHex(restaurantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_restaurant_id",
			Message: "Invalid restaurant ID format",
		})
		return
	}

	// Get pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	page, err := strconv.ParseInt(pageStr, 10, 64)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	// Get restaurant orders (with ownership verification)
	orders, total, err := orderService.GetRestaurantOrders(c.Request.Context(), restaurantID, userID, page, limit)
	if err != nil {
		if err == services.ErrUnauthorized {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "forbidden",
				Message: "You don't own this restaurant",
			})
			return
		}
		log.Printf("Failed to fetch restaurant orders: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch orders",
		})
		return
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Data:    orders,
		Total:   total,
		Page:    page,
		Limit:   limit,
	})
}

// UpdateOrderStatusRequest represents the request to update order status
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending paid preparing completed cancelled"`
}

// UpdateOrderStatusHandler handles PATCH /admin/order/:id/status
// Updates the status of an order (restaurant owner only)
func UpdateOrderStatusHandler(c *gin.Context) {
	// Get user ID from context
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userID, ok := userIDInterface.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "Invalid user ID format",
		})
		return
	}

	// Get order ID from URL
	orderIDStr := c.Param("id")
	orderID, err := primitive.ObjectIDFromHex(orderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
		return
	}

	// Parse request body
	var req UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Convert string to OrderStatus type
	var status models.OrderStatus
	switch req.Status {
	case "pending":
		status = models.OrderStatusPending
	case "paid":
		status = models.OrderStatusPaid
	case "preparing":
		status = models.OrderStatusPreparing
	case "completed":
		status = models.OrderStatusCompleted
	case "cancelled":
		status = models.OrderStatusCancelled
	}

	// Update order status (with ownership verification)
	if err := orderService.UpdateOrderStatus(c.Request.Context(), orderID, userID, status); err != nil {
		if err == services.ErrUnauthorized {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "forbidden",
				Message: "You don't own this restaurant",
			})
			return
		}
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "order_not_found",
				Message: "Order not found",
			})
			return
		}
		log.Printf("Failed to update order status: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "update_failed",
			Message: "Failed to update order status",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Order status updated successfully",
	})
}

// ============================================================================
// PAYMENT WEBHOOK
// ============================================================================

// PaymentWebhookRequest represents the payment webhook request
type PaymentWebhookRequest struct {
	OrderID       string `json:"order_id" binding:"required"`
	PaymentStatus string `json:"payment_status" binding:"required,oneof=pending completed failed refunded"`
	PaymentMethod string `json:"payment_method"`
	TransactionID string `json:"transaction_id"`
	Amount        float64 `json:"amount"`
}

// PaymentWebhookHandler handles POST /payment/webhook
// Simulates a payment gateway callback
func PaymentWebhookHandler(c *gin.Context) {
	// Parse request body
	var req PaymentWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Parse order ID
	orderID, err := primitive.ObjectIDFromHex(req.OrderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
		return
	}

	// Convert string to PaymentStatus type
	var paymentStatus models.PaymentStatus
	switch req.PaymentStatus {
	case "pending":
		paymentStatus = models.PaymentStatusPending
	case "completed":
		paymentStatus = models.PaymentStatusCompleted
	case "failed":
		paymentStatus = models.PaymentStatusFailed
	case "refunded":
		paymentStatus = models.PaymentStatusRefunded
	}

	// Update payment status
	if err := orderService.UpdatePaymentStatus(c.Request.Context(), orderID, paymentStatus, req.PaymentMethod); err != nil {
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "order_not_found",
				Message: "Order not found",
			})
			return
		}
		if err == services.ErrOrderAlreadyPaid {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "already_paid",
				Message: "Order has already been paid",
			})
			return
		}
		log.Printf("Failed to update payment status: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "update_failed",
			Message: "Failed to update payment status",
		})
		return
	}

	log.Printf("Payment webhook processed for order %s: %s", req.OrderID, req.PaymentStatus)

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Payment status updated successfully",
	})
}
