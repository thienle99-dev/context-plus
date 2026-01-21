package optimization

import (
	"crypto/sha256"
	"fmt"
	"hash/fnv"
	"sync"
	"sync/atomic"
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

// ============================================================================
// Generic Sharded Cache - Reduces lock contention for high concurrency
// ============================================================================

const (
	defaultShardCount = 32
	// MinCleanupInterval ensures cleanup doesn't run too frequently for small TTLs
	MinCleanupInterval = 30 * time.Second
)

// ShardedCache is a high-performance cache with sharding to reduce lock contention
type ShardedCache[T any] struct {
	shards    []*cacheShard[T]
	shardMask uint32
	ttl       time.Duration
	hits      atomic.Int64
	misses    atomic.Int64
	stopCh    chan struct{}
}

type cacheShard[T any] struct {
	items map[string]cacheEntry[T]
	mu    sync.RWMutex
}

type cacheEntry[T any] struct {
	value     T
	expiresAt time.Time
}

// NewShardedCache creates a new sharded cache with the given TTL
func NewShardedCache[T any](ttl time.Duration) *ShardedCache[T] {
	return NewShardedCacheWithSize[T](ttl, defaultShardCount)
}

// NewShardedCacheWithSize creates a sharded cache with custom shard count (must be power of 2)
func NewShardedCacheWithSize[T any](ttl time.Duration, shardCount int) *ShardedCache[T] {
	// Ensure shard count is power of 2
	if shardCount <= 0 {
		shardCount = defaultShardCount
	}
	// Round up to next power of 2
	shardCount--
	shardCount |= shardCount >> 1
	shardCount |= shardCount >> 2
	shardCount |= shardCount >> 4
	shardCount |= shardCount >> 8
	shardCount |= shardCount >> 16
	shardCount++

	c := &ShardedCache[T]{
		shards:    make([]*cacheShard[T], shardCount),
		shardMask: uint32(shardCount - 1),
		ttl:       ttl,
		stopCh:    make(chan struct{}),
	}

	for i := range c.shards {
		c.shards[i] = &cacheShard[T]{
			items: make(map[string]cacheEntry[T]),
		}
	}

	go c.cleanupLoop()
	return c
}

func (c *ShardedCache[T]) getShard(key string) *cacheShard[T] {
	h := fnv.New32a()
	h.Write([]byte(key))
	return c.shards[h.Sum32()&c.shardMask]
}

// Get retrieves a value from the cache
func (c *ShardedCache[T]) Get(key string) (T, bool) {
	shard := c.getShard(key)
	shard.mu.RLock()
	item, ok := shard.items[key]
	shard.mu.RUnlock()

	if !ok {
		c.misses.Add(1)
		var zero T
		return zero, false
	}

	if time.Now().After(item.expiresAt) {
		c.misses.Add(1)
		var zero T
		return zero, false
	}

	c.hits.Add(1)
	return item.value, true
}

// Set stores a value in the cache
func (c *ShardedCache[T]) Set(key string, val T) {
	c.SetWithTTL(key, val, c.ttl)
}

// SetWithTTL stores a value with a custom TTL
func (c *ShardedCache[T]) SetWithTTL(key string, val T, ttl time.Duration) {
	shard := c.getShard(key)
	shard.mu.Lock()
	shard.items[key] = cacheEntry[T]{
		value:     val,
		expiresAt: time.Now().Add(ttl),
	}
	shard.mu.Unlock()
}

// Delete removes a key from the cache
func (c *ShardedCache[T]) Delete(key string) {
	shard := c.getShard(key)
	shard.mu.Lock()
	delete(shard.items, key)
	shard.mu.Unlock()
}

// Stats returns cache statistics
func (c *ShardedCache[T]) Stats() (hits, misses int64, hitRate float64) {
	hits = c.hits.Load()
	misses = c.misses.Load()
	total := hits + misses
	if total > 0 {
		hitRate = float64(hits) / float64(total)
	}
	return
}

// Size returns the total number of items across all shards
func (c *ShardedCache[T]) Size() int {
	total := 0
	for _, shard := range c.shards {
		shard.mu.RLock()
		total += len(shard.items)
		shard.mu.RUnlock()
	}
	return total
}

// Clear removes all items from the cache
func (c *ShardedCache[T]) Clear() {
	for _, shard := range c.shards {
		shard.mu.Lock()
		shard.items = make(map[string]cacheEntry[T])
		shard.mu.Unlock()
	}
}

// Close stops the cleanup goroutine
func (c *ShardedCache[T]) Close() {
	close(c.stopCh)
}

func (c *ShardedCache[T]) cleanupLoop() {
	// Use minimum cleanup interval to avoid excessive cleanup for small TTLs
	cleanupInterval := c.ttl
	if cleanupInterval < MinCleanupInterval {
		cleanupInterval = MinCleanupInterval
	}
	
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.cleanup()
		}
	}
}

func (c *ShardedCache[T]) cleanup() {
	now := time.Now()
	for _, shard := range c.shards {
		shard.mu.Lock()
		for k, v := range shard.items {
			if now.After(v.expiresAt) {
				delete(shard.items, k)
			}
		}
		shard.mu.Unlock()
	}
}

// ============================================================================
// OptimizerCache - Specific cache for context optimization
// ============================================================================

type cacheItem struct {
	value     *OptimizedContext
	expiresAt time.Time
}

type OptimizerCache struct {
	*ShardedCache[*OptimizedContext]
}

func NewOptimizerCache(ttl time.Duration) *OptimizerCache {
	return &OptimizerCache{
		ShardedCache: NewShardedCache[*OptimizedContext](ttl),
	}
}

// ============================================================================
// QueryResultCache - Cache for expensive query results
// ============================================================================

// QueryResultCache caches expensive query results like search results
type QueryResultCache struct {
	*ShardedCache[interface{}]
}

// NewQueryResultCache creates a cache for query results
func NewQueryResultCache(ttl time.Duration) *QueryResultCache {
	return &QueryResultCache{
		ShardedCache: NewShardedCache[interface{}](ttl),
	}
}

// GetOrCompute gets a cached result or computes and caches it
func (c *QueryResultCache) GetOrCompute(key string, compute func() (interface{}, error)) (interface{}, error) {
	if val, ok := c.Get(key); ok {
		return val, nil
	}

	result, err := compute()
	if err != nil {
		return nil, err
	}

	c.Set(key, result)
	return result, nil
}
