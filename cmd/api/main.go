package main

import (
	"github.com/gin-gonic/gin"
    "github.com/Cthulhu239/go_url_shortener/internal/handlers"
)

func main() {
	// Create a default Gin router
	r := gin.Default()

	// Define a route
	r.GET("/check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.POST("/generate/:url", handlers.generateURL)

	// Run the server on port 8080
	r.Run(":8080")
}
