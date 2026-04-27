package cache

import (
	"context"
	"lumina-platform/pkg/logger"
	"time"

	"github.com/redis/go-redis/v9"
)

// OAuth2 is used for rotation of hashes at PKCE security protocol
type Cacher interface {
	Write(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Read(ctx context.Context, key string) (string, error)
	IncrementValue(ctx context.Context, key string) (int64, error)
	SetTTL(ctx context.Context, key string, expiration time.Duration) error
}

type Cache struct {
	Cacher
}

func NewCache(client *redis.Client, logger logger.Logger) *Cache {
	return &Cache{
		Cacher: NewRedisOAuth2Cache(client, logger),
	}
}
