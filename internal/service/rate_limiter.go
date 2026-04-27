package service

import (
	"context"
	"lumina-platform/internal/cache"
	"lumina-platform/pkg/logger"
	"time"
)

// Authentication service
type RateLimitService struct {
	cache             cache.Cacher
	requestsPerSecond int
	logger            logger.Logger
}

func NewRateLimitService(cache cache.Cacher, requestsPerSecond int, logger logger.Logger) *RateLimitService {
	return &RateLimitService{
		cache:             cache,
		requestsPerSecond: requestsPerSecond,
		logger:            logger,
	}
}

// RateLimitIsExited returns true if rate limit for client is exited
func (rl *RateLimitService) RateLimitIsExceeded(ctx context.Context, key string) (bool, error) {
	value, err := rl.cache.IncrementValue(ctx, key)
	if err != nil {
		return false, err
	}

	rate := int(value)

	if rate == 1 {
		if err := rl.cache.SetTTL(ctx, key, time.Second); err != nil {
			return false, err
		}
	}

	if rate > rl.requestsPerSecond {
		return true, nil
	}

	return false, nil
}
