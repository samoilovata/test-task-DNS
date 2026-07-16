package cache

import (
	"fmt"
	"time"
)

type Manager struct {
	stopChan chan bool
	cache    *Cache
}

func NewManager(c *Cache) *Manager {
	return &Manager{
		stopChan: make(chan bool, 1),
		cache:    c,
	}
}

func (m *Manager) Start(interval time.Duration) {
	go m.backgroundProcess(interval)
}

func (m *Manager) Stop() {
	select {
	case m.stopChan <- true:
		fmt.Println("Закинули в канал соо об остановке")
	default:
		fmt.Println("Нечего останавливать, все уже закрыто")
	}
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
	fmt.Println("Привет мы очищаем кеш прямо сейчас")
	m.cache.CleanUp()
}
