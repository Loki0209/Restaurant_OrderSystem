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
	ErrMenuItemNotFound = errors.New("menu item not found")
	ErrInvalidPrice     = errors.New("price must be greater than 0")
)

// MenuService handles menu-related business logic
type MenuService struct {
	restaurantService *RestaurantService
}

// NewMenuService creates a new menu service
func NewMenuService(restaurantService *RestaurantService) *MenuService {
	return &MenuService{
		restaurantService: restaurantService,
	}
}

// GetMenuByRestaurantID retrieves all menu items for a restaurant (public access)
func (s *MenuService) GetMenuByRestaurantID(ctx context.Context, restaurantID primitive.ObjectID, inStockOnly bool) ([]models.MenuItem, error) {
	// Verify restaurant exists and is active
	restaurant, err := s.restaurantService.GetRestaurantByIDPublic(ctx, restaurantID)
	if err != nil {
		return nil, err
	}

	collection := database.GetCollection("menu_items")

	// Build filter
	filter := bson.M{"restaurant_id": restaurant.ID}
	if inStockOnly {
		filter["is_in_stock"] = true
	}

	// Sort by category and name
	opts := options.Find().SetSort(bson.D{
		{Key: "category", Value: 1},
		{Key: "name", Value: 1},
	})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch menu items: %w", err)
	}
	defer cursor.Close(ctx)

	var menuItems []models.MenuItem
	if err := cursor.All(ctx, &menuItems); err != nil {
		return nil, fmt.Errorf("failed to decode menu items: %w", err)
	}

	return menuItems, nil
}

// GetMenuItemByID retrieves a specific menu item
func (s *MenuService) GetMenuItemByID(ctx context.Context, itemID primitive.ObjectID) (*models.MenuItem, error) {
	collection := database.GetCollection("menu_items")

	var menuItem models.MenuItem
	err := collection.FindOne(ctx, bson.M{"_id": itemID}).Decode(&menuItem)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrMenuItemNotFound
		}
		return nil, fmt.Errorf("failed to fetch menu item: %w", err)
	}

	return &menuItem, nil
}

// CreateMenuItem creates a new menu item
func (s *MenuService) CreateMenuItem(ctx context.Context, menuItem *models.MenuItem, ownerID primitive.ObjectID) error {
	// Verify ownership of restaurant
	if err := s.restaurantService.VerifyOwnership(ctx, menuItem.RestaurantID, ownerID); err != nil {
		return err
	}

	// Validate price
	if menuItem.Price <= 0 {
		return ErrInvalidPrice
	}

	collection := database.GetCollection("menu_items")

	// Set timestamps
	now := time.Now()
	menuItem.ID = primitive.NewObjectID()
	menuItem.CreatedAt = now
	menuItem.UpdatedAt = now

	// Default to in stock
	menuItem.IsInStock = true

	_, err := collection.InsertOne(ctx, menuItem)
	if err != nil {
		return fmt.Errorf("failed to create menu item: %w", err)
	}

	return nil
}

// UpdateMenuItem updates an existing menu item
func (s *MenuService) UpdateMenuItem(ctx context.Context, itemID, ownerID primitive.ObjectID, updates bson.M) error {
	collection := database.GetCollection("menu_items")

	// Get the menu item to verify restaurant ownership
	menuItem, err := s.GetMenuItemByID(ctx, itemID)
	if err != nil {
		return err
	}

	// Verify ownership of the restaurant
	if err := s.restaurantService.VerifyOwnership(ctx, menuItem.RestaurantID, ownerID); err != nil {
		return err
	}

	// Validate price if being updated
	if price, ok := updates["price"].(float64); ok {
		if price <= 0 {
			return ErrInvalidPrice
		}
	}

	// Add updated timestamp
	updates["updated_at"] = time.Now()

	// Prevent updating certain fields
	delete(updates, "_id")
	delete(updates, "restaurant_id")
	delete(updates, "created_at")

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": itemID},
		bson.M{"$set": updates},
	)

	if err != nil {
		return fmt.Errorf("failed to update menu item: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrMenuItemNotFound
	}

	return nil
}

// UpdateMenuItemStock updates the stock status of a menu item
func (s *MenuService) UpdateMenuItemStock(ctx context.Context, itemID, ownerID primitive.ObjectID, isInStock bool) error {
	return s.UpdateMenuItem(ctx, itemID, ownerID, bson.M{"is_in_stock": isInStock})
}

// DeleteMenuItem deletes a menu item
func (s *MenuService) DeleteMenuItem(ctx context.Context, itemID, ownerID primitive.ObjectID) error {
	collection := database.GetCollection("menu_items")

	// Get the menu item to verify restaurant ownership
	menuItem, err := s.GetMenuItemByID(ctx, itemID)
	if err != nil {
		return err
	}

	// Verify ownership of the restaurant
	if err := s.restaurantService.VerifyOwnership(ctx, menuItem.RestaurantID, ownerID); err != nil {
		return err
	}

	result, err := collection.DeleteOne(ctx, bson.M{"_id": itemID})
	if err != nil {
		return fmt.Errorf("failed to delete menu item: %w", err)
	}

	if result.DeletedCount == 0 {
		return ErrMenuItemNotFound
	}

	return nil
}

// GetMenuItemsByCategory retrieves menu items by category
func (s *MenuService) GetMenuItemsByCategory(ctx context.Context, restaurantID primitive.ObjectID, category string) ([]models.MenuItem, error) {
	collection := database.GetCollection("menu_items")

	filter := bson.M{
		"restaurant_id": restaurantID,
		"category":      category,
		"is_in_stock":   true,
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch menu items: %w", err)
	}
	defer cursor.Close(ctx)

	var menuItems []models.MenuItem
	if err := cursor.All(ctx, &menuItems); err != nil {
		return nil, fmt.Errorf("failed to decode menu items: %w", err)
	}

	return menuItems, nil
}

// SearchMenuItems searches for menu items by name or description
func (s *MenuService) SearchMenuItems(ctx context.Context, restaurantID primitive.ObjectID, searchQuery string) ([]models.MenuItem, error) {
	collection := database.GetCollection("menu_items")

	filter := bson.M{
		"restaurant_id": restaurantID,
		"$or": []bson.M{
			{"name": bson.M{"$regex": searchQuery, "$options": "i"}},
			{"description": bson.M{"$regex": searchQuery, "$options": "i"}},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to search menu items: %w", err)
	}
	defer cursor.Close(ctx)

	var menuItems []models.MenuItem
	if err := cursor.All(ctx, &menuItems); err != nil {
		return nil, fmt.Errorf("failed to decode menu items: %w", err)
	}

	return menuItems, nil
}

// BulkUpdateStock updates stock status for multiple items
func (s *MenuService) BulkUpdateStock(ctx context.Context, restaurantID, ownerID primitive.ObjectID, itemIDs []primitive.ObjectID, isInStock bool) error {
	// Verify ownership of restaurant
	if err := s.restaurantService.VerifyOwnership(ctx, restaurantID, ownerID); err != nil {
		return err
	}

	collection := database.GetCollection("menu_items")

	filter := bson.M{
		"_id":           bson.M{"$in": itemIDs},
		"restaurant_id": restaurantID,
	}

	update := bson.M{
		"$set": bson.M{
			"is_in_stock": isInStock,
			"updated_at":  time.Now(),
		},
	}

	_, err := collection.UpdateMany(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to bulk update stock: %w", err)
	}

	return nil
}
