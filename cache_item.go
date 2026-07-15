package test_task_DNS

import "time"

type CacheItem struct {
	key   string
	value any
	exp   time.Time
}
