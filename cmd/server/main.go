package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-fiber-api/config"
	"go-fiber-api/database"
	"go-fiber-api/internal/auth"
	"go-fiber-api/internal/role"
	"go-fiber-api/internal/user"
	"go-fiber-api/middleware"
	pkgJwt "go-fiber-api/pkg/jwt"
	pkgLogger "go-fiber-api/pkg/logger"
	"go-fiber-api/pkg/response"
	pkgValidator "go-fiber-api/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Initialize Logger
	appLogger := pkgLogger.NewLogger()
	appLogger.Info("Starting Go Fiber API Server...")

	// 3. Initialize Database Connection
	db, err := database.InitPostgres(cfg)
	if err != nil {
		appLogger.Error("Failed to initialize database: %v", err)
		log.Fatalf("Database error: %v", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(&role.Role{}, &user.User{}); err != nil {
		appLogger.Error("Failed to auto-migrate database schemas: %v", err)
	} else {
		appLogger.Info("Database auto-migration completed successfully")
	}

	// 4. Initialize Utilities
	jwtManager := pkgJwt.NewJWTManager(cfg.JWTSecret, cfg.JWTExpirationHours)
	customValidator := pkgValidator.NewValidator()

	// 5. Initialize Repositories
	roleRepo := role.NewRepository(db)
	userRepo := user.NewRepository(db)
	authRepo := auth.NewRepository(db)

	// 6. Initialize Services
	roleService := role.NewService(roleRepo)
	userService := user.NewService(userRepo)
	authService := auth.NewService(authRepo, jwtManager)

	// 7. Initialize Handlers
	roleHandler := role.NewHandler(roleService, customValidator)
	userHandler := user.NewHandler(userService, customValidator)
	authHandler := auth.NewHandler(authService, customValidator)

	// 8. Initialize Fiber App
	app := fiber.New(fiber.Config{
		AppName:      "Go Fiber API",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	// Register Global Middlewares
	app.Use(middleware.NewRecoveryMiddleware())
	app.Use(middleware.NewLoggerMiddleware())
	app.Use(middleware.NewCORSMiddleware())

	// Protected Auth Middleware
	authMiddleware := middleware.Protected(jwtManager)

	// Health Check Endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "API is running smooth and healthy", fiber.Map{
			"environment": cfg.AppEnv,
			"timestamp":   time.Now().Format(time.RFC3339),
		})
	})

	// API Grouping
	api := app.Group("/api/v1")
	auth.RegisterRoutes(api, authHandler, authMiddleware)
	user.RegisterRoutes(api, userHandler, authMiddleware)
	role.RegisterRoutes(api, roleHandler, authMiddleware)

	// Listen on SIGINT / SIGTERM for Graceful Shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		_ = <-c
		appLogger.Info("Gracefully shutting down server...")
		_ = app.Shutdown()
	}()

	// Start listening
	serverAddr := fmt.Sprintf(":%s", cfg.AppPort)
	appLogger.Info("Server listening on port %s", cfg.AppPort)
	if err := app.Listen(serverAddr); err != nil {
		log.Fatalf("Server failed to listen: %v", err)
	}
}

