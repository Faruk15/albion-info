package cache

import (
	"sync"
	"time"
)

type Memory[T any] struct {
	mu      sync.RWMutex
	ttl     time.Duration
	entries map[string]entry[T]
}

type entry[T any] struct {
	value     T
	expiresAt time.Time
}

func NewMemory[T any](ttl time.Duration) *Memory[T] {
	return &Memory[T]{
		ttl:     ttl,
		entries: make(map[string]entry[T]),
	}
}

func (m *Memory[T]) Set(key string, value T) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.entries[key] = entry[T]{
		value:     value,
		expiresAt: time.Now().Add(m.ttl),
	}
}

func (m *Memory[T]) Get(key string) (T, bool) {
	m.mu.RLock()
	item, ok := m.entries[key]
	m.mu.RUnlock()

	var zero T
	if !ok {
		return zero, false
	}
	if time.Now().After(item.expiresAt) {
		m.mu.Lock()
		delete(m.entries, key)
		m.mu.Unlock()
		return zero, false
	}

	return item.value, true
}
