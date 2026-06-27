package cli_test

import (
	"caching_proxy/internal/cli"
	"io"
	"testing"
	"time"
)

type mockApp struct {
	origin  string
	port    int
	ttl     time.Duration
	timeout time.Duration
	called  bool
}

func (a *mockApp) Run(origin string, port int, ttl, timeout time.Duration) error {
	a.origin, a.port, a.ttl, a.timeout, a.called = origin, port, ttl, timeout, true
	return nil
}

func TestServeArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
		check   func(*testing.T, *mockApp)
	}{
		{
			name: "valid with defaults",
			args: []string{"serve", "--origin=https://dummyjson.com", "--port=3000"},
			check: func(t *testing.T, a *mockApp) {
				if a.port != 3000 || a.origin != "https://dummyjson.com" {
					t.Fatalf("unexpected origin/port: %+v", a)
				}
				if a.ttl != 60*time.Second || a.timeout != 10*time.Second {
					t.Fatalf("want default ttl=60s timeout=10s, got %v/%v", a.ttl, a.timeout)
				}
			},
		},
		{
			name: "custom durations",
			args: []string{"serve", "--origin=https://x.com", "--port=8080", "--ttl=5m", "--timeout=2s"},
			check: func(t *testing.T, a *mockApp) {
				if a.ttl != 5*time.Minute || a.timeout != 2*time.Second {
					t.Fatalf("got ttl=%v timeout=%v", a.ttl, a.timeout)
				}
			},
		},
		{name: "missing origin", args: []string{"serve", "--port=3000"}, wantErr: true},
		{name: "missing port", args: []string{"serve", "--origin=https://x.com"}, wantErr: true},
		{name: "invalid scheme", args: []string{"serve", "--origin=ftp://x.com", "--port=3000"}, wantErr: true},
		{name: "port too small", args: []string{"serve", "--origin=https://x.com", "--port=0"}, wantErr: true},
		{name: "port too large", args: []string{"serve", "--origin=https://x.com", "--port=70000"}, wantErr: true},
		{name: "non-positive ttl", args: []string{"serve", "--origin=https://x.com", "--port=3000", "--ttl=0s"}, wantErr: true},
		{name: "unexpected positional arg", args: []string{"serve", "--origin=https://x.com", "--port=3000", "extra"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &mockApp{}
			cmd := cli.New(a)
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)

			err := cmd.Execute()

			if tt.wantErr {
				if err == nil {
					t.Fatal("want error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !a.called {
				t.Fatal("app.Run was not called")
			}
			if tt.check != nil {
				tt.check(t, a)
			}
		})
	}
}
