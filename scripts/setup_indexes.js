// MongoDB Index Setup Script
// Run this script to create all necessary indexes for optimal performance
// Usage: mongosh < setup_indexes.js

use restaurant_ordering_system;

print("Creating indexes for restaurant_ordering_system database...\n");

// ===========================
// Users Collection Indexes
// ===========================
print("Creating Users collection indexes...");

db.users.createIndex(
  { phone_number: 1 },
  { unique: true, name: "idx_users_phone_number" }
);

db.users.createIndex(
  { email: 1 },
  { unique: true, sparse: true, name: "idx_users_email" }
);

db.users.createIndex(
  { role: 1 },
  { name: "idx_users_role" }
);

db.users.createIndex(
  { created_at: -1 },
  { name: "idx_users_created_at" }
);

print("✓ Users indexes created\n");

// ===========================
// Restaurants Collection Indexes
// ===========================
print("Creating Restaurants collection indexes...");

db.restaurants.createIndex(
  { owner_user_id: 1 },
  { name: "idx_restaurants_owner_user_id" }
);

db.restaurants.createIndex(
  { is_active: 1 },
  { name: "idx_restaurants_is_active" }
);

db.restaurants.createIndex(
  { name: 1 },
  { name: "idx_restaurants_name" }
);

db.restaurants.createIndex(
  { created_at: -1 },
  { name: "idx_restaurants_created_at" }
);

// Compound index for active restaurant listing
db.restaurants.createIndex(
  { is_active: 1, created_at: -1 },
  { name: "idx_restaurants_active_created" }
);

print("✓ Restaurants indexes created\n");

// ===========================
// Menu Items Collection Indexes
// ===========================
print("Creating Menu Items collection indexes...");

db.menu_items.createIndex(
  { restaurant_id: 1 },
  { name: "idx_menu_items_restaurant_id" }
);

db.menu_items.createIndex(
  { category: 1 },
  { name: "idx_menu_items_category" }
);

db.menu_items.createIndex(
  { is_in_stock: 1 },
  { name: "idx_menu_items_is_in_stock" }
);

// Compound index for restaurant menu queries
db.menu_items.createIndex(
  { restaurant_id: 1, category: 1, is_in_stock: 1 },
  { name: "idx_menu_items_restaurant_category_stock" }
);

// Text index for menu item search
db.menu_items.createIndex(
  { name: "text", description: "text" },
  { name: "idx_menu_items_text_search" }
);

db.menu_items.createIndex(
  { created_at: -1 },
  { name: "idx_menu_items_created_at" }
);

print("✓ Menu Items indexes created\n");

// ===========================
// Orders Collection Indexes
// ===========================
print("Creating Orders collection indexes...");

db.orders.createIndex(
  { order_number: 1 },
  { unique: true, name: "idx_orders_order_number" }
);

db.orders.createIndex(
  { user_id: 1 },
  { name: "idx_orders_user_id" }
);

db.orders.createIndex(
  { restaurant_id: 1 },
  { name: "idx_orders_restaurant_id" }
);

db.orders.createIndex(
  { status: 1 },
  { name: "idx_orders_status" }
);

db.orders.createIndex(
  { payment_status: 1 },
  { name: "idx_orders_payment_status" }
);

db.orders.createIndex(
  { created_at: -1 },
  { name: "idx_orders_created_at" }
);

// Compound indexes for common queries
db.orders.createIndex(
  { user_id: 1, created_at: -1 },
  { name: "idx_orders_user_created" }
);

db.orders.createIndex(
  { restaurant_id: 1, status: 1, created_at: -1 },
  { name: "idx_orders_restaurant_status_created" }
);

db.orders.createIndex(
  { restaurant_id: 1, created_at: -1 },
  { name: "idx_orders_restaurant_created" }
);

// Index for payment tracking
db.orders.createIndex(
  { payment_status: 1, created_at: -1 },
  { name: "idx_orders_payment_created" }
);

print("✓ Orders indexes created\n");

// ===========================
// Verify Indexes
// ===========================
print("\n=================================");
print("Index Creation Summary");
print("=================================\n");

print("Users Collection Indexes:");
printjson(db.users.getIndexes());

print("\nRestaurants Collection Indexes:");
printjson(db.restaurants.getIndexes());

print("\nMenu Items Collection Indexes:");
printjson(db.menu_items.getIndexes());

print("\nOrders Collection Indexes:");
printjson(db.orders.getIndexes());

print("\n=================================");
print("All indexes created successfully!");
print("=================================\n");
