package server

import (
	_ "github.com/AhmedElgmaizy19/GO-Ecommerce/docs"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/config"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Server represents the HTTP server for the application.
type Server struct {
	config         *config.Config
	db             *gorm.DB
	logger         *zerolog.Logger
	authService    *services.AuthService
	productService *services.ProductService
	userService    *services.UserService
	uploadService  *services.UploadService
	cartService   *services.CartService
	orderService  *services.OrderService
}

// NewServer creates a new Server instance with the provided configuration and logger.
func NewServer(config *config.Config, db *gorm.DB, logger *zerolog.Logger,
	authService *services.AuthService,
	productService *services.ProductService,
	userService *services.UserService,
	uploadService *services.UploadService,
	cartService *services.CartService,
	orderService *services.OrderService,
) *Server {
	return &Server{
		config:         config,
		db:             db,
		logger:         logger,
		authService:    authService,
		productService: productService,
		userService:    userService,
		uploadService:  uploadService,
		cartService:    cartService,
		orderService: orderService,
	}
}

// SetupRoutes sets up the routes for the server and returns a gin.Engine instance.
func (s *Server) SetupRoutes() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(s.corsMiddleware())
	router.GET("/health", s.healthCheckHandler)

	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.StaticFile("/api-docs", "./docs/rapidoc.html")

	router.Static("/uploads", "./uploads")

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", s.register)
			auth.POST("/login", s.login)
			auth.POST("/refresh", s.refreshToken)
			auth.POST("/logout", s.logout)
		}

		protected := api.Group("/")
		protected.Use(s.authMiddleware())
		{
			userRoutes := protected.Group("/user")
			{
				userRoutes.GET("/profile", s.GetProfile)
				userRoutes.PUT("/profile", s.UpdateProfile)
			}
		}

		// category routes
		categoryRoutes := protected.Group("/categories")
		{
			categoryRoutes.POST("/", s.adminMiddleware(), s.createCategory)
			categoryRoutes.PUT("/:id", s.adminMiddleware(), s.updateCategory)
			categoryRoutes.DELETE("/:id", s.adminMiddleware(), s.deleteCategory)

		}

		// product routes
		productRoutes := protected.Group("/products")
		{
			productRoutes.POST("/", s.adminMiddleware(), s.createProduct)
			productRoutes.PUT("/:id", s.adminMiddleware(), s.updateProduct)
			productRoutes.DELETE("/:id", s.adminMiddleware(), s.deleteProduct)
			productRoutes.POST("/:id/image",s.adminMiddleware() ,s.uploadProductImage)
		}

		cartRoutes := protected.Group("/cart")
		{
			cartRoutes.GET("/", s.getCart)
			cartRoutes.POST("/items", s.addToCart)
			cartRoutes.PUT("/items/:id", s.updateCartItem)
			cartRoutes.DELETE("/items/:id", s.removeFromCart)
		}

		orderRoutes := protected.Group("/order")
		{
			orderRoutes.POST("/",s.createOrderHandler)
			orderRoutes.GET("/",s.getOrdersHandler)
			orderRoutes.GET("/:id",s.getOrderHandler)
		}

		// puplic routes
		api.GET("/categories", s.getCategories)
		api.GET("/products", s.getProducts)
		api.GET("/products/:id", s.getProduct)

	}
	return router
}

func (s *Server) healthCheckHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}

func (s *Server) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
