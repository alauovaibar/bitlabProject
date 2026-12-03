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

	"bitlabProject/internal/database"
	"bitlabProject/internal/logger"
	"bitlabProject/migrations"
)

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

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "main-service",
		})
	})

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
