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
	ErrRestaurantNotFound = errors.New("restaurant not found")
	ErrUnauthorized       = errors.New("unauthorized to access this restaurant")
	ErrRestaurantInactive = errors.New("restaurant is not active")
)

// RestaurantService handles restaurant-related business logic
type RestaurantService struct{}

// NewRestaurantService creates a new restaurant service
func NewRestaurantService() *RestaurantService {
	return &RestaurantService{}
}

// GetRestaurantByID retrieves a restaurant by ID
func (s *RestaurantService) GetRestaurantByID(ctx context.Context, restaurantID primitive.ObjectID) (*models.Restaurant, error) {
	collection := database.GetCollection("restaurants")

	var restaurant models.Restaurant
	err := collection.FindOne(ctx, bson.M{"_id": restaurantID}).Decode(&restaurant)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrRestaurantNotFound
		}
		return nil, fmt.Errorf("failed to fetch restaurant: %w", err)
	}

	return &restaurant, nil
}

// GetRestaurantByIDPublic retrieves an active restaurant (for public access)
func (s *RestaurantService) GetRestaurantByIDPublic(ctx context.Context, restaurantID primitive.ObjectID) (*models.Restaurant, error) {
	collection := database.GetCollection("restaurants")

	var restaurant models.Restaurant
	err := collection.FindOne(ctx, bson.M{
		"_id":       restaurantID,
		"is_active": true,
	}).Decode(&restaurant)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrRestaurantNotFound
		}
		return nil, fmt.Errorf("failed to fetch restaurant: %w", err)
	}

	return &restaurant, nil
}

// CreateRestaurant creates a new restaurant
func (s *RestaurantService) CreateRestaurant(ctx context.Context, restaurant *models.Restaurant, ownerID primitive.ObjectID) error {
	collection := database.GetCollection("restaurants")

	// Set timestamps and owner
	now := time.Now()
	restaurant.ID = primitive.NewObjectID()
	restaurant.OwnerUserID = ownerID
	restaurant.CreatedAt = now
	restaurant.UpdatedAt = now
	restaurant.IsActive = true

	// Generate QR code link
	restaurant.QRCodeLink = fmt.Sprintf("https://yourapp.com/r/%s", restaurant.ID.Hex())

	_, err := collection.InsertOne(ctx, restaurant)
	if err != nil {
		return fmt.Errorf("failed to create restaurant: %w", err)
	}

	return nil
}

// UpdateRestaurant updates an existing restaurant
func (s *RestaurantService) UpdateRestaurant(ctx context.Context, restaurantID, ownerID primitive.ObjectID, updates bson.M) error {
	collection := database.GetCollection("restaurants")

	// Verify ownership
	if err := s.VerifyOwnership(ctx, restaurantID, ownerID); err != nil {
		return err
	}

	// Add updated timestamp
	updates["updated_at"] = time.Now()

	// Prevent updating certain fields
	delete(updates, "_id")
	delete(updates, "owner_user_id")
	delete(updates, "created_at")

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": restaurantID},
		bson.M{"$set": updates},
	)

	if err != nil {
		return fmt.Errorf("failed to update restaurant: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrRestaurantNotFound
	}

	return nil
}

// DeleteRestaurant soft deletes a restaurant (sets is_active to false)
func (s *RestaurantService) DeleteRestaurant(ctx context.Context, restaurantID, ownerID primitive.ObjectID) error {
	collection := database.GetCollection("restaurants")

	// Verify ownership
	if err := s.VerifyOwnership(ctx, restaurantID, ownerID); err != nil {
		return err
	}

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": restaurantID},
		bson.M{"$set": bson.M{
			"is_active":  false,
			"updated_at": time.Now(),
		}},
	)

	if err != nil {
		return fmt.Errorf("failed to delete restaurant: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrRestaurantNotFound
	}

	return nil
}

// ListRestaurants lists all active restaurants with pagination
func (s *RestaurantService) ListRestaurants(ctx context.Context, page, limit int64) ([]models.Restaurant, int64, error) {
	collection := database.GetCollection("restaurants")

	// Calculate skip
	skip := (page - 1) * limit

	// Count total documents
	total, err := collection.CountDocuments(ctx, bson.M{"is_active": true})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count restaurants: %w", err)
	}

	// Find with pagination
	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(ctx, bson.M{"is_active": true}, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch restaurants: %w", err)
	}
	defer cursor.Close(ctx)

	var restaurants []models.Restaurant
	if err := cursor.All(ctx, &restaurants); err != nil {
		return nil, 0, fmt.Errorf("failed to decode restaurants: %w", err)
	}

	return restaurants, total, nil
}

// ListOwnerRestaurants lists restaurants owned by a specific user
func (s *RestaurantService) ListOwnerRestaurants(ctx context.Context, ownerID primitive.ObjectID) ([]models.Restaurant, error) {
	collection := database.GetCollection("restaurants")

	cursor, err := collection.Find(ctx, bson.M{"owner_user_id": ownerID})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch owner restaurants: %w", err)
	}
	defer cursor.Close(ctx)

	var restaurants []models.Restaurant
	if err := cursor.All(ctx, &restaurants); err != nil {
		return nil, fmt.Errorf("failed to decode restaurants: %w", err)
	}

	return restaurants, nil
}

// VerifyOwnership verifies that a user owns a restaurant
func (s *RestaurantService) VerifyOwnership(ctx context.Context, restaurantID, ownerID primitive.ObjectID) error {
	collection := database.GetCollection("restaurants")

	count, err := collection.CountDocuments(ctx, bson.M{
		"_id":           restaurantID,
		"owner_user_id": ownerID,
	})

	if err != nil {
		return fmt.Errorf("failed to verify ownership: %w", err)
	}

	if count == 0 {
		return ErrUnauthorized
	}

	return nil
}

// IsRestaurantActive checks if a restaurant is active
func (s *RestaurantService) IsRestaurantActive(ctx context.Context, restaurantID primitive.ObjectID) (bool, error) {
	collection := database.GetCollection("restaurants")

	count, err := collection.CountDocuments(ctx, bson.M{
		"_id":       restaurantID,
		"is_active": true,
	})

	if err != nil {
		return false, fmt.Errorf("failed to check restaurant status: %w", err)
	}

	return count > 0, nil
}
