package cache

import (
	"time"
)

type Item struct {
	key   string
	value any
	exp   time.Time
}
