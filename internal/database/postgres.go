package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// ConnectWithRetry opens a PostgreSQL connection via GORM and retries Ping until success or maxAttempts is reached.
func ConnectWithRetry(dsn string, maxAttempts int, delay time.Duration, log *logrus.Logger) (*gorm.DB, error) {
	if log == nil {
		log = logrus.New()
	}
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: gormlogger.Default.LogMode(gormlogger.Silent),
		})
		if err == nil {
			var sqlDB *sql.DB
			sqlDB, err = db.DB()
			if err == nil {
				if pingErr := sqlDB.Ping(); pingErr == nil {
					log.WithField("attempt", attempt).Info("[database] PostgreSQL connected successfully")
					return db, nil
				} else {
					err = pingErr
					_ = sqlDB.Close()
				}
			}
		}

		lastErr = err
		log.WithFields(logrus.Fields{
			"attempt":      attempt,
			"max_attempts": maxAttempts,
			"retry_in":     delay.String(),
			"error":        err,
		}).Warn("[database] PostgreSQL is not ready yet, retrying...")

		if attempt < maxAttempts {
			time.Sleep(delay)
		}
	}

	return nil, fmt.Errorf("failed to connect to PostgreSQL after %d attempts: %w", maxAttempts, lastErr)
}

// RunGooseMigrations applies pending SQL migrations using Goose.
func RunGooseMigrations(db *gorm.DB, migrationsFS fs.FS, dir string, log *logrus.Logger) error {
	if log == nil {
		log = logrus.New()
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if migrationsFS != nil {
		goose.SetBaseFS(migrationsFS)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	log.WithField("dir", dir).Info("[database] Running Goose migrations...")
	if err := goose.Up(sqlDB, dir); err != nil {
		return fmt.Errorf("failed to apply goose migrations: %w", err)
	}

	log.Info("[database] Goose migrations applied successfully")
	return nil
}
