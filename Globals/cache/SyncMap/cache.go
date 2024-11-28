package SyncMap

import (
	"sync"
	"time"
)

// Cache is a generic cache structure using sync.Map
type Cache[K comparable, V any] struct {
	store     sync.Map
	ttl       time.Duration
	expireMux sync.Mutex // Protects cleanup operations
}

// entry wraps the cached value and its expiration time
type entry[V any] struct {
	value      V
	expiration int64 // Unix timestamp in nanoseconds
}

// NewCache creates a new cache with an optional TTL
func NewCache[K comparable, V any](ttl time.Duration) *Cache[K, V] {
	cache := &Cache[K, V]{
		ttl: ttl,
	}
	if ttl > 0 {
		go cache.cleanupExpiredItems()
	}
	return cache
}

// Set adds a key-value pair to the cache with optional TTL
func (c *Cache[K, V]) Set(key K, value V) {
	var expiration int64
	if c.ttl > 0 {
		expiration = time.Now().Add(c.ttl).UnixNano()
	}
	c.store.Store(key, entry[V]{value: value, expiration: expiration})
}

// Get retrieves a value from the cache, returning the value and a boolean indicating if the key exists
func (c *Cache[K, V]) Get(key K) (V, bool) {
	raw, ok := c.store.Load(key)
	if !ok {
		var zero V
		return zero, false
	}

	ent := raw.(entry[V])
	if c.ttl > 0 && ent.expiration > 0 && time.Now().UnixNano() > ent.expiration {
		// If expired, delete it and return not found
		c.store.Delete(key)
		var zero V
		return zero, false
	}

	return ent.value, true
}

// Delete removes a key from the cache
func (c *Cache[K, V]) Delete(key K) {
	c.store.Delete(key)
}

// cleanupExpiredItems periodically removes expired items from the cache
func (c *Cache[K, V]) cleanupExpiredItems() {
	ticker := time.NewTicker(c.ttl)
	defer ticker.Stop()

	for range ticker.C {
		c.expireMux.Lock()
		c.store.Range(func(key, value any) bool {
			ent := value.(entry[V])
			if ent.expiration > 0 && time.Now().UnixNano() > ent.expiration {
				c.store.Delete(key)
			}
			return true
		})
		c.expireMux.Unlock()
	}
}
