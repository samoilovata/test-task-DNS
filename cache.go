package test_task_DNS

import "time"

type Cache struct {
	storage map[string]*CacheItem
}

func (cache *Cache) New() *Cache {
	return &Cache{
		storage: make(map[string]*CacheItem),
	}
}

func (cache *Cache) Set(key string, value any, ttl time.Duration) {
	if cache.Exists(key) {
		cache.Delete(key)
	}

	newItem := &CacheItem{
		key:   key,
		value: value,
		exp:   time.Now().Add(ttl),
	}

	cache.storage[key] = newItem
}

func (cache *Cache) Get(key string) (value *CacheItem, isExist bool) {
	res, ok := cache.storage[key]
	if ok {
		return res, true
	}

	return nil, false
}

func (cache *Cache) Exists(key string) bool {
	_, ok := cache.storage[key]
	return ok
}

func (cache *Cache) Delete(key string) {
	delete(cache.storage, key)
}

func (cache *Cache) Keys() []string {
	var keys []string

	for k := range cache.storage {
		keys = append(keys, k)
	}

	return keys
}

func (cache *Cache) CleanUp() {
	clear(cache.storage)
}
