package cache_test

import (
	"caching_proxy/internal/cache"
	"caching_proxy/internal/cache/repository/memory"
	"caching_proxy/internal/domain"
	"fmt"
	"time"
)

func ExampleService() {
	svc := cache.New(memory.New(time.Minute))

	_ = svc.Set(domain.HTTPMessage{
		Method: "GET",
		URL:    "https://origin/products/1",
		Status: 200,
		Body:   []byte(`{"id":1}`),
	})

	msg, _ := svc.Get("https://origin/products/1", "GET")
	fmt.Println(msg.Status, string(msg.Body))

	miss, _ := svc.Get("https://origin/products/1", "POST")
	fmt.Println(miss == nil)

	// Output:
	// 200 {"id":1}
	// true
}
