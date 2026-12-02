package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "bitlabProject/docs"
	"bitlabProject/internal/handler"
	"bitlabProject/internal/logger"
	"bitlabProject/internal/middleware"
	"bitlabProject/internal/repository"
	"bitlabProject/internal/service"
)

// @title           Bitlab Auth Service API
// @version         1.0
// @description     Authentication microservice with PostgreSQL, Redis, Gin, Logrus, Swagger, and JWT.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Aibar
// @contact.email  aibar@example.com

// @host      localhost:8081
// @BasePath  /

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and JWT token.

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func main() {
	port := getEnv("PORT", "8081")
	pgDSN := getEnv("POSTGRES_DSN", "postgres://aibar:qwerty@localhost:5432/auth-db?sslmode=disable")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	jwtSecret := getEnv("JWT_SECRET", "super-secret-bank-auth-key-32-bytes!")
	logLevel := getEnv("LOG_LEVEL", "info")
	logFormat := getEnv("LOG_FORMAT", "text")

	log := logger.NewLogger(logLevel, logFormat)

	log.WithFields(logrus.Fields{
		"service":    "auth-service",
		"port":       port,
		"log_level":  log.GetLevel().String(),
		"log_format": logFormat,
	}).Info("[auth-service] Starting application...")

	log.Info("[auth-service] Connecting to PostgreSQL...")
	db, err := sql.Open("postgres", pgDSN)
	if err != nil {
		log.WithError(err).Fatal("failed to open db")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.WithFields(logrus.Fields{
			"dsn":   pgDSN,
			"error": err,
		}).Warn("[auth-service] Postgres not reachable")
	} else {
		log.Info("[auth-service] PostgreSQL connected successfully.")
		if err := repository.RunMigrations(db, "migrations", log); err != nil {
			log.WithError(err).Error("[auth-service] Migration error")
		}
	}

	log.WithField("addr", redisAddr).Info("[auth-service] Connecting to Redis...")
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(rdb)

	authSvc := service.NewAuthService(
		userRepo,
		sessionRepo,
		log,
		jwtSecret,
		15*time.Minute,
		7*24*time.Hour,
	)

	authHandler := handler.NewAuthHandler(authSvc, log)

	// Configure Gin
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.HandleMethodNotAllowed = true

	// Middlewares: Logrus request logger and Custom Recovery/500 Error handler
	router.Use(middleware.LoggerMiddleware(log), middleware.RecoveryAndErrorHandler(log))

	// LT04: Custom 404 (Not Found) & 405 (Method Not Allowed) handlers
	router.NoRoute(middleware.NoRouteHandler(log))
	router.NoMethod(middleware.NoMethodHandler(log))

	// LT06: Swagger UI endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	router.GET("/health", authHandler.Health)

	// API routes
	apiV1 := router.Group("/api/v1")
	{
		auth := apiV1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)

			// Protected route
			auth.GET("/me", middleware.AuthMiddleware(authSvc, log), authHandler.GetMe)
		}

		// User routes (demonstrating 404 when user doesn't exist)
		users := apiV1.Group("/users")
		{
			users.GET("/:id", authHandler.GetUserByID)
		}

		// Debug endpoints demonstrating LT04 error handling (404 and 500)
		debug := apiV1.Group("/debug")
		{
			debug.GET("/panic-500", authHandler.TriggerPanic500)
			debug.GET("/error-500", authHandler.TriggerError500)
		}
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.WithField("port", port).Info("[auth-service] HTTP server listening")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.WithError(err).Fatal("server error")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.WithField("signal", sig.String()).Info("[auth-service] Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.WithError(err).Fatal("Server forced shutdown")
	}
	log.Info("[auth-service] Server exited cleanly.")
}
