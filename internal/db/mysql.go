package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql" // registers mysql driver with database/sql
)

// DB is global connection pool shared across all packages. It is initialized in Connect() and should be used for all database operations.
var DB *sql.DB

// Connect prepares the MySQL connection pool using values from .env. It does
// not contact the database; call TestConnection to verify it is reachable.
func Connect() error {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")

	// Defaults to no TLS for local dev; sandbox/prod set DB_SSLMODE=require
	tlsParam := ""
	if os.Getenv("DB_SSLMODE") == "require" {
		tlsParam = "&tls=true"
	}

	// parseTime=true is required -- without it the driver scans DATETIME/TIMESTAMP
	// columns as []byte instead of time.Time, and every CreatedAt/RegisteredAt
	// scan in the repository layer would break.
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true%s",
		dbUser, dbPassword, dbHost, dbPort, dbName, tlsParam,
	)

	var err error

	// sql.Open only validates the DSN, does not connect yet.
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	// Connection pool limits — without these, Go's defaults (unlimited open
	// connections, only 2 idle) cause unpredictable latency under concurrent
	// load, since every burst of requests fights for new connections instead
	// of reusing a stable pool.
	DB.SetMaxOpenConns(25)                 // hard cap on concurrent connections
	DB.SetMaxIdleConns(10)                 // keep some warm connections ready to reuse
	DB.SetConnMaxLifetime(5 * time.Minute) // recycle connections periodically

	return nil
}

// TestConnection verifies connectivity by pinging the database. Used at startup
// to fail fast with a clear error if MySQL is unreachable or the credentials
// are wrong. Call it after Connect.
func TestConnection(ctx context.Context) error {
	if err := DB.PingContext(ctx); err != nil {
		return fmt.Errorf("error connecting to the database: %w", err)
	}
	log.Println("Database connected successfully")
	return nil
}
