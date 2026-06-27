package domain_test

import (
	"caching_proxy/internal/domain"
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
				"Connection",
				"Keep-Alive",
				"Proxy-Authenticate",
				"Proxy-Authorization",
				"TE",
				"Trailer",
				"Transfer-Encoding",
				"Upgrade",
			},
			want: []string{},
		},
		{
			name: "smoke with duplicates",
			input: []string{
				"Host",
				"Connection",
				"Keep-Alive",
				"Proxy-Authenticate",
				"Proxy-Authorization",
				"TE",
				"Trailer",
				"Transfer-Encoding",
				"Upgrade",
				"Content-Type",
				"Content-Length",
				"Authorization",
				"User-Agent",
				"Accept",
				"Accept-Encoding",
				"Cache-Control",
				"Cookie",
				"Referer",
				"Origin",
				"X-Request-ID",
				"X-Forwarded-For",
				"X-Real-IP",
				"Connection",
				"Upgrade",
				"User-Agent",
			},
			want: []string{
				"Host",
				"Content-Type",
				"Content-Length",
				"Authorization",
				"User-Agent",
				"Accept",
				"Accept-Encoding",
				"Cache-Control",
				"Cookie",
				"Referer",
				"Origin",
				"X-Request-ID",
				"X-Forwarded-For",
				"X-Real-IP",
			},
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

			gotHeaders := make(map[string]struct{})

			for h := range message.Headers {
				gotHeaders[h] = struct{}{}
			}

			if len(gotHeaders) != len(tt.want) {
				t.Fatalf("got headers: %v, want: %v", gotHeaders, tt.want)
			}

			for _, h := range tt.want {
				if _, ok := gotHeaders[h]; !ok {
					t.Fatalf("extra clear \"%v\" header", h)
				}
			}
		})
	}
}
