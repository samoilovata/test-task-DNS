package main

import (
	"test-task-DNS/cache"
	"time"
)

func main() {
	c := cache.NewCache()
	m := cache.NewManager(c)

	m.Start(1)
	time.Sleep(5 * time.Second)
	m.Stop()
	m.Stop()
	time.Sleep(10 * time.Second)
}
