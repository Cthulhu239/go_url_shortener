package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Cthulhu239/go_url_shortener/internal/cache"
	"github.com/Cthulhu239/go_url_shortener/internal/queue"
	"github.com/Cthulhu239/go_url_shortener/internal/repository"
	"github.com/Cthulhu239/go_url_shortener/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type URLService struct {
	repo  *repository.URLRepository
	cache *cache.RedisCache
	queue *queue.Queue
}

func NewURLService(
	repo *repository.URLRepository,
	redisCache *cache.RedisCache,
	queue *queue.Queue,
) *URLService {
	return &URLService{
		repo:  repo,
		cache: redisCache,
		queue: queue,
	}
}

type ShortenRequest struct {
	LongURL string `json:"long_url"`
}

type RedirectRequest struct {
	ShortURL string `json:"short_url"`
}

func ShortenUrl(r *URLService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var long_url ShortenRequest
		err := c.ShouldBindJSON(&long_url)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid Request",
			})
			return
		}
		id, err := r.repo.InsertURL(long_url.LongURL)
		if err != nil {
			fmt.Println("ERROR: ", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error while inserting long url",
			})
			return
		}
		short_url := service.Base62_encode(id)
		url, err := r.repo.CreateShortURL(id, short_url)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error while creating short url",
			})
			return
		}
		if err := r.cache.SetCache(url, long_url.LongURL); err != nil {
			fmt.Println("CACHE SET ERROR:", err)
		}
		c.JSON(http.StatusCreated, gin.H{
			"url": url,
		})
	}
}

func RedirectURL(r *URLService) gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.Param("short_url")
		if url == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "empty field",
			})
			return
		}
		r.queue.Publish(queue.ClickEvent{
			ShortURL: url,
		})

		longURL, err := r.cache.GetCache(url)

		if err == nil {
			c.Redirect(http.StatusFound, longURL)
			return
		} else {

			long_url, err2 := r.repo.GetLongURLByShortURL(url)
			if err2 != nil {
				fmt.Println("DB ERROR:", err2)

				c.JSON(http.StatusNotFound, gin.H{
					"error": "invalid short url",
				})
				return
			}

			err1 := r.repo.IncreaseVisit(url)
			if err1 != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "failed to increase count",
				})
				return
			}

			if err := r.cache.SetCache(url, long_url); err != nil {
				fmt.Println("CACHE SET ERROR:", err)
			}

			c.Redirect(http.StatusFound, long_url)
			return

		}
	}
}

func TestHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"in": "test",
		})
	}
}

// func (s *URLService) SyncClicks(ctx context.Context) error {
// 	var cursor uint64

// 	for {
// 		keys, nextCursor, err := s.cache.ScanClickKeys(ctx, cursor)
// 		if err != nil {
// 			return err
// 		}

// 		fmt.Println("CLICK KEYS:", keys)

// 		for _, key := range keys {
// 			vis, err := s.cache.GetDel(ctx, key)
// 			if err != nil {
// 				return err
// 			}

// 			fmt.Println("GETDEL:", key, vis)

// 			if vis == 0 {
// 				continue
// 			}

// 			shortURL := strings.TrimPrefix(key, "clicks:")

// 			err = s.repo.IncreaseVisitBy(shortURL, vis)
// 			if err != nil {
// 				log.Println(err)
// 				return err
// 			}

// 			fmt.Println("UPDATED DB:", shortURL, vis)
// 		}

// 		cursor = nextCursor

// 		if cursor == 0 {
// 			break
// 		}
// 	}

// 	return nil
// }

func (s *URLService) StartClickWorker(ctx context.Context) {
	for {
		consumerName, err := os.Hostname()
		if err != nil {
			log.Fatal(err)
		}
		messages, err := s.cache.ClaimPendingClicks(ctx, consumerName)
		if err != nil {
			log.Println("ERROR CLAIMING PENDING CLICKS:", err)
		}

		for _, message := range messages {
			err := s.ProcessClick(message)
			if err != nil {
				log.Println("ERROR PROCESSING PENDING CLICK:", err)
				continue
			}
		}

		messages, err = s.cache.ConsumeClicks(ctx, consumerName)
		if err != nil {
			log.Println("CLICK CONSUMER ERROR", err)
			continue
		}
		log.Println("PROCESSING CLICK...", messages)

		for _, message := range messages {

			err := s.ProcessClick(message)

			if err != nil {
				log.Println("ERROR WHILE PROCESSING CLICK: ", err)
				continue
			}
			//log.Printf("SYNCED CLICKS")
		}
	}
}

func (s *URLService) ProcessClick(message redis.XMessage) error {
	shortURL := message.Values["short_url"].(string)

	count, err := s.cache.GetDel(context.Background(), shortURL)

	if err != nil {
		log.Println("REDIS ERROR:", err)
		return nil
	}

	if count == 0 {
		err := s.cache.AckClick(message.ID)
		if err != nil {
			log.Println("ACK ERROR", err)
			return err
		}
	}

	err = s.repo.ProcessClickEvent(message.ID, shortURL, count)
	if err != nil {
		log.Println("DATABASE ERROR: ", err)
		restoreErr := s.cache.RestoreClicks(shortURL, count)
		if restoreErr != nil {
			log.Println("REDIS FAILED TO RESTORE CLICKS: ", restoreErr)
		}
		return err
	}

	err = s.cache.AckClick(message.ID)
	if err != nil {
		log.Println("ACK ERROR: ", err)
		return err
	}

	log.Printf("SYNCED %d CLICKS FOR %s\n", count, shortURL)
	return nil
}

func RateLimitMiddleWare(s *URLService) gin.HandlerFunc {
	return func(c *gin.Context) {

		ip := c.ClientIP()

		log.Println("RATE LIMIT IP:", ip)

		count, err := s.cache.IncrementRateLimit(c.Request.Context(), ip)

		if err != nil {
			c.JSON(500, gin.H{
				"error": "rate limiter unavailable",
			})
			c.Abort()
			return
		}

		log.Println("RATE LIMIT COUNT:", count)

		if count > 100 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limiter exceeded",
			})
			c.Abort()
			return
		}

		c.Next()

	}
}
