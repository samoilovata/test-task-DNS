# In-memory TTL Cache

A simple thread-safe cache with TTL support

This repository contains:
1. Cache package
2. Unit-tests for cache struct & cache manager
3. Dockerfile

## Features
1. Thread-safe. All operations are protected with Mutex
2. TTL support. Cache uses time-to-live strategy
3. Background cleanup. A goroutine inside cache manager deletes expired entries

# Usage

Basic cache operations:

```go
package main

import (
	"fmt"
	"time"
	"test-task-DNS/cache"
)

func main() {
	c := cache.NewCache()

	c.Set("key1", "value", 5*time.Minute)

	if value, ok := c.Get("key1"); ok {
		fmt.Println(value)
	}

	if c.Exists("key1") {
		fmt.Println("key exists")
	}

	fmt.Println("all keys:", c.Keys())

	c.Delete("key1")
}
```

Cache manager usage for deleting expired keys:

```go
package main

import (
	"time"
	"test-task-DNS/cache"
)

func main() {
	c := cache.NewCache()
	manager := cache.NewManager(c)

	manager.Start(1 * time.Minute) // clean up every minute
	defer manager.Stop()

	c.Set("key1", "value", 30*time.Second)

	//...
}
```

# Cache description

| Method | Description |
|---|---|
| `NewCache() *Cache` | Creates a new empty cache |
| `Set(key string, value any, ttl time.Duration)` | Stores a value under `key`, expiring after `ttl`. Overwrites any existing value for the same key |
| `Get(key string) (value any, isExist bool)` | Returns the value for `key`. `isExist` is `false` if the key is missing or has expired |
| `Exists(key string) bool` | Reports whether `key` exists or not |
| `Delete(key string)` | Removes `key` from the cache |
| `Keys() []string` | Returns all keys (including expired but not yet cleaned up ones) |
| `CleanUp()` | Removes all entries whose TTL has expired |

# Cache manager description

| Method | Description |
|---|---|
| `NewManager(c CacheInterface) *Manager` | Creates a manager |
| `Start(interval time.Duration)` | Starts a background goroutine that calls `CleanUp()` every `interval` |
| `Stop()` | Stops the background goroutine |

# Mock description

This mock is used for manager unit-tests

| Method | Description |
|---|---|
| `NewMock() *Mock` | Creates a new mock |
| `CleanUp()` | Increments a call counter |
| `GetCalls() int` | Returns how many times `CleanUp()` has been called |

# Testing

Run all tests:

```bash
go test ./...
```

Run with the race detector:

```bash
go test -race ./...
```

# Dockerfile usage

To run tests using Docker container, run the following commands:

```bash
docker build -t test-task-dns .
docker run --rm test-task-dns 
```