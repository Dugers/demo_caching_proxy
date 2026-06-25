package cache

import "caching_proxy/internal/domain"

func (s *Service) Get(URL string, method string) (*domain.ResponseSnapshot, error) {
	key := s.buildKey(URL, method)
	return s.repository.Get(key)
}
