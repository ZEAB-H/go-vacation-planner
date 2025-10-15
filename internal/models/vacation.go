package models

import (
	"time"
)

// Vacation represents a vacation plan
type Vacation struct {
	ID          int       `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	Destination string    `json:"destination" db:"destination"`
	StartDate   time.Time `json:"start_date" db:"start_date"`
	EndDate     time.Time `json:"end_date" db:"end_date"`
	Budget      float64   `json:"budget" db:"budget"`
	Preferences string    `json:"preferences" db:"preferences"` // JSON string
	Itinerary   string    `json:"itinerary" db:"itinerary"`     // JSON string
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Destination represents a travel destination
type Destination struct {
	ID          int     `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	Country     string  `json:"country" db:"country"`
	Latitude    float64 `json:"latitude" db:"latitude"`
	Longitude   float64 `json:"longitude" db:"longitude"`
	Description string  `json:"description" db:"description"`
	Attractions string  `json:"attractions" db:"attractions"` // JSON string
	WeatherData string  `json:"weather_data" db:"weather_data"` // JSON string
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
