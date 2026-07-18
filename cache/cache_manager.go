package cache

import (
	"log/slog"
	"sync"
	"time"
)

type Manager struct {
	stopChan chan bool
	started  bool
	mu       sync.Mutex
	cache    CacheInterface
}

func NewManager(c CacheInterface) *Manager {
	return &Manager{
		stopChan: make(chan bool, 1),
		started:  false,
		cache:    c,
	}
}

func (m *Manager) Start(interval time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.started {
		slog.Warn("cache manager already started")
		return
	}

	go m.backgroundProcess(interval)
	m.started = true
	slog.Info("cache manager started")
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.started {
		slog.Warn("cache manager already stopped")
		return
	}

	m.stopChan <- true
	m.started = false
	slog.Info("cache manager stopped")
}

func (m *Manager) backgroundProcess(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for {
		select {
		case <-ticker.C:
			m.clear()
		case <-m.stopChan:
			ticker.Stop()
			return
		}
	}
}

func (m *Manager) clear() {
	slog.Info("cache manager starts clearing")

	m.cache.CleanUp()

	slog.Info("cache manager stops clearing")
}
