package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"dift_userinfo_go/user-trip-history/config"

	_ "github.com/lib/pq"
)

// NewPostgres สร้าง connection pool ของ PostgreSQL
func NewPostgres(cfg config.PostgresConfig) (*sql.DB, error) {
	if cfg.DSN == "" {
		return nil, fmt.Errorf("postgres DSN is empty")
	}

	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		log.Printf("[DB] Failed to open connection: %v", err)
		return nil, err
	}

	// Connection pool
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("db ping failed: %w", err)
	}

	log.Println("[DB] Connected to PostgreSQL successfully")
	return db, nil
}

// CloseDB ปิด connection
func CloseDB(db *sql.DB) {
	if db == nil {
		return
	}
	if err := db.Close(); err != nil {
		log.Printf("[DB] Error closing database: %v", err)
	} else {
		log.Println("[DB] Database connection closed")
	}
}
