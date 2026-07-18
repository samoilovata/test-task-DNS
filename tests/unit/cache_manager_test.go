package unit

import (
	"sync"
	"test-task-DNS/cache"
	"testing"
	"time"
)

func Test_MultipleStart(t *testing.T) {
	c := cache.NewMock()
	m := cache.NewManager(c)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			m.Start(1 * time.Second)
		}()
	}

	wg.Wait()
	time.Sleep(1100 * time.Millisecond)

	if c.GetCalls() != 1 {
		t.Errorf("amount of calls should be 1, was %d", c.GetCalls())
	}
}

func Test_MultipleStop(t *testing.T) {
	c := cache.NewMock()
	m := cache.NewManager(c)
	var wg sync.WaitGroup

	m.Start(10 * time.Millisecond)
	time.Sleep(105 * time.Millisecond)
	callsBeforeStop := c.GetCalls()
	m.Stop()

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			m.Stop()
		}()
	}

	wg.Wait()
	time.Sleep(1 * time.Second)

	if c.GetCalls() != callsBeforeStop {
		t.Errorf("amount of calls should be %d, was %d", callsBeforeStop, c.GetCalls())
	}
}

func Test_Start_CallsCleanUpPeriodically(t *testing.T) {
	c := cache.NewMock()
	m := cache.NewManager(c)

	m.Start(10 * time.Millisecond)
	defer m.Stop()

	time.Sleep(35 * time.Millisecond)

	if c.GetCalls() < 2 {
		t.Errorf("expected at least 2 calls, got %d", c.GetCalls())
	}
}
