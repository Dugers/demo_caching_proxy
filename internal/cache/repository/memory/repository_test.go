package memory

import (
	"caching_proxy/internal/domain"
	"testing"
	"time"
)

func newMessage(id string) domain.HTTPMessage {
	return domain.HTTPMessage{
		URL:     id,
		Body:    []byte(id),
		Headers: map[string][]string{"X-Id": {id}},
		Status:  200,
	}
}

func TestSetThenGet(t *testing.T) {
	r := New(time.Minute)
	_ = r.Set("k", newMessage("k"))

	got, err := r.Get("k")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("want hit, got miss")
	}
	if got.URL != "k" || string(got.Body) != "k" {
		t.Fatalf("unexpected message: %+v", got)
	}
}

func TestGetMiss(t *testing.T) {
	r := New(time.Minute)
	got, err := r.Get("absent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("want miss, got: %+v", got)
	}
}

func TestGetExpiredEvicts(t *testing.T) {
	r := New(time.Minute)
	r.items["stale"] = entry{
		message:   newMessage("stale"),
		expiresAt: time.Now().Add(-time.Second),
	}

	got, err := r.Get("stale")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("want expired miss, got: %+v", got)
	}
	if _, ok := r.items["stale"]; ok {
		t.Fatal("expired entry was not evicted")
	}
}

func TestClear(t *testing.T) {
	r := New(time.Minute)
	_ = r.Set("a", newMessage("a"))
	_ = r.Set("b", newMessage("b"))

	if err := r.Clear(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(r.items) != 0 {
		t.Fatalf("want empty cache after clear, got %d items", len(r.items))
	}
}

func TestGetReturnsCopy(t *testing.T) {
	r := New(time.Minute)
	_ = r.Set("k", newMessage("k"))

	first, _ := r.Get("k")
	first.Headers["X-Id"] = []string{"tampered"}
	first.Body[0] = 'X'

	second, _ := r.Get("k")
	if second.Headers["X-Id"][0] != "k" || string(second.Body) != "k" {
		t.Fatalf("cache was corrupted by caller mutation: %+v", second)
	}
}
