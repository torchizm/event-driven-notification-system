package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"torchizm/event-driven-notification-system/internal/config"
)

func main() {
	// Define flags
	checkOnly := flag.Bool("check", false, "Check migration status without applying")
	migrationsPath := flag.String("path", "./migrations", "Path to migrations directory")
	flag.Parse()

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Build database URL from environment variables
	dbHost := getEnv("DATABASE_HOST", "localhost")
	dbPort := getEnv("DATABASE_PORT", "5432")
	dbUser := getEnv("DATABASE_USER", "notification_user")
	dbPassword := getEnv("DATABASE_PASSWORD", "notification_password")
	dbName := getEnv("DATABASE_NAME", "notification_db")

	databaseURL := fmt.Sprintf(
		"pgx5://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)

	if *checkOnly {
		// Check migration status without applying
		log.Println("Checking migration status...")
		info, err := config.CheckMigrationStatus(databaseURL, *migrationsPath)
		if err != nil {
			log.Fatalf("Failed to check migration status: %v", err)
		}

		fmt.Println("\n=== Migration Status ===")
		if info.CurrentVersion == 0 {
			fmt.Println("Current Version: None (clean database)")
		} else {
			fmt.Printf("Current Version: %d\n", info.CurrentVersion)
		}

		if info.Dirty {
			fmt.Println("Status: DIRTY (migration failed previously)")
			fmt.Println("Action Required: Manual intervention needed")
		} else {
			fmt.Println("Status: Clean")
		}
	} else {
		// Apply migrations
		log.Println("Running database migrations...")
		info, err := config.RunMigrations(databaseURL, *migrationsPath)
		if err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}

		fmt.Println("\n=== Migration Result ===")
		if info.Applied {
			fmt.Printf("Migrated from version %d to %d\n", info.CurrentVersion, info.TargetVersion)
			fmt.Println("Status: SUCCESS")
		} else {
			fmt.Println("No new migrations to apply")
			fmt.Printf("Current version: %d\n", info.CurrentVersion)
			fmt.Println("Status: UP TO DATE")
		}

		if info.Dirty {
			fmt.Println("\nWARNING: Database is in dirty state")
		}
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
