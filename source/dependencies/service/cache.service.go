package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	cachePrefix  = "cache:"
	cacheTimeout = 250 * time.Millisecond
)

type Cache struct{ client *redis.Client }

func NewCache(client *redis.Client) Cache { return Cache{client} }

func (c Cache) Remember[T any](ctx context.Context, key string, lifetime time.Duration, create func() (T, error)) (T, error) {
	if value, found := c.Get[T](ctx, key); found {
		return value, nil
	}
	value, err := create()
	if err == nil {
		c.Set(ctx, key, value, lifetime)
	}
	return value, err
}

func (c Cache) Get[T any](ctx context.Context, key string) (value T, found bool) {
	ctx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()

	stored, err := c.client.Get(ctx, cachePrefix+key).Bytes()
	if err == nil {
		err = json.Unmarshal(stored, &value)
	}
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			slog.WarnContext(ctx, "cache not read", "key", key, "error", err)
		}
		return *new(T), false
	}
	return value, true
}

func (c Cache) Set(ctx context.Context, key string, value any, lifetime time.Duration) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cacheTimeout)
	defer cancel()

	stored, err := json.Marshal(value)
	if err == nil {
		err = c.client.Set(ctx, cachePrefix+key, stored, lifetime).Err()
	}
	if err != nil {
		slog.WarnContext(ctx, "cache not written", "key", key, "error", err)
	}
}

func (c Cache) Delete(ctx context.Context, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cacheTimeout)
	defer cancel()

	if err := c.client.Del(ctx, cachePrefix+key).Err(); err != nil {
		slog.WarnContext(ctx, "cache not deleted", "key", key, "error", err)
	}
}
