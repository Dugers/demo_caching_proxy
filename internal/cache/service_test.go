package cache

import (
	"caching_proxy/internal/domain"
	"errors"
	"testing"
)

type stubRepo struct {
	getKey   string
	setKey   string
	cleared  bool
	getValue *domain.HTTPMessage
	getErr   error
}

func (s *stubRepo) Get(key string) (*domain.HTTPMessage, error) {
	s.getKey = key
	return s.getValue, s.getErr
}

func (s *stubRepo) Set(key string, _ domain.HTTPMessage) error {
	s.setKey = key
	return nil
}

func (s *stubRepo) Clear() error {
	s.cleared = true
	return nil
}

func TestServiceGetBuildsKey(t *testing.T) {
	repo := &stubRepo{getValue: &domain.HTTPMessage{URL: "u"}}
	svc := New(repo)

	_, err := svc.Get("https://o/products/1?x=1", "GET")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.getKey != "GET_https://o/products/1?x=1" {
		t.Fatalf("unexpected key: %q", repo.getKey)
	}
}

func TestServiceSetBuildsKeyFromMessage(t *testing.T) {
	repo := &stubRepo{}
	svc := New(repo)

	msg := domain.HTTPMessage{Method: "GET", URL: "https://o/a"}
	if err := svc.Set(msg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.setKey != "GET_https://o/a" {
		t.Fatalf("unexpected key: %q", repo.setKey)
	}
}

func TestServiceClearDelegates(t *testing.T) {
	repo := &stubRepo{}
	svc := New(repo)

	if err := svc.Clear(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.cleared {
		t.Fatal("Clear was not delegated to the repository")
	}
}

func TestServiceGetPropagatesError(t *testing.T) {
	sentinel := errors.New("boom")
	svc := New(&stubRepo{getErr: sentinel})

	if _, err := svc.Get("u", "GET"); !errors.Is(err, sentinel) {
		t.Fatalf("want %v, got %v", sentinel, err)
	}
}
