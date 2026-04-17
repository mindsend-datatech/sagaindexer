package main

import (
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"

	"sagaindexer/services/auth/internal/config"
	"sagaindexer/services/auth/internal/handler"
	"sagaindexer/services/auth/internal/jwt"
	"sagaindexer/services/auth/internal/repository"
	"sagaindexer/shared/metrics"

	adaptor "github.com/gofiber/adaptor/v2"
	fiber "github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		_ = app.Shutdown()
	}()

	log.Printf("Auth service starting on port %s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// setupApp creates and configures the Fiber application.
func setupApp(cfg *config.Config) (*fiber.App, func()) {
	var userRepo repository.UserRepository
	var sessionRepo repository.SessionRepository
	var cleanup func()

	if cfg.DatabaseURL != "" {
		db, err := sql.Open("postgres", cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}

		if err := db.Ping(); err != nil {
			log.Fatalf("Failed to ping database: %v", err)
		}

		if err := repository.InitSchema(db); err != nil {
			log.Fatalf("Failed to initialize schema: %v", err)
		}

		userRepo = repository.NewPostgresUserRepository(db)
		sessionRepo = repository.NewPostgresSessionRepository(db)
		cleanup = func() { db.Close() }
		log.Println("Using PostgreSQL storage")
	} else {
		userRepo = repository.NewMemoryUserRepository()
		sessionRepo = repository.NewMemorySessionRepository()
		cleanup = func() {}
		log.Println("Using in-memory storage")
	}

	jwtService := jwt.NewService(cfg.JWTSecret, cfg.TokenDuration)
	authHandler := handler.NewAuthHandler(userRepo, sessionRepo, jwtService, cfg.SessionDuration)

	return setupAppWithDeps(authHandler), cleanup
}

// setupAppWithDeps creates the Fiber app with injected dependencies.
func setupAppWithDeps(authHandler *handler.AuthHandler) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "Auth Service",
		DisableStartupMessage: true,
	})

	app.Use(recover.New())
	app.Use(metrics.FiberMiddleware("auth")) // Add metrics middleware

	app.Get("/health", healthHandler)
	app.Get("/metrics", adaptor.HTTPHandler(metrics.Handler()))

	api := app.Group("/api/v1")
	api.Get("/health", healthHandler)
	api.Post("/register", authHandler.Register)
	api.Post("/login", authHandler.Login)
	api.Post("/refresh", authHandler.RefreshToken)
	api.Post("/validate", authHandler.ValidateToken)
	api.Post("/logout", authHandler.Logout)

	return app
}

func healthHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "healthy"})
}
