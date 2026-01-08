package main

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/db"
	"ecommerce/internal/handlers"
	"ecommerce/internal/middleware"
	"ecommerce/internal/repository"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to DB
	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	//  check DB connection
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	// repository instance

	productRepo := repository.NewProductRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	cartRepo := repository.NewCartRepository(pool)

	// handler instance

	cartHandler := handlers.NewCartHandler(cartRepo)

	// Setup router
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// Health check
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "ecommerce api is running",
			"status":   "success",
			"database": "connected hai",
		})
	})

	publicRoute := router.Group("/") // use variable name

	{
		publicRoute.POST("/signup", handlers.CreateUserHandler(userRepo))
		publicRoute.POST("/login", handlers.LoginUserHandler(userRepo))
		publicRoute.GET("/products", handlers.GetAllProductsHandler(productRepo))
		publicRoute.GET("/products/:id", handlers.GetProductByIDHandler(productRepo))
	}

	userRoutes := router.Group("/")
	userRoutes.Use(middleware.AuthMiddleware())
	{
		userRoutes.PUT("/users/:id/email", handlers.UpdateUserEmailHandler(userRepo))
		userRoutes.PUT("/users/:id/password", handlers.UpdateUserPasswordHandler(userRepo))
		userRoutes.POST("/cart", cartHandler.AddToCartHandler)
		userRoutes.GET("/cart", cartHandler.GetCart)

	}

	adminRoutes := router.Group("/")
	adminRoutes.Use(middleware.AuthMiddleware(), middleware.AdminOnly())

	{
		adminRoutes.POST("/products", handlers.CreateProductHandler(productRepo))
		adminRoutes.PUT("/products/:id", handlers.UpdateProductHandler(productRepo))
		adminRoutes.DELETE("/products/:id", handlers.DeleteProductHandler(productRepo))
		adminRoutes.GET("/users", handlers.GetUserByEmailHandler(userRepo))
	}

	// Start server
	if cfg.Port == "" {
		cfg.Port = "8081" // fallback
	}
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
