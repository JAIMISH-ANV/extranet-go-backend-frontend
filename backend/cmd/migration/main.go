package main

import (
	"database/sql"
	"extranet-go/internal/config"
	"fmt"
	"log"
	"os"

	_ "github.com/denisenkom/go-mssqldb"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/migration/main.go [up|down|status]")
	}

	command := os.Args[1]

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := connectDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	switch command {
	case "up":
		if err := runMigrationsUp(db); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		fmt.Println("Migrations completed successfully")
	case "down":
		if err := runMigrationsDown(db); err != nil {
			log.Fatalf("Failed to rollback migrations: %v", err)
		}
		fmt.Println("Migrations rolled back successfully")
	case "status":
		if err := showMigrationStatus(db); err != nil {
			log.Fatalf("Failed to show migration status: %v", err)
		}
	default:
		log.Fatal("Invalid command. Use: up, down, or status")
	}
}

func connectDB(cfg *config.Config) (*sql.DB, error) {
	connStr := fmt.Sprintf("server=%s;port=%d;database=%s;user id=%s;password=%s;encrypt=false",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.Username,
		cfg.Database.Password,
	)

	db, err := sql.Open("sqlserver", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func runMigrationsUp(db *sql.DB) error {
	// Create migrations table if it doesn't exist
	createMigrationsTable := `
	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='migrations' AND xtype='U')
	CREATE TABLE migrations (
		id INT IDENTITY(1,1) PRIMARY KEY,
		version VARCHAR(255) NOT NULL UNIQUE,
		applied_at DATETIME2 DEFAULT GETDATE()
	)`

	if _, err := db.Exec(createMigrationsTable); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Check if token table exists, if not create it (this mirrors the Python table structure)
	createTokenTable := `
	IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='tbl_zInfo_Credential_extranet_token' AND xtype='U')
	CREATE TABLE tbl_zInfo_Credential_extranet_token (
		ID INT IDENTITY(1,1) PRIMARY KEY,
		Trade_Date DATE NOT NULL,
		Exchange VARCHAR(10) NOT NULL,
		token NVARCHAR(MAX) NOT NULL,
		Created_Time DATETIME2 DEFAULT GETDATE(),
		UNIQUE(Trade_Date, Exchange)
	)`

	if _, err := db.Exec(createTokenTable); err != nil {
		return fmt.Errorf("failed to create token table: %w", err)
	}

	// Record migration
	insertMigration := `
	IF NOT EXISTS (SELECT 1 FROM migrations WHERE version = '001_create_token_table')
	INSERT INTO migrations (version) VALUES ('001_create_token_table')`

	if _, err := db.Exec(insertMigration); err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	return nil
}

func runMigrationsDown(db *sql.DB) error {
	// Drop token table
	dropTokenTable := `
	IF EXISTS (SELECT * FROM sysobjects WHERE name='tbl_zInfo_Credential_extranet_token' AND xtype='U')
	DROP TABLE tbl_zInfo_Credential_extranet_token`

	if _, err := db.Exec(dropTokenTable); err != nil {
		return fmt.Errorf("failed to drop token table: %w", err)
	}

	// Remove migration record
	deleteMigration := `DELETE FROM migrations WHERE version = '001_create_token_table'`
	if _, err := db.Exec(deleteMigration); err != nil {
		return fmt.Errorf("failed to remove migration record: %w", err)
	}

	return nil
}

func showMigrationStatus(db *sql.DB) error {
	fmt.Println("Migration Status:")
	fmt.Println("================")

	rows, err := db.Query("SELECT version, applied_at FROM migrations ORDER BY applied_at")
	if err != nil {
		return fmt.Errorf("failed to query migrations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var version string
		var appliedAt string
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return err
		}
		fmt.Printf("✓ %s (applied: %s)\n", version, appliedAt)
	}

	return nil
}
