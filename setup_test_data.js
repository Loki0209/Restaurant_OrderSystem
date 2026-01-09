// MongoDB Test Data Setup Script
// Run this with: mongosh restaurant_ordering_system < setup_test_data.js

print("Setting up test data for Restaurant Ordering System...\n");

// Connect to the database
db = db.getSiblingDB('restaurant_ordering_system');

// Clear existing data (optional - comment out if you want to keep existing data)
print("Clearing existing collections...");
db.users.deleteMany({});
db.restaurants.deleteMany({});
db.menu_items.deleteMany({});
db.orders.deleteMany({});
print("✓ Collections cleared\n");

// Create test owner user
print("Creating test owner user...");
const ownerId = new ObjectId();
db.users.insertOne({
  _id: ownerId,
  phone_number: "+1234567890",
  name: "Restaurant Owner",
  role: "restaurant_owner",
  created_at: new Date(),
  updated_at: new Date()
});
print("✓ Owner created with phone: +1234567890\n");

// Create test customer user
print("Creating test customer user...");
const customerId = new ObjectId();
db.users.insertOne({
  _id: customerId,
  phone_number: "+1987654321",
  name: "John Customer",
  role: "customer",
  created_at: new Date(),
  updated_at: new Date()
});
print("✓ Customer created with phone: +1987654321\n");

// Create test restaurants
print("Creating test restaurants...");

const restaurant1Id = new ObjectId();
db.restaurants.insertOne({
  _id: restaurant1Id,
  name: "The Golden Spoon",
  owner_user_id: ownerId,
  description: "Fine dining restaurant with exquisite cuisine",
  address: "123 Main St, Downtown",
  phone_number: "+1234567890",
  whatsapp_number: "+1234567890",
  email: "contact@goldenspoon.com",
  qr_code_link: "https://example.com/qr/golden-spoon",
  is_active: true,
  business_hours: {
    monday: { open: "09:00", close: "22:00", is_open: true },
    tuesday: { open: "09:00", close: "22:00", is_open: true },
    wednesday: { open: "09:00", close: "22:00", is_open: true },
    thursday: { open: "09:00", close: "22:00", is_open: true },
    friday: { open: "09:00", close: "23:00", is_open: true },
    saturday: { open: "10:00", close: "23:00", is_open: true },
    sunday: { open: "10:00", close: "21:00", is_open: true }
  },
  rating: 4.5,
  total_reviews: 150,
  image_url: "https://example.com/images/golden-spoon.jpg",
  created_at: new Date(),
  updated_at: new Date()
});

const restaurant2Id = new ObjectId();
db.restaurants.insertOne({
  _id: restaurant2Id,
  name: "Burger Palace",
  owner_user_id: ownerId,
  description: "Best burgers in town",
  address: "456 Oak Ave, Food District",
  phone_number: "+1234567891",
  whatsapp_number: "+1234567891",
  email: "info@burgerpalace.com",
  qr_code_link: "https://example.com/qr/burger-palace",
  is_active: true,
  business_hours: {
    monday: { open: "11:00", close: "23:00", is_open: true },
    tuesday: { open: "11:00", close: "23:00", is_open: true },
    wednesday: { open: "11:00", close: "23:00", is_open: true },
    thursday: { open: "11:00", close: "23:00", is_open: true },
    friday: { open: "11:00", close: "00:00", is_open: true },
    saturday: { open: "11:00", close: "00:00", is_open: true },
    sunday: { open: "11:00", close: "22:00", is_open: true }
  },
  rating: 4.2,
  total_reviews: 89,
  image_url: "https://example.com/images/burger-palace.jpg",
  created_at: new Date(),
  updated_at: new Date()
});

print("✓ Created 2 restaurants\n");

// Create menu items for The Golden Spoon
print("Creating menu items for The Golden Spoon...");

const menuItems1 = [
  {
    restaurant_id: restaurant1Id,
    name: "Grilled Salmon",
    description: "Fresh Atlantic salmon with herbs and lemon butter",
    price: 24.99,
    category: "Main Course",
    image_url: "https://example.com/images/salmon.jpg",
    is_in_stock: true,
    is_vegetarian: false,
    is_vegan: false,
    spice_level: "mild",
    preparation_time_minutes: 25,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant1Id,
    name: "Caesar Salad",
    description: "Crispy romaine lettuce with parmesan and croutons",
    price: 12.99,
    category: "Appetizers",
    image_url: "https://example.com/images/caesar.jpg",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: false,
    spice_level: "none",
    preparation_time_minutes: 10,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant1Id,
    name: "Chocolate Lava Cake",
    description: "Warm chocolate cake with molten center and vanilla ice cream",
    price: 8.99,
    category: "Desserts",
    image_url: "https://example.com/images/lava-cake.jpg",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: false,
    spice_level: "none",
    preparation_time_minutes: 15,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant1Id,
    name: "Mushroom Risotto",
    description: "Creamy arborio rice with wild mushrooms and truffle oil",
    price: 18.99,
    category: "Main Course",
    image_url: "https://example.com/images/risotto.jpg",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: false,
    spice_level: "none",
    preparation_time_minutes: 20,
    created_at: new Date(),
    updated_at: new Date()
  }
];

db.menu_items.insertMany(menuItems1);
print("✓ Created 4 menu items for The Golden Spoon\n");

// Create menu items for Burger Palace
print("Creating menu items for Burger Palace...");

const menuItems2 = [
  {
    restaurant_id: restaurant2Id,
    name: "Classic Cheeseburger",
    description: "Juicy beef patty with cheddar, lettuce, tomato, and special sauce",
    price: 10.99,
    category: "Burgers",
    image_url: "https://example.com/images/cheeseburger.jpg",
    is_in_stock: true,
    is_vegetarian: false,
    is_vegan: false,
    spice_level: "none",
    preparation_time_minutes: 12,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant2Id,
    name: "Veggie Burger",
    description: "Plant-based patty with avocado and chipotle mayo",
    price: 11.99,
    category: "Burgers",
    image_url: "https://example.com/images/veggie-burger.jpg",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: true,
    spice_level: "mild",
    preparation_time_minutes: 12,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant2Id,
    name: "Loaded Fries",
    description: "Crispy fries topped with cheese, bacon, and sour cream",
    price: 6.99,
    category: "Sides",
    image_url: "https://example.com/images/loaded-fries.jpg",
    is_in_stock: true,
    is_vegetarian: false,
    is_vegan: false,
    spice_level: "none",
    preparation_time_minutes: 8,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant2Id,
    name: "Chocolate Milkshake",
    description: "Thick and creamy chocolate milkshake",
    price: 5.99,
    category: "Beverages",
    image_url: "https://example.com/images/milkshake.jpg",
    is_in_stock: true,
    is_vegetarian: true,
    is_vegan: false,
    spice_level: "none",
    preparation_time_minutes: 5,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    restaurant_id: restaurant2Id,
    name: "Spicy Chicken Burger",
    description: "Crispy chicken with hot sauce, jalapeños, and pepper jack cheese",
    price: 12.99,
    category: "Burgers",
    image_url: "https://example.com/images/spicy-chicken.jpg",
    is_in_stock: false, // Out of stock for testing
    is_vegetarian: false,
    is_vegan: false,
    spice_level: "hot",
    preparation_time_minutes: 15,
    created_at: new Date(),
    updated_at: new Date()
  }
];

db.menu_items.insertMany(menuItems2);
print("✓ Created 5 menu items for Burger Palace (1 out of stock)\n");

// Create indexes
print("Creating indexes...");

db.users.createIndex({ "phone_number": 1 }, { unique: true });
db.restaurants.createIndex({ "owner_user_id": 1 });
db.restaurants.createIndex({ "is_active": 1 });
db.menu_items.createIndex({ "restaurant_id": 1 });
db.menu_items.createIndex({ "restaurant_id": 1, "category": 1 });
db.menu_items.createIndex({ "is_in_stock": 1 });
db.orders.createIndex({ "user_id": 1 });
db.orders.createIndex({ "restaurant_id": 1 });
db.orders.createIndex({ "order_number": 1 }, { unique: true });
db.orders.createIndex({ "status": 1 });
db.orders.createIndex({ "payment_status": 1 });

print("✓ Indexes created\n");

// Print summary
print("=====================================");
print("Test Data Setup Complete!");
print("=====================================\n");

print("Test Credentials:");
print("- Restaurant Owner: +1234567890");
print("- Customer: +1987654321");
print("- OTP will be printed in server console\n");

print("Restaurants:");
const restaurants = db.restaurants.find({}, { name: 1, _id: 1 }).toArray();
restaurants.forEach(r => {
  print(`- ${r.name}: ${r._id}`);
});

print("\nMenu Items:");
const itemCount1 = db.menu_items.countDocuments({ restaurant_id: restaurant1Id });
const itemCount2 = db.menu_items.countDocuments({ restaurant_id: restaurant2Id });
print(`- The Golden Spoon: ${itemCount1} items`);
print(`- Burger Palace: ${itemCount2} items`);

print("\n✓ Ready for testing!");
print("Run the server with: go run cmd/server/main.go");
