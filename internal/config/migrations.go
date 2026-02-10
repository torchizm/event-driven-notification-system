package config

import (
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// MigrationInfo contains information about the migration status
type MigrationInfo struct {
	CurrentVersion uint
	TargetVersion  uint
	Dirty          bool
	Applied        bool
}

// RunMigrations intelligently runs database migrations only if needed
func RunMigrations(databaseURL string, migrationsPath string) (*MigrationInfo, error) {
	info := &MigrationInfo{}

	// Create migrate instance
	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationsPath),
		databaseURL,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Get current migration version
	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return nil, fmt.Errorf("failed to get current migration version: %w", err)
	}

	info.CurrentVersion = version
	info.Dirty = dirty

	// Log current state
	if err == migrate.ErrNilVersion {
		log.Println("[Migrations] No migrations applied yet, starting from scratch")
		info.CurrentVersion = 0
	} else if dirty {
		log.Printf("[Migrations] WARNING: Database is in dirty state at version %d", version)
		log.Println("[Migrations] This may indicate a previous migration failed")
	} else {
		log.Printf("[Migrations] Current database version: %d", version)
	}

	// Run migrations
	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			log.Println("[Migrations] ✓ Database is up to date, no migrations needed")
			info.Applied = false
			info.TargetVersion = info.CurrentVersion
			return info, nil
		}
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Get new version after migration
	newVersion, _, err := m.Version()
	if err != nil {
		log.Println("[Migrations] ✓ Migrations applied successfully (version unavailable)")
		info.Applied = true
		return info, nil
	}

	info.TargetVersion = newVersion
	info.Applied = true

	log.Printf("[Migrations] ✓ Successfully migrated from version %d to %d", version, newVersion)
	return info, nil
}

// CheckMigrationStatus checks if migrations are needed without applying them
func CheckMigrationStatus(databaseURL string, migrationsPath string) (*MigrationInfo, error) {
	info := &MigrationInfo{}

	// Create migrate instance
	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationsPath),
		databaseURL,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Get current migration version
	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return nil, fmt.Errorf("failed to get current migration version: %w", err)
	}

	info.CurrentVersion = version
	info.Dirty = dirty

	if err == migrate.ErrNilVersion {
		info.CurrentVersion = 0
	}

	return info, nil
}
