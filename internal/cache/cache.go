package cache

import (
	"context"
	"lumina-platform/pkg/logger"
	"time"

	"github.com/redis/go-redis/v9"
)

// OAuth2 is used for rotation of hashes at PKCE security protocol
type OAuth2 interface {
	Write(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Read(ctx context.Context, key string) (string, error)
}

type Cache struct {
	OAuth2
}

func NewCache(client *redis.Client, logger logger.Logger) *Cache {
	return &Cache{
		OAuth2: NewRedisOAuth2Cache(client, logger),
	}
}
