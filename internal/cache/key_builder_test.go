package cache

import (
	"testing"
)

func TestKeyBuilder(t *testing.T) {
	tests := []struct {
		name   string
		url    string
		method string
		want   string
	}{
		{
			name:   "get root",
			url:    "https://dummyjson.com/",
			method: "GET",
			want:   "GET_https://dummyjson.com/",
		},
		{
			name:   "post root",
			url:    "https://dummyjson.com/",
			method: "POST",
			want:   "POST_https://dummyjson.com/",
		},
		{
			name:   "delete root",
			url:    "https://dummyjson.com/",
			method: "DELETE",
			want:   "DELETE_https://dummyjson.com/",
		},
		{
			name:   "path root",
			url:    "https://dummyjson.com/",
			method: "PATH",
			want:   "PATH_https://dummyjson.com/",
		},
		{
			name:   "get root + url path",
			url:    "https://dummyjson.com/test/",
			method: "GET",
			want:   "GET_https://dummyjson.com/test/",
		},
		{
			name:   "post root + url path",
			url:    "https://dummyjson.com/test/",
			method: "POST",
			want:   "POST_https://dummyjson.com/test/",
		},
		{
			name:   "delete root + url path",
			url:    "https://dummyjson.com/test/",
			method: "DELETE",
			want:   "DELETE_https://dummyjson.com/test/",
		},
		{
			name:   "path root + url path",
			url:    "https://dummyjson.com/test/",
			method: "PATH",
			want:   "PATH_https://dummyjson.com/test/",
		},
		{
			name:   "get root + url path + query params",
			url:    "https://dummyjson.com/test/query=42&second=hello",
			method: "GET",
			want:   "GET_https://dummyjson.com/test/query=42&second=hello",
		},
		{
			name:   "post root + url path + query params",
			url:    "https://dummyjson.com/test/query=42&second=hello",
			method: "POST",
			want:   "POST_https://dummyjson.com/test/query=42&second=hello",
		},
		{
			name:   "delete root + url path + query params",
			url:    "https://dummyjson.com/test/query=42&second=hello",
			method: "DELETE",
			want:   "DELETE_https://dummyjson.com/test/query=42&second=hello",
		},
		{
			name:   "path root + url path + query params",
			url:    "https://dummyjson.com/test/query=42&second=hello",
			method: "PATH",
			want:   "PATH_https://dummyjson.com/test/query=42&second=hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Service{}
			got := s.buildKey(tt.url, tt.method)
			if got != tt.want {
				t.Fatalf("want: %q, got: %q", tt.want, got)
			}
		})
	}
}
