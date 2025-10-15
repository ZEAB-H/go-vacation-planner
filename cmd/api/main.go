package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"service": "vacation-planner",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		api.GET("/destinations/search", searchDestinations)
		api.POST("/vacations/plan", planVacation)
		api.GET("/vacations/:id", getVacation)
		api.PUT("/vacations/:id", updateVacation)
		api.DELETE("/vacations/:id", deleteVacation)
		api.GET("/weather/:location", getWeather)
	}

	// Start server
	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// Placeholder handlers
func searchDestinations(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Search destinations endpoint"})
}

func planVacation(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Plan vacation endpoint"})
}

func getVacation(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"id": id, "message": "Get vacation endpoint"})
}

func updateVacation(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"id": id, "message": "Update vacation endpoint"})
}

func deleteVacation(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"id": id, "message": "Delete vacation endpoint"})
}

func getWeather(c *gin.Context) {
	location := c.Param("location")
	c.JSON(http.StatusOK, gin.H{"location": location, "message": "Weather endpoint"})
}
