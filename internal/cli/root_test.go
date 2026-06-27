package cli_test

import (
	"caching_proxy/internal/cli"
	"caching_proxy/internal/testutil"
	"fmt"
	"testing"
)

type MockApp struct {
	origin  string
	port    int
	ttl     int
	err     error
	timeout int
}

func (a *MockApp) Run(origin string, port, ttl, timeout int) error {
	a.origin = origin
	a.port = port
	a.ttl = ttl
	a.timeout = timeout
	return a.err
}

func TestParseArgs(t *testing.T) {
	type Data struct {
		origin  *string
		port    *int
		ttl     *int
		timeout *int
	}
	tests := []struct {
		name    string
		input   Data
		want    *Data
		wantErr bool
	}{
		{
			name: "valid",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(3000),
				ttl:    testutil.Ptr(120),
			},
			want: testutil.Ptr(Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(3000),
				ttl:    testutil.Ptr(120),
			}),
			wantErr: false,
		},
		{
			name: "valid (default ttl)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(3000),
			},
			want: testutil.Ptr(Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(3000),
				ttl:    testutil.Ptr(60),
			}),
			wantErr: false,
		},
		{
			name: "invalid url (protocol)",
			input: Data{
				origin: testutil.Ptr("ftp://dummyjson.com"),
				port:   testutil.Ptr(3000),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid port (small)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(0),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid port (large)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(65536),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "valid port (small)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(1),
			},
			want: testutil.Ptr(Data{
				port: testutil.Ptr(1),
			}),
			wantErr: false,
		},
		{
			name: "valid port (large)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(65535),
			},
			want: testutil.Ptr(Data{
				port: testutil.Ptr(65535),
			}),
			wantErr: false,
		},
		{
			name: "invalid ttl (small)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(1),
				ttl:    testutil.Ptr(0),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid ttl (large)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(1),
				ttl:    testutil.Ptr(86401),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "valid ttl (small)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(1),
				ttl:    testutil.Ptr(1),
			},
			want: testutil.Ptr(Data{
				ttl: testutil.Ptr(1),
			}),
			wantErr: false,
		},
		{
			name: "valid ttl (large)",
			input: Data{
				origin: testutil.Ptr("https://dummyjson.com"),
				port:   testutil.Ptr(1),
				ttl:    testutil.Ptr(86400),
			},
			want: testutil.Ptr(Data{
				ttl: testutil.Ptr(86400),
			}),
			wantErr: false,
		},
		{
			name: "invalid timeout (small)",
			input: Data{
				origin:  testutil.Ptr("https://dummyjson.com"),
				port:    testutil.Ptr(1),
				timeout: testutil.Ptr(0),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid ttl (large)",
			input: Data{
				origin:  testutil.Ptr("https://dummyjson.com"),
				port:    testutil.Ptr(1),
				timeout: testutil.Ptr(101),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "valid ttl (small)",
			input: Data{
				origin:  testutil.Ptr("https://dummyjson.com"),
				port:    testutil.Ptr(1),
				timeout: testutil.Ptr(1),
			},
			want: testutil.Ptr(Data{
				timeout: testutil.Ptr(100),
			}),
			wantErr: false,
		},
		{
			name: "valid ttl (large)",
			input: Data{
				origin:  testutil.Ptr("https://dummyjson.com"),
				port:    testutil.Ptr(1),
				timeout: testutil.Ptr(100),
			},
			want: testutil.Ptr(Data{
				timeout: testutil.Ptr(100),
			}),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &MockApp{}
			cmd := cli.New(a)

			cliArgs := []string{}
			if tt.input.origin != nil {
				cliArgs = append(cliArgs, fmt.Sprintf("--origin=%s", *tt.input.origin))
			}
			if tt.input.port != nil {
				cliArgs = append(cliArgs, fmt.Sprintf("--port=%d", *tt.input.port))
			}
			if tt.input.ttl != nil {
				cliArgs = append(cliArgs, fmt.Sprintf("--ttl=%d", *tt.input.ttl))
			}
			if tt.input.timeout != nil {
				cliArgs = append(cliArgs, fmt.Sprintf("--timeout=%d", *tt.input.timeout))
			}

			cmd.SetArgs(cliArgs)

			gotErr := cmd.Execute()

			if !tt.wantErr && gotErr != nil {
				t.Fatalf("want nil err, got: %v", gotErr)
			}

			if tt.wantErr && gotErr == nil {
				t.Fatal("want err, got nil err")
			}

			if tt.want != nil {
				if tt.want.origin != nil && *tt.want.origin != a.origin {
					t.Errorf("want origin: %q, got: %q", *tt.want.origin, a.origin)
				}
				if tt.want.port != nil && *tt.want.port != a.port {
					t.Errorf("want port: %v, got: %v", *tt.want.port, a.port)
				}
				if tt.want.ttl != nil && *tt.want.ttl != a.ttl {
					t.Errorf("want ttl: %v, got: %v", *tt.want.ttl, a.ttl)
				}
			}
		})
	}
}
