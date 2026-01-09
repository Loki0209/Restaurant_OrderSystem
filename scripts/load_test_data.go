package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	db := client.Database("restaurant_ordering_system")

	fmt.Println("Clearing existing collections...")
	db.Collection("users").Drop(ctx)
	db.Collection("restaurants").Drop(ctx)
	db.Collection("menu_items").Drop(ctx)
	db.Collection("orders").Drop(ctx)

	// Create test users
	fmt.Println("Creating test users...")
	ownerID := primitive.NewObjectID()
	customerID := primitive.NewObjectID()

	users := []interface{}{
		bson.M{
			"_id":          ownerID,
			"phone_number": "+1234567890",
			"name":         "Restaurant Owner",
			"role":         "restaurant_owner",
			"created_at":   time.Now(),
			"updated_at":   time.Now(),
		},
		bson.M{
			"_id":          customerID,
			"phone_number": "+1987654321",
			"name":         "John Customer",
			"role":         "customer",
			"created_at":   time.Now(),
			"updated_at":   time.Now(),
		},
	}
	db.Collection("users").InsertMany(ctx, users)
	fmt.Println("✓ Created 2 users")

	// Create restaurants
	fmt.Println("Creating restaurants...")
	restaurant1ID := primitive.NewObjectID()
	restaurant2ID := primitive.NewObjectID()

	restaurants := []interface{}{
		bson.M{
			"_id":               restaurant1ID,
			"name":              "The Golden Spoon",
			"owner_user_id":     ownerID,
			"description":       "Fine dining restaurant with exquisite cuisine",
			"address":           "123 Main St, Downtown",
			"phone_number":      "+1234567890",
			"whatsapp_number":   "+1234567890",
			"email":             "contact@goldenspoon.com",
			"qr_code_link":      "https://example.com/qr/golden-spoon",
			"is_active":         true,
			"rating":            4.5,
			"total_reviews":     150,
			"image_url":         "https://example.com/images/golden-spoon.jpg",
			"created_at":        time.Now(),
			"updated_at":        time.Now(),
		},
		bson.M{
			"_id":               restaurant2ID,
			"name":              "Burger Palace",
			"owner_user_id":     ownerID,
			"description":       "Best burgers in town",
			"address":           "456 Oak Ave, Food District",
			"phone_number":      "+1234567891",
			"whatsapp_number":   "+1234567891",
			"email":             "info@burgerpalace.com",
			"qr_code_link":      "https://example.com/qr/burger-palace",
			"is_active":         true,
			"rating":            4.2,
			"total_reviews":     89,
			"image_url":         "https://example.com/images/burger-palace.jpg",
			"created_at":        time.Now(),
			"updated_at":        time.Now(),
		},
	}
	db.Collection("restaurants").InsertMany(ctx, restaurants)
	fmt.Println("✓ Created 2 restaurants")

	// Create menu items
	fmt.Println("Creating menu items...")
	menuItems := []interface{}{
		// The Golden Spoon items
		bson.M{
			"restaurant_id":            restaurant1ID,
			"name":                     "Grilled Salmon",
			"description":              "Fresh Atlantic salmon with herbs and lemon butter",
			"price":                    24.99,
			"category":                 "Main Course",
			"image_url":                "https://example.com/images/salmon.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            false,
			"is_vegan":                 false,
			"spice_level":              "mild",
			"preparation_time_minutes": 25,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant1ID,
			"name":                     "Caesar Salad",
			"description":              "Crispy romaine lettuce with parmesan and croutons",
			"price":                    12.99,
			"category":                 "Appetizers",
			"image_url":                "https://example.com/images/caesar.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            true,
			"is_vegan":                 false,
			"spice_level":              "none",
			"preparation_time_minutes": 10,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant1ID,
			"name":                     "Chocolate Lava Cake",
			"description":              "Warm chocolate cake with molten center and vanilla ice cream",
			"price":                    8.99,
			"category":                 "Desserts",
			"image_url":                "https://example.com/images/lava-cake.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            true,
			"is_vegan":                 false,
			"spice_level":              "none",
			"preparation_time_minutes": 15,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant1ID,
			"name":                     "Mushroom Risotto",
			"description":              "Creamy arborio rice with wild mushrooms and truffle oil",
			"price":                    18.99,
			"category":                 "Main Course",
			"image_url":                "https://example.com/images/risotto.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            true,
			"is_vegan":                 false,
			"spice_level":              "none",
			"preparation_time_minutes": 20,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		// Burger Palace items
		bson.M{
			"restaurant_id":            restaurant2ID,
			"name":                     "Classic Cheeseburger",
			"description":              "Juicy beef patty with cheddar, lettuce, tomato, and special sauce",
			"price":                    10.99,
			"category":                 "Burgers",
			"image_url":                "https://example.com/images/cheeseburger.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            false,
			"is_vegan":                 false,
			"spice_level":              "none",
			"preparation_time_minutes": 12,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant2ID,
			"name":                     "Veggie Burger",
			"description":              "Plant-based patty with avocado and chipotle mayo",
			"price":                    11.99,
			"category":                 "Burgers",
			"image_url":                "https://example.com/images/veggie-burger.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            true,
			"is_vegan":                 true,
			"spice_level":              "mild",
			"preparation_time_minutes": 12,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant2ID,
			"name":                     "Loaded Fries",
			"description":              "Crispy fries topped with cheese, bacon, and sour cream",
			"price":                    6.99,
			"category":                 "Sides",
			"image_url":                "https://example.com/images/loaded-fries.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            false,
			"is_vegan":                 false,
			"spice_level":              "none",
			"preparation_time_minutes": 8,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant2ID,
			"name":                     "Chocolate Milkshake",
			"description":              "Thick and creamy chocolate milkshake",
			"price":                    5.99,
			"category":                 "Beverages",
			"image_url":                "https://example.com/images/milkshake.jpg",
			"is_in_stock":              true,
			"is_vegetarian":            true,
			"is_vegan":                 false,
			"spice_level":              "none",
			"preparation_time_minutes": 5,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
		bson.M{
			"restaurant_id":            restaurant2ID,
			"name":                     "Spicy Chicken Burger",
			"description":              "Crispy chicken with hot sauce, jalapeños, and pepper jack cheese",
			"price":                    12.99,
			"category":                 "Burgers",
			"image_url":                "https://example.com/images/spicy-chicken.jpg",
			"is_in_stock":              false, // Out of stock for testing
			"is_vegetarian":            false,
			"is_vegan":                 false,
			"spice_level":              "hot",
			"preparation_time_minutes": 15,
			"created_at":               time.Now(),
			"updated_at":               time.Now(),
		},
	}
	db.Collection("menu_items").InsertMany(ctx, menuItems)
	fmt.Println("✓ Created 9 menu items")

	// Create indexes
	fmt.Println("Creating indexes...")
	db.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "phone_number", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	db.Collection("restaurants").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "owner_user_id", Value: 1}},
	})
	db.Collection("restaurants").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "is_active", Value: 1}},
	})
	db.Collection("menu_items").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "restaurant_id", Value: 1}},
	})
	db.Collection("orders").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}},
	})
	db.Collection("orders").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "restaurant_id", Value: 1}},
	})
	db.Collection("orders").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "order_number", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	fmt.Println("✓ Indexes created")

	fmt.Println("\n=====================================")
	fmt.Println("Test Data Setup Complete!")
	fmt.Println("=====================================")
	fmt.Println("\nTest Credentials:")
	fmt.Println("- Restaurant Owner: +1234567890")
	fmt.Println("- Customer: +1987654321")
	fmt.Println("- OTP will be printed in server console")
	fmt.Println("\nRestaurants:")
	fmt.Printf("- The Golden Spoon: %s\n", restaurant1ID.Hex())
	fmt.Printf("- Burger Palace: %s\n", restaurant2ID.Hex())
	fmt.Println("\n✓ Ready for testing!")
	fmt.Println("Server is running at: http://localhost:8080")
}
