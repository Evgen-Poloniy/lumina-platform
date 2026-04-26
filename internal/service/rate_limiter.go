package service

import (
	"context"
	"errors"
	"lumina-platform/internal/cache"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"strconv"
	"time"
)

// Authentication service
type RateLimitService struct {
	cache     cache.Cacher
	clientTTL time.Duration
	logger    logger.Logger
}

func NewRateLimitService(cache cache.Cacher, clientTTL time.Duration, logger logger.Logger) *RateLimitService {
	return &RateLimitService{
		cache:     cache,
		clientTTL: clientTTL,
		logger:    logger,
	}
}

// GetClientRate is used for checking client ip rate
func (r *RateLimitService) GetClientRate(ctx context.Context, ip string) (int, error) {
	value, err := r.cache.Read(ctx, ip)
	if err != nil {
		if errors.Is(err, errs.ErrCacheMiss) {
			return 0, nil
		}

		return 0, err
	}

	rate, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	return rate, nil
}

// SetClientRate sets rate for client IP
func (r *RateLimitService) SetClientRate(ctx context.Context, ip string, rate int) error {
	return r.cache.Write(ctx, ip, rate, r.clientTTL)
}
