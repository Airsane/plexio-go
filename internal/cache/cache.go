package cache

import (
	"context"
	"sync"
	"time"
)

type Cache interface {
	Get(context.Context, string) (string, bool, error)
	Set(context.Context, string, string) error
	Close(context.Context) error
}
type entry struct {
	value   string
	expires time.Time
}
type Memory struct {
	mu     sync.RWMutex
	values map[string]entry
	TTL    time.Duration
}

func NewMemory(ttl time.Duration) *Memory { return &Memory{values: map[string]entry{}, TTL: ttl} }
func (m *Memory) Get(_ context.Context, key string) (string, bool, error) {
	m.mu.RLock()
	v, ok := m.values[key]
	m.mu.RUnlock()
	if !ok || time.Now().After(v.expires) {
		return "", false, nil
	}
	return v.value, true, nil
}
func (m *Memory) Set(_ context.Context, key, value string) error {
	m.mu.Lock()
	m.values[key] = entry{value, time.Now().Add(m.TTL)}
	m.mu.Unlock()
	return nil
}
func (m *Memory) Close(context.Context) error { return nil }

type Fallback struct {
	Primary   Cache
	Secondary Cache
}

func (f Fallback) Get(ctx context.Context, key string) (string, bool, error) {
	v, ok, err := f.Primary.Get(ctx, key)
	if err == nil {
		return v, ok, nil
	}
	return f.Secondary.Get(ctx, key)
}
func (f Fallback) Set(ctx context.Context, key, value string) error {
	if err := f.Primary.Set(ctx, key, value); err == nil {
		return nil
	}
	return f.Secondary.Set(ctx, key, value)
}
func (f Fallback) Close(ctx context.Context) error {
	_ = f.Primary.Close(ctx)
	return f.Secondary.Close(ctx)
}
