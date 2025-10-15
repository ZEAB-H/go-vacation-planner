package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "vacation_planner")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Create tables
	createTables(db)
	fmt.Println("Database migration completed successfully!")
}

func createTables(db *sql.DB) {
	// Create vacations table
	vacationsTable := `
	CREATE TABLE IF NOT EXISTS vacations (
		id SERIAL PRIMARY KEY,
		user_id VARCHAR(255),
		destination VARCHAR(255) NOT NULL,
		start_date DATE,
		end_date DATE,
		budget DECIMAL(10,2),
		preferences JSONB,
		itinerary JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Create destinations table
	destinationsTable := `
	CREATE TABLE IF NOT EXISTS destinations (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		country VARCHAR(255),
		latitude DECIMAL(10,8),
		longitude DECIMAL(11,8),
		description TEXT,
		attractions JSONB,
		weather_data JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Execute table creation
	if _, err := db.Exec(vacationsTable); err != nil {
		log.Fatal("Failed to create vacations table:", err)
	}

	if _, err := db.Exec(destinationsTable); err != nil {
		log.Fatal("Failed to create destinations table:", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
