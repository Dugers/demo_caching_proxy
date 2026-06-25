package memory

import (
	"caching_proxy/internal/domain"
	"time"
)

func (r *Repository) Set(key string, snap domain.ResponseSnapshot) error {
	r.mu.Lock()
	r.cache[key] = snap
	r.ttls[key] = time.Now().Unix() + int64(r.ttl)
	r.mu.Unlock()
	return nil
}
