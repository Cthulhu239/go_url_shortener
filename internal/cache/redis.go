package cache

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewCache() *RedisCache {
	//establishes a redis client to interact with the redis server
	client := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})

	return &RedisCache{
		client: client,
	}
}

func (r *RedisCache) SetCache(shortURL string, longURL string) error {
	short_url := "url:" + shortURL
	err := r.client.Set(
		context.Background(),
		short_url,
		longURL,
		time.Hour,
	).Err()

	err1 := r.SetVisit(shortURL)
	if err1 != nil {
		log.Println(err1)
	}
	return err
}

func (r *RedisCache) GetCache(shortURL string) (string, error) {
	short_url := "url:" + shortURL
	value, err := r.client.Get(
		context.Background(),
		short_url,
	).Result()

	err1 := r.UpdateVisit(shortURL)
	err2 := r.PublishClick(shortURL)

	if err1 != nil {
		log.Println("FAILED TO INCREMENT CLICKS",err1)
	}

	if err2 != nil{
		log.Println("FAILED TO PUBLISH CLICK",err2)
	}

	return value, err
}

func (r *RedisCache) UpdateVisit(shortURL string) error {
	short_url := "clicks:" + shortURL
	_, err := r.client.Incr(
		context.Background(),
		short_url,
	).Result()

	return err
}

func (r *RedisCache) SetVisit(shortURL string) error {
	clicks := "clicks:" + shortURL
	err1 := r.client.Set(
		context.Background(),
		clicks,
		0,
		time.Hour,
	).Err()

	return err1
}

func (r *RedisCache) Info() (string, error) {
	return r.client.Info(context.Background(), "server").Result()
}

func (r *RedisCache) ScanClickKeys(ctx context.Context, cursor uint64) ([]string, uint64, error) {
	return r.client.Scan(ctx, cursor, "clicks:*", 100).Result()
}

func (r *RedisCache) GetDel(ctx context.Context, key string) (int64, error) {
    return r.client.GetDel(ctx, key).Int64()
}

func (r *RedisCache) PublishClick(shortURL string) error{
	return r.client.XAdd(
		context.Background(),
		&redis.XAddArgs{
			Stream: "click-events",
			Values: map[string]interface{}{
				"short_url":shortURL,
			},
		},
	).Err()
}