package restaurant

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/restaurant-ordering-system/internal/models"
	"github.com/yourusername/restaurant-ordering-system/internal/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	restaurantService *services.RestaurantService
	menuService       *services.MenuService
)

// InitServices initializes restaurant and menu services
func InitServices() {
	restaurantService = services.NewRestaurantService()
	menuService = services.NewMenuService(restaurantService)
	log.Println("Restaurant and menu services initialized")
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
// PUBLIC ENDPOINTS (No authentication required)
// ============================================================================

// GetRestaurantMenuHandler handles GET /public/restaurant/:id/menu
// Public endpoint to get menu for QR code scan
func GetRestaurantMenuHandler(c *gin.Context) {
	// Get restaurant ID from URL
	restaurantIDStr := c.Param("id")
	restaurantID, err := primitive.ObjectIDFromHex(restaurantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_restaurant_id",
			Message: "Invalid restaurant ID format",
		})
		return
	}

	// Get query parameter for in-stock only (default true)
	inStockOnlyStr := c.DefaultQuery("in_stock_only", "true")
	inStockOnly := inStockOnlyStr == "true"

	// Get restaurant details
	restaurant, err := restaurantService.GetRestaurantByIDPublic(c.Request.Context(), restaurantID)
	if err != nil {
		if err == services.ErrRestaurantNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "restaurant_not_found",
				Message: "Restaurant not found or is not active",
			})
			return
		}
		log.Printf("Failed to fetch restaurant: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch restaurant details",
		})
		return
	}

	// Get menu items
	menuItems, err := menuService.GetMenuByRestaurantID(c.Request.Context(), restaurantID, inStockOnly)
	if err != nil {
		log.Printf("Failed to fetch menu: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch menu items",
		})
		return
	}

	// Group menu items by category
	menuByCategory := make(map[string][]models.MenuItem)
	for _, item := range menuItems {
		category := item.Category
		if category == "" {
			category = "other"
		}
		menuByCategory[category] = append(menuByCategory[category], item)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"restaurant": restaurant,
		"menu":       menuByCategory,
		"total_items": len(menuItems),
	})
}

// GetRestaurantDetailsHandler handles GET /public/restaurant/:id
// Public endpoint to get restaurant details
func GetRestaurantDetailsHandler(c *gin.Context) {
	restaurantIDStr := c.Param("id")
	restaurantID, err := primitive.ObjectIDFromHex(restaurantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_restaurant_id",
			Message: "Invalid restaurant ID format",
		})
		return
	}

	restaurant, err := restaurantService.GetRestaurantByIDPublic(c.Request.Context(), restaurantID)
	if err != nil {
		if err == services.ErrRestaurantNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "restaurant_not_found",
				Message: "Restaurant not found or is not active",
			})
			return
		}
		log.Printf("Failed to fetch restaurant: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch restaurant details",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    restaurant,
	})
}

// ListRestaurantsHandler handles GET /public/restaurants
// Public endpoint to list all active restaurants
func ListRestaurantsHandler(c *gin.Context) {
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

	restaurants, total, err := restaurantService.ListRestaurants(c.Request.Context(), page, limit)
	if err != nil {
		log.Printf("Failed to list restaurants: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "fetch_failed",
			Message: "Failed to fetch restaurants",
		})
		return
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Data:    restaurants,
		Total:   total,
		Page:    page,
		Limit:   limit,
	})
}

// ============================================================================
// PROTECTED ENDPOINTS (Owner authentication required)
// ============================================================================

// CreateMenuItemRequest represents the request to create a menu item
type CreateMenuItemRequest struct {
	RestaurantID string  `json:"restaurant_id" binding:"required"`
	Name         string  `json:"name" binding:"required"`
	Description  string  `json:"description"`
	Price        float64 `json:"price" binding:"required,gt=0"`
	ImageURL     string  `json:"image_url"`
	Category     string  `json:"category" binding:"required"`
	IsVegetarian bool    `json:"is_vegetarian"`
	IsVegan      bool    `json:"is_vegan"`
	Spiciness    string  `json:"spiciness"`
	PrepTime     int     `json:"prep_time"`
}

// CreateMenuItemHandler handles POST /admin/restaurant/item
// Protected endpoint to add a menu item
func CreateMenuItemHandler(c *gin.Context) {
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
	var req CreateMenuItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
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

	// Create menu item
	menuItem := &models.MenuItem{
		RestaurantID: restaurantID,
		Name:         req.Name,
		Description:  req.Description,
		Price:        req.Price,
		ImageURL:     req.ImageURL,
		Category:     req.Category,
		IsVegetarian: req.IsVegetarian,
		IsVegan:      req.IsVegan,
		Spiciness:    req.Spiciness,
		PrepTime:     req.PrepTime,
	}

	if err := menuService.CreateMenuItem(c.Request.Context(), menuItem, userID); err != nil {
		if err == services.ErrUnauthorized {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "forbidden",
				Message: "You don't own this restaurant",
			})
			return
		}
		log.Printf("Failed to create menu item: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "creation_failed",
			Message: "Failed to create menu item",
		})
		return
	}

	c.JSON(http.StatusCreated, SuccessResponse{
		Success: true,
		Message: "Menu item created successfully",
		Data:    menuItem,
	})
}

// UpdateMenuItemRequest represents the request to update a menu item
type UpdateMenuItemRequest struct {
	Name         *string  `json:"name"`
	Description  *string  `json:"description"`
	Price        *float64 `json:"price"`
	ImageURL     *string  `json:"image_url"`
	Category     *string  `json:"category"`
	IsInStock    *bool    `json:"is_in_stock"`
	IsVegetarian *bool    `json:"is_vegetarian"`
	IsVegan      *bool    `json:"is_vegan"`
	Spiciness    *string  `json:"spiciness"`
	PrepTime     *int     `json:"prep_time"`
}

// UpdateMenuItemHandler handles PATCH /admin/restaurant/item/:id
// Protected endpoint to update a menu item
func UpdateMenuItemHandler(c *gin.Context) {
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

	// Get item ID from URL
	itemIDStr := c.Param("id")
	itemID, err := primitive.ObjectIDFromHex(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_item_id",
			Message: "Invalid menu item ID format",
		})
		return
	}

	// Parse request body
	var req UpdateMenuItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Build update document
	updates := bson.M{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}
	if req.ImageURL != nil {
		updates["image_url"] = *req.ImageURL
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.IsInStock != nil {
		updates["is_in_stock"] = *req.IsInStock
	}
	if req.IsVegetarian != nil {
		updates["is_vegetarian"] = *req.IsVegetarian
	}
	if req.IsVegan != nil {
		updates["is_vegan"] = *req.IsVegan
	}
	if req.Spiciness != nil {
		updates["spiciness"] = *req.Spiciness
	}
	if req.PrepTime != nil {
		updates["prep_time"] = *req.PrepTime
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "no_updates",
			Message: "No fields to update",
		})
		return
	}

	// Update menu item
	if err := menuService.UpdateMenuItem(c.Request.Context(), itemID, userID, updates); err != nil {
		if err == services.ErrUnauthorized {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "forbidden",
				Message: "You don't own this restaurant",
			})
			return
		}
		if err == services.ErrMenuItemNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "item_not_found",
				Message: "Menu item not found",
			})
			return
		}
		if err == services.ErrInvalidPrice {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_price",
				Message: "Price must be greater than 0",
			})
			return
		}
		log.Printf("Failed to update menu item: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "update_failed",
			Message: "Failed to update menu item",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Menu item updated successfully",
	})
}

// DeleteMenuItemHandler handles DELETE /admin/restaurant/item/:id
// Protected endpoint to delete a menu item
func DeleteMenuItemHandler(c *gin.Context) {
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

	// Get item ID from URL
	itemIDStr := c.Param("id")
	itemID, err := primitive.ObjectIDFromHex(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_item_id",
			Message: "Invalid menu item ID format",
		})
		return
	}

	// Delete menu item
	if err := menuService.DeleteMenuItem(c.Request.Context(), itemID, userID); err != nil {
		if err == services.ErrUnauthorized {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "forbidden",
				Message: "You don't own this restaurant",
			})
			return
		}
		if err == services.ErrMenuItemNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "item_not_found",
				Message: "Menu item not found",
			})
			return
		}
		log.Printf("Failed to delete menu item: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "delete_failed",
			Message: "Failed to delete menu item",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Menu item deleted successfully",
	})
}
