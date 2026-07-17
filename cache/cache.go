package cache

import (
	"sync"
	"time"
)

type Cache struct {
	storage map[string]*Item
	mu      sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		storage: make(map[string]*Item),
	}
}

func (c *Cache) Set(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.storage[key] = &Item{
		key:   key,
		value: value,
		exp:   time.Now().Add(ttl),
	}
}

func (c *Cache) Get(key string) (value any, isExist bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	res, ok := c.storage[key]
	if ok && !time.Now().After(res.exp) {
		return res.value, true
	}

	return nil, false
}

func (c *Cache) Exists(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, ok := c.storage[key]
	return ok
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.storage, key)
}

func (c *Cache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var keys []string

	for k := range c.storage {
		keys = append(keys, k)
	}

	return keys
}

func (c *Cache) CleanUp() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key, val := range c.storage {
		if time.Now().After(val.exp) {
			delete(c.storage, key)
		}
	}
}
