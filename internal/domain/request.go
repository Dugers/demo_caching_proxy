package domain

import (
	"io"
	"net/http"
)

var hopByHopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"TE",
	"Trailer",
	"Transfer-Encoding",
	"Upgrade",
}

type ResponseSnapshot struct {
	Method  string
	URL     string
	Headers map[string][]string
	Body    []byte
	Status  int
}

func (r *ResponseSnapshot) Clone() *ResponseSnapshot {
	if r == nil {
		return nil
	}

	body := make([]byte, len(r.Body))
	headers := make(map[string][]string, len(r.Headers))

	copy(body, r.Body)
	for k, v := range r.Headers {
		headers[k] = make([]string, len(v))
		copy(headers[k], v)
	}

	return &ResponseSnapshot{
		Method:  r.Method,
		URL:     r.URL,
		Headers: headers,
		Body:    body,
		Status:  r.Status,
	}
}

func snapshotFromParts(method, url string, body io.Reader, headers http.Header, status int) (*ResponseSnapshot, error) {
	b, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}

	copied := make(map[string][]string, len(headers))
	for k, v := range headers {
		copied[k] = append([]string(nil), v...)
	}

	return &ResponseSnapshot{
		Method:  method,
		URL:     url,
		Body:    b,
		Headers: copied,
		Status:  status,
	}, nil
}

func (r *ResponseSnapshot) ClearHopByHop() {
	for _, key := range hopByHopHeaders {
		delete(r.Headers, key)
	}
}

func NewSnapFromResponse(r *http.Response, method, url string) (*ResponseSnapshot, error) {
	return snapshotFromParts(method, url, r.Body, r.Header, r.StatusCode)
}

func NewSnapFromRequest(r *http.Request, url string) (*ResponseSnapshot, error) {
	return snapshotFromParts(r.Method, url, r.Body, r.Header, 0)
}
