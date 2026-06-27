package server_test

import (
	"caching_proxy/internal/cache"
	"caching_proxy/internal/cache/repository/memory"
	"caching_proxy/internal/client"
	"caching_proxy/internal/domain"
	"caching_proxy/internal/server"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestProxy(origin http.Handler) (http.Handler, func()) {
	o := httptest.NewServer(origin)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := server.New(
		cache.New(memory.New(time.Minute)),
		client.New(o.Client(), 5*time.Second),
		logger,
	)
	return s.SetupServer(o.URL, 0).Handler, o.Close
}

func do(proxy http.Handler, method, target string) *http.Response {
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	proxy.ServeHTTP(rec, req)
	return rec.Result()
}

func TestCacheHitMiss(t *testing.T) {
	var hits int
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = io.WriteString(w, "payload")
	}))
	defer closeOrigin()

	first := do(proxy, http.MethodGet, "/products/1")
	if got := first.Header.Get("X-Cache"); got != "MISS" {
		t.Fatalf("first request: want X-Cache MISS, got %q", got)
	}

	second := do(proxy, http.MethodGet, "/products/1")
	if got := second.Header.Get("X-Cache"); got != "HIT" {
		t.Fatalf("second request: want X-Cache HIT, got %q", got)
	}

	if hits != 1 {
		t.Fatalf("want origin hit once, got %d", hits)
	}
}

func TestDifferentQueryDifferentEntry(t *testing.T) {
	var hits int
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer closeOrigin()

	for _, target := range []string{"/products/1?lang=ru", "/products/1?lang=en"} {
		if got := do(proxy, http.MethodGet, target).Header.Get("X-Cache"); got != "MISS" {
			t.Fatalf("%s: want MISS, got %q", target, got)
		}
	}

	if hits != 2 {
		t.Fatalf("want 2 distinct origin hits, got %d", hits)
	}
}

func TestPostIsBypassedNotCached(t *testing.T) {
	var hits int
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer closeOrigin()

	for i := 0; i < 2; i++ {
		if got := do(proxy, http.MethodPost, "/orders").Header.Get("X-Cache"); got != "BYPASS" {
			t.Fatalf("want BYPASS, got %q", got)
		}
	}

	if hits != 2 {
		t.Fatalf("POST must not be cached: want 2 origin hits, got %d", hits)
	}
}

func TestClearCache(t *testing.T) {
	var hits int
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer closeOrigin()

	do(proxy, http.MethodGet, "/products/1")
	do(proxy, http.MethodGet, "/products/1")
	if hits != 1 {
		t.Fatalf("precondition: want 1 hit, got %d", hits)
	}

	res := do(proxy, http.MethodDelete, "/__cache")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("clear: want 200, got %d", res.StatusCode)
	}
	if body := decode(t, res); body["status"] != "cleared" {
		t.Fatalf("clear: want status=cleared, got %v", body)
	}

	if got := do(proxy, http.MethodGet, "/products/1").Header.Get("X-Cache"); got != "MISS" {
		t.Fatalf("after clear: want MISS, got %q", got)
	}
	if hits != 2 {
		t.Fatalf("after clear: want origin hit again, got %d hits", hits)
	}
}

func TestHealth(t *testing.T) {
	var hits int
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer closeOrigin()

	res := do(proxy, http.MethodGet, "/__health")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", res.StatusCode)
	}
	if body := decode(t, res); body["status"] != "ok" {
		t.Fatalf("want status=ok, got %v", body)
	}
	if hits != 0 {
		t.Fatalf("health must not reach origin, got %d hits", hits)
	}
}

func TestOriginUnreachableReturnsBadGateway(t *testing.T) {
	o := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := o.URL
	o.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := server.New(
		cache.New(memory.New(time.Minute)),
		client.New(http.DefaultClient, 5*time.Second),
		logger,
	)
	proxy := s.SetupServer(deadURL, 0).Handler

	res := do(proxy, http.MethodGet, "/products/1")
	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("want 502, got %d", res.StatusCode)
	}
	if body := decode(t, res); body["error"] != "bad_gateway" {
		t.Fatalf("want error=bad_gateway, got %v", body)
	}
}

func TestHopByHopHeadersStripped(t *testing.T) {
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Keep", "yes")
	}))
	defer closeOrigin()

	res := do(proxy, http.MethodGet, "/products/1")
	if res.Header.Get("Connection") != "" {
		t.Fatal("hop-by-hop Connection header leaked to client")
	}
	if res.Header.Get("X-Keep") != "yes" {
		t.Fatal("end-to-end header X-Keep was dropped")
	}
}

func TestAcceptEncodingForcedIdentity(t *testing.T) {
	var got string
	proxy, closeOrigin := newTestProxy(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Accept-Encoding")
	}))
	defer closeOrigin()

	do(proxy, http.MethodGet, "/products/1")
	if got != "identity" {
		t.Fatalf("want Accept-Encoding=identity at origin, got %q", got)
	}
}

func TestPanicRecoveredAsJSON(t *testing.T) {
	panicking := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := server.Chain(panicking, server.NewPanicMiddleware(logger))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	res := rec.Result()

	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", res.StatusCode)
	}
	if body := decode(t, res); body["error"] != "internal_server_error" {
		t.Fatalf("want error=internal_server_error, got %v", body)
	}
}

func TestOriginTimeoutReturnsGatewayTimeout(t *testing.T) {
	o := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer o.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := server.New(
		cache.New(memory.New(time.Minute)),
		client.New(o.Client(), 30*time.Millisecond),
		logger,
	)
	proxy := s.SetupServer(o.URL, 0).Handler

	res := do(proxy, http.MethodGet, "/slow")
	if res.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("want 504, got %d", res.StatusCode)
	}
	if body := decode(t, res); body["error"] != "gateway_timeout" {
		t.Fatalf("want error=gateway_timeout, got %v", body)
	}
}

type failingCache struct{ clearErr error }

func (f failingCache) Get(string, string) (*domain.HTTPMessage, error) { return nil, nil }
func (f failingCache) Set(domain.HTTPMessage) error                    { return nil }
func (f failingCache) Clear() error                                    { return f.clearErr }

func TestClearErrorReturnsInternalError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := server.New(
		failingCache{clearErr: errors.New("disk on fire")},
		client.New(http.DefaultClient, time.Second),
		logger,
	)
	proxy := s.SetupServer("http://unused", 0).Handler

	res := do(proxy, http.MethodDelete, "/__cache")
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", res.StatusCode)
	}
	if body := decode(t, res); body["error"] != "internal_server_error" {
		t.Fatalf("want error=internal_server_error, got %v", body)
	}
}

func decode(t *testing.T, res *http.Response) map[string]string {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	var body map[string]string
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body
}
