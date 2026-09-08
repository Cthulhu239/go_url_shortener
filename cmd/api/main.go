package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Cthulhu239/go_url_shortener/internal/cache"
	"github.com/Cthulhu239/go_url_shortener/internal/database"
	"github.com/Cthulhu239/go_url_shortener/internal/handlers"
	"github.com/Cthulhu239/go_url_shortener/internal/queue"
	"github.com/Cthulhu239/go_url_shortener/internal/repository"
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
	redisCache := cache.NewCache()
	repo := repository.NewURLRepository(db)

	service := handlers.NewURLService(repo, redisCache)
	fmt.Println("Connected!")

	q := queue.NewQueue(100)
    ctx,cancel := context.WithCancel(context.Background())
	go func() {
    q.Publish(queue.ClickEvent{ShortURL: "abc"})
    q.Publish(queue.ClickEvent{ShortURL: "xyz"})
    q.Publish(queue.ClickEvent{ShortURL: "def"}) 
    }()

	go func() {
		q.Publish(queue.ClickEvent{
			ShortURL: "abc",
		})
		fmt.Println("published abc")
	}()

    time.Sleep(1 * time.Second)

	go func() {
		for {
			select {
			case event := <-
			}
		}
	}()

	go service.StartClickSyncWorker(context.Background())

	defer db.Close()

	r := gin.Default()
	r.POST("api/shorten", handlers.ShortenUrl(service))
	r.GET("api/:short_url", handlers.RedirectURL(service))
	r.GET("api/test", handlers.TestHandler())

	// Run the server on port 8080
	r.Run(":8080")
}
