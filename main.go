package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "API is running",
		})
	})

	// Simple GET endpoint
	r.GET("/api/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from Gin API!",
			"data": gin.H{
				"name":    "Gin API",
				"version": "1.0.0",
			},
		})
	})

	// Simple POST endpoint
	r.POST("/api/echo", func(c *gin.Context) {
		var json map[string]interface{}
		if err := c.ShouldBindJSON(&json); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid JSON",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Data received",
			"data":    json,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "1000"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(r.Run(":" + port))
}