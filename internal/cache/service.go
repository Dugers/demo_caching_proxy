package cache

import (
	"caching_proxy/internal/domain"
)

type Repository interface {
	Get(key string) (*domain.ResponseSnapshot, error)
	Set(key string, snap domain.ResponseSnapshot) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}
