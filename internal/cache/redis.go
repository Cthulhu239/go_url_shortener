package cache

import (
	"context"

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
	err := r.client.Set(
		context.Background(),
		shortURL,
		longURL,
		0,
	).Err()

	return err
}

func (r *RedisCache) GetCache(shortURL string) (string, error) {
	value, err := r.client.Get(
		context.Background(),
		shortURL,
	).Result()
	if err == redis.Nil {
		return "", err
	} else if err != nil {
		return "-1", err
	}
	return value, err
}


func (r *RedisCache) Info() (string, error) {
    return r.client.Info(context.Background(), "server").Result()
}