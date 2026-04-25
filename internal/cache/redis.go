package cache

import (
	"context"
	"errors"
	"fmt"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisOAuth2Cache is the implementation of interface OAuth2
type RedisCache struct {
	client *redis.Client
	logger logger.Logger
}

func NewRedisOAuth2Cache(client *redis.Client, logger logger.Logger) *RedisCache {
	return &RedisCache{
		client: client,
		logger: logger,
	}
}

// Write provides writing value to cache by key
func (r *RedisCache) Write(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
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
func (r *RedisCache) Read(ctx context.Context, key string) (string, error) {
	value, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, errs.ErrCacheMiss) {
			return "", errs.ErrCacheMiss
		}

		return "", &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		}
	}

	return value, nil
}
