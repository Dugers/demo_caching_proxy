package memory

import (
	"caching_proxy/internal/domain"
	"sync"
)

type Repository struct {
	cache map[string]domain.ResponseSnapshot
	ttls  map[string]int64
	mu    sync.RWMutex
	ttl   int
}

func New(ttl int) *Repository {
	return &Repository{
		cache: make(map[string]domain.ResponseSnapshot),
		ttls:  make(map[string]int64),
		ttl:   ttl,
	}
}
