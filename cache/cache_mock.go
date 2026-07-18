package cache

import "sync"

type CacheInterface interface {
	CleanUp()
}

type Mock struct {
	mu    sync.Mutex
	calls int
}

func NewMock() *Mock {
	return &Mock{}
}

func (m *Mock) CleanUp() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
}

func (m *Mock) GetCalls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}
