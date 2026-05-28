package services

import (
	"context"
	"fmt"
	"time"

	redisclient "github.com/redis/go-redis/v9"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/pkg/redis"
)

var slidingWindowScript = redisclient.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]
redis.call("ZREMRANGEBYSCORE", key, 0, now - window)
local count = redis.call("ZCARD", key)
if count >= limit then
  return {0, count}
end
redis.call("ZADD", key, now, member)
redis.call("EXPIRE", key, math.ceil(window / 1000) + 1)
return {1, count + 1}
`)

type RedisService struct {
	Client *redisclient.Client
}

func NewRedisService(ctx context.Context, cfg *config.Config) (*RedisService, error) {
	client := redis.NewClient(&redisclient.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return &RedisService{Client: client}, nil
}

func (s *RedisService) Close() error {
	return s.Client.Close()
}

func (s *RedisService) Ping(ctx context.Context) error {
	return s.Client.Ping(ctx).Err()
}

func (s *RedisService) Publish(ctx context.Context, channel string, payload []byte) error {
	return s.Client.Publish(ctx, channel, payload).Err()
}

func (s *RedisService) PSubscribe(ctx context.Context, patterns ...string) *redisclient.PubSub {
	return s.Client.PSubscribe(ctx, patterns...)
}

func (s *RedisService) IsRevoked(ctx context.Context, prefix, jti string) (bool, error) {
	if jti == "" {
		return false, nil
	}
	count, err := s.Client.Exists(ctx, fmt.Sprintf("%s%s", prefix, jti)).Result()
	return count > 0, err
}

func (s *RedisService) AllowSlidingWindow(ctx context.Context, key string, limit int, window time.Duration, member string) (bool, int64, error) {
	result, err := slidingWindowScript.Run(ctx, s.Client, []string{key}, time.Now().UnixMilli(), window.Milliseconds(), limit, member).Result()
	if err != nil {
		return false, 0, err
	}
	values, ok := result.([]interface{})
	if !ok || len(values) != 2 {
		return false, 0, fmt.Errorf("unexpected rate limit result")
	}
	allowed, _ := values[0].(int64)
	count, _ := values[1].(int64)
	return allowed == 1, count, nil
}
