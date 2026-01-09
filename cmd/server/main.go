package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/restaurant-ordering-system/config"
	"github.com/yourusername/restaurant-ordering-system/internal/auth"
	"github.com/yourusername/restaurant-ordering-system/internal/middleware"
	"github.com/yourusername/restaurant-ordering-system/internal/order"
	"github.com/yourusername/restaurant-ordering-system/internal/restaurant"
	"github.com/yourusername/restaurant-ordering-system/internal/services"
	"github.com/yourusername/restaurant-ordering-system/pkg/database"
)

func main() {
	// Load configuration
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	cfg := config.GetConfig()
	log.Println("Configuration loaded successfully")

	// Initialize MongoDB connection
	if err := database.InitMongoDB(cfg.MongoURI); err != nil {
		log.Fatalf("Failed to initialize MongoDB: %v", err)
	}
	log.Println("MongoDB initialized successfully")

	// Initialize auth service
	auth.InitAuthService()
	log.Println("Auth service initialized successfully")

	// Initialize restaurant services
	restaurantService := services.NewRestaurantService()
	menuService := services.NewMenuService(restaurantService)
	restaurant.InitServices()
	log.Println("Restaurant services initialized successfully")

	// Initialize order service
	order.InitServices(restaurantService, menuService)
	log.Println("Order service initialized successfully")

	// Setup graceful shutdown
	defer func() {
		if err := database.DisconnectMongoDB(); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	// Initialize Gin router
	router := setupRouter()

	// Setup graceful shutdown handler
	go handleGracefulShutdown()

	// Start server
	serverAddr := ":" + cfg.Port
	log.Printf("Starting server on %s", serverAddr)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// setupRouter configures and returns the Gin router
func setupRouter() *gin.Engine {
	// Set Gin mode (can be configured via environment)
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Health check route
	router.GET("/health", healthCheckHandler)

	// API v1 routes group
	v1 := router.Group("/api/v1")
	{
		// ========================================
		// Public Routes (No authentication)
		// ========================================
		publicRoutes := v1.Group("/public")
		{
			// Restaurant public endpoints
			publicRoutes.GET("/restaurants", restaurant.ListRestaurantsHandler)
			publicRoutes.GET("/restaurant/:id", restaurant.GetRestaurantDetailsHandler)
			publicRoutes.GET("/restaurant/:id/menu", restaurant.GetRestaurantMenuHandler)
		}

		// ========================================
		// Auth Routes (Public)
		// ========================================
		authRoutes := v1.Group("/auth")
		{
			authRoutes.POST("/send-otp", auth.SendOTPHandler)
			authRoutes.POST("/verify-otp", auth.VerifyOTPHandler)
			authRoutes.POST("/refresh", auth.RefreshTokenHandler)
			authRoutes.POST("/logout", auth.LogoutHandler)
		}

		// ========================================
		// Protected Routes (Authentication required)
		// ========================================
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// User profile
			protected.GET("/profile", auth.GetProfileHandler)

			// Order endpoints (customer)
			protected.POST("/order", order.CreateOrderHandler)
			protected.GET("/orders", order.GetUserOrdersHandler)
			protected.GET("/order/:id", order.GetOrderDetailsHandler)
			protected.DELETE("/order/:id", order.CancelOrderHandler)
		}

		// ========================================
		// Admin Routes (Restaurant Owner/Admin)
		// ========================================
		adminRoutes := v1.Group("/admin")
		adminRoutes.Use(middleware.AuthMiddleware())
		adminRoutes.Use(middleware.RequireRole("restaurant_owner", "admin"))
		{
			// Restaurant management
			adminRoutes.POST("/restaurant/item", restaurant.CreateMenuItemHandler)
			adminRoutes.PATCH("/restaurant/item/:id", restaurant.UpdateMenuItemHandler)
			adminRoutes.DELETE("/restaurant/item/:id", restaurant.DeleteMenuItemHandler)

			// Order management (restaurant owner)
			adminRoutes.GET("/orders", order.GetRestaurantOrdersHandler)
			adminRoutes.PATCH("/order/:id/status", order.UpdateOrderStatusHandler)
		}

		// ========================================
		// Payment Webhook (Public - no auth)
		// ========================================
		v1.POST("/payment/webhook", order.PaymentWebhookHandler)
	}

	return router
}

// healthCheckHandler handles the health check endpoint
func healthCheckHandler(c *gin.Context) {
	// Check database connection
	dbStatus := "connected"
	if err := database.GetClient().Ping(c.Request.Context(), nil); err != nil {
		dbStatus = "disconnected"
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "unhealthy",
			"database": dbStatus,
			"error":    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"database": dbStatus,
		"service":  "restaurant-ordering-system",
	})
}

// handleGracefulShutdown sets up a signal handler for graceful shutdown
func handleGracefulShutdown() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutting down gracefully...")

	// Perform cleanup
	if err := database.DisconnectMongoDB(); err != nil {
		log.Printf("Error during MongoDB disconnect: %v", err)
	}

	os.Exit(0)
}
