package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/AhmedElgmaizy19/GO-Ecommerce/docs"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/config"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/database"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/events"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/interfaces"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/logger"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/providers"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/server"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
)

// @title E-Commerce API
// @version 1.0
// @description A modern e-commerce API built with Go, Gin, and GORM
// @termsOfService http://swagger.io/terms/

// @contact.name   ahmed elgmaizy
// @contact.url    http://linkedin.com/in/abahjoseph
// @contact.email  no-email@no-email

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @schemas http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	log := logger.New()

	cfg, err := config.Load()

	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")

	}

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}

	mainDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to get database connection")
	}
	defer func() {
		if err := mainDB.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close database connection")
		}
	}()
	ctx := context.Background()
	event, err := events.NewEventPublisher(ctx, &cfg.AWS)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create event publisher")
		return
	}

	gin.SetMode(cfg.Server.GinMode)

	authService := services.NewAuthService(db, cfg, *event)
	productService := services.NewProductService(db)
	userService := services.NewUserService(db)

	var uploadProvider interfaces.UploadService

	if cfg.Upload.UploadeProvider == "s3" {
		uploadProvider = providers.NewS3Provider(cfg)
	} else {
		uploadProvider = providers.NewLocalProvider(cfg.Upload.Path)
	}

	uploadService := services.NewUploadService(uploadProvider)
	cartService := services.NewCartService(db)
	orderService := services.NewOrderService(db)
	server := server.NewServer(cfg, db, &log, authService, productService, userService, uploadService, cartService, orderService)
	router := server.SetupRoutes()

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.Server.Port).Msg("starting http server")
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start http server")
		}
	}()

	shutdownSignalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-shutdownSignalCtx.Done()
	log.Info().Msg("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("failed to shutdown http server")
	}

	log.Info().Msg("http server stopped gracefully")
}
