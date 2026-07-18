package unit

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"test-task-DNS/cache"
	"testing"
	"time"
)

func Test_SetGet(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		value        any
		ttl          time.Duration
		wait         time.Duration
		expectResult any
	}{
		{
			name:         "SuccessHit",
			key:          "key1",
			value:        "value",
			ttl:          5 * time.Minute,
			wait:         10 * time.Millisecond,
			expectResult: "value",
		},
		{
			name:         "SuccessMissExpired",
			key:          "key2",
			value:        "value",
			ttl:          1 * time.Millisecond,
			wait:         10 * time.Millisecond,
			expectResult: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := cache.NewCache()

			c.Set(test.key, test.value, test.ttl)

			time.Sleep(test.wait)

			res, _ := c.Get(test.key)

			if res != test.expectResult {
				t.Errorf("%s failed: expected %v, got %v", test.name, test.expectResult, res)
			}
		})
	}
}

func Test_GetMiss(t *testing.T) {
	c := cache.NewCache()

	_, ok := c.Get("key")
	if ok {
		t.Errorf("key should not exist")
	}
}

func Test_Exist(t *testing.T) {
	c := cache.NewCache()

	ok := c.Exists("key")
	if ok {
		t.Errorf("key should not exist")
	}
}

func Test_Delete(t *testing.T) {
	c := cache.NewCache()

	c.Set("key", "value", 5*time.Minute)
	c.Delete("key")

	res, ok := c.Get("key")
	if ok || res != nil {
		t.Errorf("key should not exist but was found: %v", res)
	}
}

func Test_Keys(t *testing.T) {
	c := cache.NewCache()

	c.Set("key1", "value1", 5*time.Minute)
	c.Set("key2", "value2", 5*time.Minute)
	c.Set("key3", "value3", 5*time.Minute)
	c.Set("key4", "value4", 5*time.Minute)
	c.Delete("key2")

	res := c.Keys()
	expectedResult := []string{"key1", "key3", "key4"}

	slices.Sort(res)
	slices.Sort(expectedResult)

	if !reflect.DeepEqual(res, expectedResult) {
		t.Errorf("keys failed: expected %v, got %v", expectedResult, res)
	}
}

func Test_CleanUp(t *testing.T) {
	c := cache.NewCache()

	c.Set("key1", "value1", 1*time.Millisecond)
	c.Set("key2", "value2", 5*time.Minute)

	time.Sleep(10 * time.Millisecond)
	c.CleanUp()

	_, ok1 := c.Get("key1")
	_, ok2 := c.Get("key2")

	if ok1 {
		t.Errorf("key1 should not exist")
	}

	if !ok2 {
		t.Errorf("key2 was deleted but should exist")
	}
}

func Test_ConcurrentAccess(t *testing.T) {
	c := cache.NewCache()
	var wg sync.WaitGroup

	c.Set("key1", "value1", 5*time.Minute)

	for i := 0; i < 1000; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i%10)
			c.Set(key, i, time.Minute)
			c.Get(key)
			c.Exists(key)
		}(i)
	}

	wg.Wait()

	if len(c.Keys()) != 10 {
		t.Errorf("invalid number of keys: %d", len(c.Keys()))
	}
}
