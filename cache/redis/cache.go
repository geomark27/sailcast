package redis

import (
	"context"
	"encoding/json"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/geomark27/sailcast/core"
)

// Cache implementa core.CacheLayer usando Redis con connection pooling.
type Cache struct {
	client *goredis.Client
	ttl    time.Duration
}

func New(addr, password string, db int, ttl time.Duration) *Cache {
	client := goredis.NewClient(&goredis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &Cache{client: client, ttl: ttl}
}

func (c *Cache) Get(ctx context.Context, key string) ([]core.Metric, bool) {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false
	}
	var metrics []core.Metric
	if err := json.Unmarshal(data, &metrics); err != nil {
		return nil, false
	}
	return metrics, true
}

func (c *Cache) Set(ctx context.Context, key string, metrics []core.Metric) error {
	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

func (c *Cache) Close() error {
	return c.client.Close()
}
