package main

import (
	"fmt"
	"log"

	"github.com/Cthulhu239/go_url_shortener/internal/database"
	"github.com/Cthulhu239/go_url_shortener/internal/handlers"
	"github.com/Cthulhu239/go_url_shortener/internal/repository"
	"github.com/Cthulhu239/go_url_shortener/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Create a default Gin router
	godotenv.Load()
	db, err := database.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}
	repo := repository.NewURLRepository(db)
	id,err2 := repo.InsertURL("www.google.com")
	if err2 != nil{
		log.Fatal(err2)
	}
	val := service.Base62_encode(id)
	err1 := repo.CreateShortURL(id, val)
	if err1 != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected!")
	defer db.Close()
	r := gin.Default()

	// Define a route
	r.GET("/check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.GET("/generate/:url", handlers.GenerateURL)

	// Run the server on port 8080
	r.Run(":8080")
}
