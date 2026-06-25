package cache

import "caching_proxy/internal/domain"

func (s *Service) Set(snap domain.ResponseSnapshot) error {
	key := s.buildKey(snap.URL, snap.Method)
	return s.repository.Set(key, snap)
}
