package cache

import (
	"caching_proxy/internal/domain"
	"fmt"
)

type Repository interface {
	Get(key string) (*domain.HTTPMessage, error)
	Set(key string, message domain.HTTPMessage) error
	Clear() error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Get(URL string, method string) (*domain.HTTPMessage, error) {
	key := s.buildKey(URL, method)
	return s.repository.Get(key)
}

func (s *Service) Set(message domain.HTTPMessage) error {
	key := s.buildKey(message.URL, message.Method)
	message.ClearHopByHop()
	return s.repository.Set(key, message)
}

func (s *Service) buildKey(URL string, method string) string {
	return fmt.Sprintf("%s_%s", method, URL)
}

func (s *Service) Clear() error {
	return s.repository.Clear()
}
