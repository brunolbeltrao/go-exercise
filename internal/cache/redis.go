package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go-exercise/internal/models"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
	ctx    context.Context
}

// NewRedisCache creates a new Redis cache instance.
// Returns the cache and an error if connection fails.
func NewRedisCache(host, port, password string, db int, ttl time.Duration) (*RedisCache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	ctx := context.Background()

	// Test connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisCache{
		client: rdb,
		ttl:    ttl,
		ctx:    ctx,
	}, nil
}

func (c *RedisCache) Get(p models.Pair) (float64, bool) {
	key := c.key(p)
	val, err := c.client.Get(c.ctx, key).Result()
	if err == redis.Nil {
		return 0, false
	}
	if err != nil {
		// Log error but don't fail - let caller handle cache miss
		return 0, false
	}

	value, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0, false
	}

	return value, true
}

func (c *RedisCache) Set(p models.Pair, v float64) {
	key := c.key(p)
	val := strconv.FormatFloat(v, 'f', -1, 64)
	// Use Set with expiration - ignore error to match Cache interface
	_ = c.client.Set(c.ctx, key, val, c.ttl).Err()
}

func (c *RedisCache) key(p models.Pair) string {
	return fmt.Sprintf("ltp:%s", string(p))
}

// Close closes the Redis connection.
func (c *RedisCache) Close() error {
	return c.client.Close()
}
