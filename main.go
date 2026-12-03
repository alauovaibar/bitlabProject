package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "bitlabProject/docs"
	"bitlabProject/internal/database"
	"bitlabProject/internal/handler"
	"bitlabProject/internal/logger"
	"bitlabProject/internal/middleware"
	"bitlabProject/internal/repository"
	"bitlabProject/internal/service"
	"bitlabProject/migrations"
)

// @title           Bitlab Main Service API
// @version         1.0
// @description     Learning Management System Main Service for managing courses, chapters, and lessons using Gin, GORM, Goose, PostgreSQL, and Logrus.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Aibar Alauov
// @contact.email  alauovajbar@gmail.com

// @host      localhost:8080
// @BasePath  /

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func main() {
	port := getEnv("PORT", "8080")
	pgDSN := getEnv("POSTGRES_DSN", "postgres://bitlab:bitlab@localhost:5432/bitlab_main?sslmode=disable")
	logLevel := getEnv("LOG_LEVEL", "info")
	logFormat := getEnv("LOG_FORMAT", "text")

	log := logger.NewLogger(logLevel, logFormat)
	log.WithFields(logrus.Fields{
		"service":    "main-service",
		"port":       port,
		"log_level":  log.GetLevel().String(),
		"log_format": logFormat,
	}).Info("[main-service] Starting application...")

	db, err := database.ConnectWithRetry(pgDSN, 10, 2*time.Second, log)
	if err != nil {
		log.WithError(err).Fatal("[main-service] Unable to connect to PostgreSQL, exiting")
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.WithError(err).Fatal("[main-service] Failed to access underlying SQL DB")
	}
	defer sqlDB.Close()

	if err := database.RunGooseMigrations(db, migrations.FS, ".", log); err != nil {
		log.WithError(err).Fatal("[main-service] Database migration failed, exiting")
	}

	// Repositories
	courseRepo := repository.NewCourseRepository(db)
	chapterRepo := repository.NewChapterRepository(db)
	lessonRepo := repository.NewLessonRepository(db)

	// Services
	courseSvc := service.NewCourseService(courseRepo, log)
	chapterSvc := service.NewChapterService(chapterRepo, courseRepo, log)
	lessonSvc := service.NewLessonService(lessonRepo, chapterRepo, log)

	// Handlers
	courseHandler := handler.NewCourseHandler(courseSvc, log)
	chapterHandler := handler.NewChapterHandler(chapterSvc, log)
	lessonHandler := handler.NewLessonHandler(lessonSvc, log)
	systemHandler := handler.NewSystemHandler(log)

	// Configure Gin
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.HandleMethodNotAllowed = true

	router.Use(middleware.LoggerMiddleware(log), middleware.RecoveryAndErrorHandler(log))
	router.NoRoute(middleware.NoRouteHandler(log))
	router.NoMethod(middleware.NoMethodHandler(log))

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/health", systemHandler.Health)

	apiV1 := router.Group("/api/v1")
	{
		courses := apiV1.Group("/courses")
		{
			courses.POST("", courseHandler.Create)
			courses.GET("", courseHandler.GetAll)
			courses.GET("/:id", courseHandler.GetByID)
			courses.PUT("/:id", courseHandler.Update)
			courses.DELETE("/:id", courseHandler.Delete)
			courses.GET("/:id/chapters", chapterHandler.GetByCourseID)
		}

		chapters := apiV1.Group("/chapters")
		{
			chapters.POST("", chapterHandler.Create)
			chapters.GET("", chapterHandler.GetAll)
			chapters.GET("/:id", chapterHandler.GetByID)
			chapters.PUT("/:id", chapterHandler.Update)
			chapters.DELETE("/:id", chapterHandler.Delete)
			chapters.GET("/:id/lessons", lessonHandler.GetByChapterID)
		}

		lessons := apiV1.Group("/lessons")
		{
			lessons.POST("", lessonHandler.Create)
			lessons.GET("", lessonHandler.GetAll)
			lessons.GET("/:id", lessonHandler.GetByID)
			lessons.PUT("/:id", lessonHandler.Update)
			lessons.DELETE("/:id", lessonHandler.Delete)
		}

		debug := apiV1.Group("/debug")
		{
			debug.GET("/panic-500", systemHandler.TriggerPanic500)
			debug.GET("/error-500", systemHandler.TriggerError500)
		}
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.WithField("port", port).Info("[main-service] HTTP server listening")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.WithError(err).Fatal("[main-service] HTTP server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.WithField("signal", sig.String()).Info("[main-service] Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.WithError(err).Fatal("[main-service] Server forced shutdown")
	}
	log.Info("[main-service] Server exited cleanly")
}
