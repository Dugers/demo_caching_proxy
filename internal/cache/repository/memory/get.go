package memory

import (
	"caching_proxy/internal/domain"
	"time"
)

func (r *Repository) Get(key string) (*domain.ResponseSnapshot, error) {
	needClear := false
	var respValue *domain.ResponseSnapshot

	r.mu.RLock()
	if v, ok := r.cache[key]; ok {
		if ttl, _ := r.ttls[key]; ttl > time.Now().Unix() {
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
