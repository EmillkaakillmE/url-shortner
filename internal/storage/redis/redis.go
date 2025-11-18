package redis

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Storage struct {
	client *redis.Client
	ctx    context.Context
}

func New(redisURL string, log *slog.Logger) (*Storage, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Error("failed to parse redis URL", slog.String("cache_url", redisURL), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to parse redis URL: %w", err)
	}

	client := redis.NewClient(opts)
	ctx := context.Background()

	// Проверяем подключение
	if err := client.Ping(ctx).Err(); err != nil {
		log.Error("failed to connect to redis", slog.String("cache_url", redisURL), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}
	log.Info("connected to redis successfully")

	return &Storage{
		client: client,
		ctx:    ctx,
	}, nil
}

// SetURL Для кэширования URL
func (r *Storage) SetURL(alias, originalURL string, expiration time.Duration) error {
	return r.client.Set(r.ctx, "url:"+alias, originalURL, expiration).Err()
}

func (r *Storage) GetURL(alias string) (string, error) {
	return r.client.Get(r.ctx, "url:"+alias).Result()
}

// IncrementClickCount Для статистики
func (r *Storage) IncrementClickCount(alias string) error {
	return r.client.Incr(r.ctx, "stats:clicks:"+alias).Err()
}

func (r *Storage) GetClickCount(alias string) (int64, error) {
	return r.client.Get(r.ctx, "stats:clicks:"+alias).Int64()
}

func (r *Storage) GetUsedAliases() ([]string, error) {
	return r.client.Keys(r.ctx, "url:*").Result()
}
