package client_test

import (
	"bytes"
	"caching_proxy/internal/client"
	"caching_proxy/internal/domain"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestCancelTimeout(t *testing.T) {
	timeout := 200 * time.Millisecond
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(timeout * 4)
	}))
	defer server.Close()

	c := client.New(server.Client(), timeout)

	reqMessage := &domain.HTTPMessage{
		Method:  http.MethodGet,
		URL:     server.URL,
		Headers: map[string][]string{},
		Body:    []byte{},
	}

	r, err := c.Do(context.Background(), reqMessage)

	if !errors.Is(err, client.ErrTimeout) {
		t.Fatalf("want err: %v, got: %v", client.ErrTimeout, err)
	}
	if r != nil {
		t.Fatalf("want nil resp, got: %+v", *r)
	}
}

func TestBadRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	c := client.New(server.Client(), 10*time.Second)

	reqMessageTemplate := &domain.HTTPMessage{
		Method:  http.MethodGet,
		URL:     server.URL,
		Headers: map[string][]string{},
		Body:    []byte{},
	}

	tests := []struct {
		name    string
		mutable func(*domain.HTTPMessage)
	}{
		{
			name: "invalid method",
			mutable: func(h *domain.HTTPMessage) {
				h.Method = "GET\n"
			},
		},
		{
			name: "invalid url",
			mutable: func(h *domain.HTTPMessage) {
				h.URL = "%"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqMessage := reqMessageTemplate.Clone()
			tt.mutable(reqMessage)

			r, err := c.Do(context.Background(), reqMessage)

			if !errors.Is(err, client.ErrInternalError) {
				t.Fatalf("want err: %v, got: %v", client.ErrInternalError, err)
			}
			if r != nil {
				t.Fatalf("want nil resp, got: %+v", *r)
			}
		})
	}
}

func TestUnreachableOriginIsBadGateway(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := server.URL
	server.Close()

	c := client.New(http.DefaultClient, 10*time.Second)
	reqMessage := &domain.HTTPMessage{Method: http.MethodGet, URL: deadURL}

	_, err := c.Do(context.Background(), reqMessage)
	if !errors.Is(err, client.ErrBadGateway) {
		t.Fatalf("want err: %v, got: %v", client.ErrBadGateway, err)
	}
}

func TestPositive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for h, v := range r.Header {
			w.Header()[h] = append([]string(nil), v...)
		}
		w.WriteHeader(http.StatusOK)
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write(body)
	}))
	defer server.Close()

	tests := []struct {
		name string
		req  *domain.HTTPMessage
	}{
		{
			name: "nil headers and body",
			req: &domain.HTTPMessage{
				Method: http.MethodGet,
				URL:    server.URL,
			},
		},
		{
			name: "nil body",
			req: &domain.HTTPMessage{
				Method: http.MethodGet,
				URL:    server.URL,
				Headers: map[string][]string{
					"Test-Header": {"1", "2", "42", "abc"},
				},
			},
		},
		{
			name: "full",
			req: &domain.HTTPMessage{
				Method: http.MethodGet,
				URL:    server.URL,
				Headers: map[string][]string{
					"Test-Header": {"1", "2", "42", "abc"},
				},
				Body: []byte("Hello world"),
			},
		},
	}

	c := client.New(server.Client(), 10*time.Second)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := c.Do(context.Background(), tt.req)
			if err != nil {
				t.Fatalf("want nil err, got: %v", err)
			}

			if resp.Status != http.StatusOK {
				t.Fatalf("want status %v, got %v", http.StatusOK, resp.Status)
			}

			if !bytes.Equal(tt.req.Body, resp.Body) {
				t.Fatalf("want body %q, got %q", tt.req.Body, resp.Body)
			}

			for k, want := range tt.req.Headers {
				got := resp.Headers[k]
				if !reflect.DeepEqual(want, got) {
					t.Fatalf("header %s: want %v, got %v", k, want, got)
				}
			}
		})
	}
}
