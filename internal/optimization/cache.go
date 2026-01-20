package optimization

import (
	"crypto/sha256"
	"fmt"
	"sync"
	"time"
)

// CacheKey generates a unique key for the optimization request
func CacheKey(query string, filePaths []string, maxTokens int, level string) string {
	// Simple hash combination
	h := sha256.New()
	h.Write([]byte(query))
	h.Write([]byte(fmt.Sprintf("%d:%s", maxTokens, level)))
	for _, f := range filePaths {
		h.Write([]byte(f))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

type cacheItem struct {
	value     *OptimizedContext
	expiresAt time.Time
}

type OptimizerCache struct {
	items map[string]cacheItem
	mu    sync.RWMutex
	ttl   time.Duration
}

func NewOptimizerCache(ttl time.Duration) *OptimizerCache {
	c := &OptimizerCache{
		items: make(map[string]cacheItem),
		ttl:   ttl,
	}
	go c.cleanupLoop()
	return c
}

func (c *OptimizerCache) Get(key string) (*OptimizedContext, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.items[key]
	if !ok {
		return nil, false
	}

	if time.Now().After(item.expiresAt) {
		return nil, false
	}

	return item.value, true
}

func (c *OptimizerCache) Set(key string, val *OptimizedContext) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = cacheItem{
		value:     val,
		expiresAt: time.Now().Add(c.ttl),
	}
}

func (c *OptimizerCache) cleanupLoop() {
	ticker := time.NewTicker(c.ttl * 2)
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, v := range c.items {
			if now.After(v.expiresAt) {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}
