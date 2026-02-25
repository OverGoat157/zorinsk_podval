package services

import (
	"strings"
	"sync"
	"time"
)

// cacheItem wraps a cached value with its expiry time.
type cacheItem struct {
	value     interface{}
	expiresAt time.Time
}

// Cache is a thread-safe in-memory key-value cache with TTL support.
// Uses sync.Map for concurrent access without explicit locking.
type Cache struct {
	store sync.Map
}

// NewCache creates a Cache and starts the background cleanup goroutine.
func NewCache() *Cache {
	c := &Cache{}
	go c.cleanup()
	return c
}

// Set stores a value under key with the given TTL.
func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	c.store.Store(key, cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	})
}

// Get retrieves a value by key. Returns (value, true) on hit, (nil, false) on miss or expiry.
func (c *Cache) Get(key string) (interface{}, bool) {
	raw, ok := c.store.Load(key)
	if !ok {
		return nil, false
	}
	item := raw.(cacheItem)
	if time.Now().After(item.expiresAt) {
		c.store.Delete(key)
		return nil, false
	}
	return item.value, true
}

// Delete removes a single key.
func (c *Cache) Delete(key string) {
	c.store.Delete(key)
}

// InvalidatePrefix removes all keys that start with the given prefix.
func (c *Cache) InvalidatePrefix(prefix string) {
	c.store.Range(func(key, _ interface{}) bool {
		if k, ok := key.(string); ok && strings.HasPrefix(k, prefix) {
			c.store.Delete(k)
		}
		return true
	})
}

// cleanup periodically removes expired entries to prevent memory leaks.
func (c *Cache) cleanup() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		c.store.Range(func(key, value interface{}) bool {
			if item, ok := value.(cacheItem); ok && now.After(item.expiresAt) {
				c.store.Delete(key)
			}
			return true
		})
	}
}
