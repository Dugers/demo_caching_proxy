package client

import (
	"bytes"
	"caching_proxy/internal/domain"
	"context"
	"fmt"
	"net/http"
	"time"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	httpClient HTTPClient
	timeout    time.Duration
}

func New(httpClient HTTPClient, timeout time.Duration) *Client {
	return &Client{
		httpClient: httpClient,
		timeout:    timeout,
	}
}

func (c *Client) Do(ctx context.Context, reqMessage *domain.HTTPMessage) (*domain.HTTPMessage, error) {
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		reqCtx,
		reqMessage.Method,
		reqMessage.URL,
		bytes.NewReader(reqMessage.Body),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInternalError, err)
	}

	for k, v := range reqMessage.Headers {
		req.Header[k] = append([]string(nil), v...)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if reqCtx.Err() != nil {
			return nil, fmt.Errorf("%w: %v", ErrTimeout, err)
		}
		return nil, fmt.Errorf("%w: %v", ErrBadGateway, err)
	}
	defer func() { _ = resp.Body.Close() }()

	return domain.NewMessageFromResponse(resp, reqMessage.Method, reqMessage.URL)
}
