package main

import (
	"context"
	"fmt"
	"log"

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

	q := queue.NewQueue(100)

	service := handlers.NewURLService(repo, redisCache, q)
	fmt.Println("Connected!")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := redisCache.CreateConsumerGroup(); err != nil {
    log.Fatal("failed to create consumer group:", err)
}

    go service.StartClickWorker(ctx)

	//go service.StartClickSyncWorker(context.Background())

	defer db.Close()

	r := gin.Default()
	if err := r.SetTrustedProxies([]string{"0.0.0.0/0"}); err != nil {
    log.Fatal(err)
    }
	r.POST("api/shorten", handlers.RateLimitMiddleWare(service),handlers.ShortenUrl(service))
	r.GET("api/:short_url", handlers.RedirectURL(service))
	r.GET("api/test", handlers.TestHandler())

	// Run the server on port 8080
	r.Run(":8080")
}
