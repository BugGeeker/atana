package cache

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache 是 Atana 的键值缓存抽象，支持 Redis 与进程内内存两种实现。
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Del(ctx context.Context, key string)
	Name() string
	Close() error
}

type redisCache struct {
	client *redis.Client
}

func NewRedis(addr, password string, db int) Cache {
	client := redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})
	return &redisCache{client: client}
}

func (r *redisCache) Name() string { return "redis" }

func (r *redisCache) Get(ctx context.Context, key string) ([]byte, bool) {
	value, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false
	}
	return value, true
}

func (r *redisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *redisCache) Del(ctx context.Context, key string) {
	r.client.Del(ctx, key)
}

func (r *redisCache) Close() error { return r.client.Close() }

type memoryItem struct {
	value    []byte
	expireAt time.Time
}

type memoryCache struct {
	mu    sync.RWMutex
	items map[string]memoryItem
}

func NewMemory() Cache {
	c := &memoryCache{items: map[string]memoryItem{}}
	go c.gc()
	return c
}

func (m *memoryCache) Name() string { return "memory" }

func (m *memoryCache) Get(_ context.Context, key string) ([]byte, bool) {
	m.mu.RLock()
	item, ok := m.items[key]
	m.mu.RUnlock()
	if !ok || (!item.expireAt.IsZero() && time.Now().After(item.expireAt)) {
		return nil, false
	}
	return item.value, true
}

func (m *memoryCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	item := memoryItem{value: append([]byte(nil), value...)}
	if ttl > 0 {
		item.expireAt = time.Now().Add(ttl)
	}
	m.mu.Lock()
	m.items[key] = item
	m.mu.Unlock()
	return nil
}

func (m *memoryCache) Del(_ context.Context, key string) {
	m.mu.Lock()
	delete(m.items, key)
	m.mu.Unlock()
}

func (m *memoryCache) Close() error { return nil }

func (m *memoryCache) gc() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for now := range ticker.C {
		m.mu.Lock()
		for key, item := range m.items {
			if !item.expireAt.IsZero() && now.After(item.expireAt) {
				delete(m.items, key)
			}
		}
		m.mu.Unlock()
	}
}
