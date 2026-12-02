package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sirupsen/logrus"
)

// RunMigrations applies all .up.sql migrations from the specified migrations directory.
func RunMigrations(db *sql.DB, migrationsDir string, log *logrus.Logger) error {
	if log == nil {
		log = logrus.New()
	}

	log.WithField("dir", migrationsDir).Info("[migrator] Checking and applying database migrations...")

	// Create schema_migrations table if not exists
	initTable := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(initTable); err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		// If migrations dir is not found at path, try relative lookup
		altDir := filepath.Join("..", migrationsDir)
		files, err = os.ReadDir(altDir)
		if err != nil {
			log.WithFields(logrus.Fields{
				"dir":   migrationsDir,
				"error": err,
			}).Warn("[migrator] Cannot read migrations dir, skipping auto-migrations")
			return nil
		}
		migrationsDir = altDir
	}

	var upFiles []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".up.sql") {
			upFiles = append(upFiles, f.Name())
		}
	}
	sort.Strings(upFiles)

	for _, filename := range upFiles {
		var exists bool
		checkQuery := `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`
		if err := db.QueryRow(checkQuery, filename).Scan(&exists); err != nil {
			return fmt.Errorf("failed to check migration %s: %w", filename, err)
		}

		if exists {
			log.WithField("migration", filename).Debug("[migrator] Migration already applied, skipping")
			continue
		}

		log.WithField("migration", filename).Info("[migrator] Applying migration...")
		content, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", filename, err)
		}

		tx, err := db.BeginTx(context.Background(), nil)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		if _, err := tx.Exec(string(content)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", filename, err)
		}

		recordQuery := `INSERT INTO schema_migrations (version) VALUES ($1)`
		if _, err := tx.Exec(recordQuery, filename); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", filename, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", filename, err)
		}
		log.WithField("migration", filename).Info("[migrator] Successfully applied migration")
	}

	log.Info("[migrator] Migrations are up to date.")
	return nil
}
