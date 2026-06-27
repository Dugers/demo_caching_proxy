package memory

import (
	"caching_proxy/internal/domain"
	"sync"
	"time"
)

type entry struct {
	message   domain.HTTPMessage
	expiresAt time.Time
}

type Repository struct {
	mu    sync.RWMutex
	items map[string]entry
	ttl   time.Duration
}

func New(ttl time.Duration) *Repository {
	return &Repository{
		items: make(map[string]entry),
		ttl:   ttl,
	}
}

func (r *Repository) Get(key string) (*domain.HTTPMessage, error) {
	r.mu.RLock()
	e, ok := r.items[key]
	r.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	if time.Now().After(e.expiresAt) {
		r.mu.Lock()
		delete(r.items, key)
		r.mu.Unlock()
		return nil, nil
	}

	return e.message.Clone(), nil
}

func (r *Repository) Set(key string, message domain.HTTPMessage) error {
	r.mu.Lock()
	r.items[key] = entry{
		message:   *message.Clone(),
		expiresAt: time.Now().Add(r.ttl),
	}
	r.mu.Unlock()
	return nil
}

func (r *Repository) Clear() error {
	r.mu.Lock()
	r.items = make(map[string]entry)
	r.mu.Unlock()
	return nil
}
