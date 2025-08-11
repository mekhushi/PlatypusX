package utils

import (
	"sync"
	"time"
)

type CacheItem struct {
	value      interface{}
	expiration time.Time
}

type Cache struct {
	items map[string]CacheItem
	mu    sync.RWMutex
	size  int
}

func NewCache(size int) *Cache {
	return &Cache{
		items: make(map[string]CacheItem),
		size:  size,
	}
}

func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.items) >= c.size {
		for k := range c.items {
			delete(c.items, k)
			break
		}
	}

	c.items[key] = CacheItem{
		value:      value,
		expiration: time.Now().Add(ttl),
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, found := c.items[key]
	if !found || time.Now().After(item.expiration) {
		return nil, false
	}
	return item.value, true
}
