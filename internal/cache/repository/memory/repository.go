package memory

import (
	"caching_proxy/internal/domain"
	"sync"
	"time"
)

type Repository struct {
	cache map[string]domain.HTTPMessage
	ttls  map[string]int64
	mu    sync.RWMutex
	ttl   int
}

func New(ttl int) *Repository {
	return &Repository{
		cache: make(map[string]domain.HTTPMessage),
		ttls:  make(map[string]int64),
		ttl:   ttl,
	}
}

func (r *Repository) Get(key string) (*domain.HTTPMessage, error) {
	needClear := false
	var respValue *domain.HTTPMessage

	r.mu.RLock()
	if v, ok := r.cache[key]; ok {
		if ttl := r.ttls[key]; ttl > time.Now().Unix() {
			respValue = v.Clone()
		} else {
			needClear = true
		}
	}
	r.mu.RUnlock()
	if needClear {
		r.mu.Lock()
		delete(r.cache, key)
		delete(r.ttls, key)
		r.mu.Unlock()
	}
	return respValue, nil
}

func (r *Repository) Set(key string, message domain.HTTPMessage) error {
	r.mu.Lock()
	r.cache[key] = message
	r.ttls[key] = time.Now().Unix() + int64(r.ttl)
	r.mu.Unlock()
	return nil
}

func (r *Repository) Clear() error {
	r.mu.Lock()
	r.cache = make(map[string]domain.HTTPMessage)
	r.mu.Unlock()
	return nil
}
