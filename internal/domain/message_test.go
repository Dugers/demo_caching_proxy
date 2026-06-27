package domain_test

import (
	"caching_proxy/internal/domain"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClearHopByHop(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name: "clear all",
			input: []string{
				"Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization",
				"TE", "Trailer", "Transfer-Encoding", "Upgrade",
			},
			want: []string{},
		},
		{
			name: "keep end-to-end headers",
			input: []string{
				"Host", "Connection", "Content-Type", "Authorization", "Upgrade", "Accept",
			},
			want: []string{"Host", "Content-Type", "Authorization", "Accept"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := make(map[string][]string)
			for _, h := range tt.input {
				headers[h] = []string(nil)
			}
			message := domain.HTTPMessage{Headers: headers}
			message.ClearHopByHop()

			if len(message.Headers) != len(tt.want) {
				t.Fatalf("got %v, want %v", message.Headers, tt.want)
			}
			for _, h := range tt.want {
				if _, ok := message.Headers[h]; !ok {
					t.Fatalf("header %q was removed but should stay", h)
				}
			}
		})
	}
}

func TestCloneIsIndependent(t *testing.T) {
	orig := &domain.HTTPMessage{
		Method:  "GET",
		URL:     "u",
		Status:  200,
		Headers: map[string][]string{"A": {"1"}},
		Body:    []byte("body"),
	}

	c := orig.Clone()
	c.Headers["A"][0] = "x"
	c.Body[0] = 'X'
	c.Headers["B"] = []string{"2"}

	if orig.Headers["A"][0] != "1" {
		t.Fatal("header value is shared between clone and original")
	}
	if string(orig.Body) != "body" {
		t.Fatal("body is shared between clone and original")
	}
	if _, ok := orig.Headers["B"]; ok {
		t.Fatal("header map is shared between clone and original")
	}
}

func TestCloneNil(t *testing.T) {
	var m *domain.HTTPMessage
	if m.Clone() != nil {
		t.Fatal("Clone of nil must be nil")
	}
}

func TestNewMessageFromRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "http://localhost/a", strings.NewReader("hello"))
	req.Header.Set("X-Test", "1")

	m, err := domain.NewMessageFromRequest(req, "http://origin/a")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Method != http.MethodPost || m.URL != "http://origin/a" || string(m.Body) != "hello" {
		t.Fatalf("unexpected message: %+v", m)
	}
	if m.Headers["X-Test"][0] != "1" {
		t.Fatalf("header not copied: %+v", m.Headers)
	}
}

func TestNewMessageFromResponse(t *testing.T) {
	resp := &http.Response{
		StatusCode: 201,
		Header:     http.Header{"X-A": {"b"}},
		Body:       io.NopCloser(strings.NewReader("hi")),
	}

	m, err := domain.NewMessageFromResponse(resp, http.MethodGet, "u")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Status != 201 || string(m.Body) != "hi" || m.Headers["X-A"][0] != "b" {
		t.Fatalf("unexpected message: %+v", m)
	}
}
