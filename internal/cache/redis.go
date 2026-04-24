package cache

import (
	"context"
	"fmt"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisOAuth2Cache is the implementation of interface OAuth2
type RedisOAuth2Cache struct {
	client *redis.Client
	logger logger.Logger
}

func NewRedisOAuth2Cache(client *redis.Client, logger logger.Logger) *RedisOAuth2Cache {
	return &RedisOAuth2Cache{
		client: client,
		logger: logger,
	}
}

// Write provides writing value to cache by key
func (r *RedisOAuth2Cache) Write(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	err := r.client.Set(ctx, key, value, expiration).Err()
	if err != nil {
		return &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    fmt.Sprintf("error while writing value to cache: %v", err),
		}
	}

	return nil
}

// Read provides reading value from cache by key
func (r *RedisOAuth2Cache) Read(ctx context.Context, key string) (string, error) {
	value, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", &errs.AppError{
				StatusCode: http.StatusInternalServerError,
				Code:       "SERVER_ERROR",
				Message:    "cache does not contain required value",
			}
		}

		return "", &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		}
	}

	if _, err := r.client.Del(ctx, key).Result(); err != nil {
		return "", &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		}
	}

	return value, nil
}
