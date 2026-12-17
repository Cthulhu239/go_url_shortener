package cache

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewCache() *RedisCache {
	godotenv.Load()
	addr := os.Getenv("REDIS_ADDR")

	if addr == ""{
		addr = "127.0.0.1:6379"
	}
	//establishes a redis client to interact with the redis server
	client := redis.NewClient(&redis.Options{
		Addr: addr,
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

	count, err1 := r.UpdateVisit(shortURL)

	if err1 != nil {
		log.Println("FAILED TO INCREMENT CLICKS", err1)
	} else if count == 1 {
		err := r.PublishClick(shortURL)
		if err != nil {
			log.Println("FAILED TO PUBLISH CLICK EVENT", err)
		}
	}

	return value, err
}

func (r *RedisCache) UpdateVisit(shortURL string) (int64, error) {
	short_url := "clicks:" + shortURL
	count, err := r.client.Incr(
		context.Background(),
		short_url,
	).Result()

	return count, err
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

func (r *RedisCache) GetDel(ctx context.Context, shortURL string) (int64, error) {
	value, err := r.client.GetDel(
		ctx,
		"clicks:"+shortURL,
	).Result()

	if err == redis.Nil {
		return 0, nil
	}

	count, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *RedisCache) PublishClick(shortURL string) error {
	return r.client.XAdd(
		context.Background(),
		&redis.XAddArgs{
			Stream: "click-events",
			Values: map[string]interface{}{
				"short_url": shortURL,
			},
		},
	).Err()
}

func (r *RedisCache) CreateConsumerGroup() error {
	err := r.client.XGroupCreateMkStream(
		context.Background(),
		"click-events",
		"click-workers",
		"0",
	).Err()

	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}

	return nil
}

func (r *RedisCache) ConsumeClicks(ctx context.Context, consumerName string) ([]redis.XMessage, error) {
	result, err := r.client.XReadGroup(
		ctx,
		&redis.XReadGroupArgs{
			Group:    "click-workers",
			Consumer: consumerName,
			Streams:  []string{"click-events", ">"},
			Count:    10,
			Block:    2 * time.Second,
		},
	).Result()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil //normal timeout when no messages arrive
		}
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	return result[0].Messages, nil
}

func (r *RedisCache) AckClick(messageID string) error {
	log.Println("ACK CHECK FOR: ", messageID)
	return r.client.XAck(
		context.Background(),
		"click-events",
		"click-workers",
		messageID,
	).Err()
}

func (r *RedisCache) RestoreClicks(shortURL string, count int64) error {
	return r.client.IncrBy(context.Background(), "clicks:"+shortURL, count).Err()
}

func (r *RedisCache) ClaimPendingClicks(
	ctx context.Context,
	consumerName string,
) ([]redis.XMessage, error) {

	messages, _, err := r.client.XAutoClaim(
		ctx,
		&redis.XAutoClaimArgs{
			Stream:   "click-events",
			Group:    "click-workers",
			Consumer: consumerName,
			MinIdle:  1 * time.Minute,
			Start:    "0-0",
			Count:    10,
		},
	).Result()

	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *RedisCache) IncrementRateLimit(ctx context.Context, ip string) (int64, error) {
	key := "rate:" + ip

	script := redis.NewScript(`
        local count = redis.call("INCR", KEYS[1])

        if count == 1 then
            redis.call("EXPIRE", KEYS[1], 60)
        end

        return count
    `)

	result, err := script.Run(ctx, r.client, []string{key}).Int64()

	if err != nil {
		return 0, err
	}

	return result, err

}
