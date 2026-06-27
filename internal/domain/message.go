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

type HTTPMessage struct {
	Method  string
	URL     string
	Headers map[string][]string
	Body    []byte
	Status  int
}

func (m *HTTPMessage) Clone() *HTTPMessage {
	if m == nil {
		return nil
	}

	body := make([]byte, len(m.Body))
	headers := make(map[string][]string, len(m.Headers))

	copy(body, m.Body)
	for k, v := range m.Headers {
		headers[k] = make([]string, len(v))
		copy(headers[k], v)
	}

	return &HTTPMessage{
		Method:  m.Method,
		URL:     m.URL,
		Headers: headers,
		Body:    body,
		Status:  m.Status,
	}
}

func messageFromParts(method, url string, body io.Reader, headers http.Header, status int) (*HTTPMessage, error) {
	b, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}

	copied := make(map[string][]string, len(headers))
	for k, v := range headers {
		copied[k] = append([]string(nil), v...)
	}

	return &HTTPMessage{
		Method:  method,
		URL:     url,
		Body:    b,
		Headers: copied,
		Status:  status,
	}, nil
}

func (m *HTTPMessage) ClearHopByHop() {
	for _, key := range hopByHopHeaders {
		delete(m.Headers, key)
	}
}

func NewMessageFromResponse(r *http.Response, method, url string) (*HTTPMessage, error) {
	return messageFromParts(method, url, r.Body, r.Header, r.StatusCode)
}

func NewMessageFromRequest(r *http.Request, url string) (*HTTPMessage, error) {
	return messageFromParts(r.Method, url, r.Body, r.Header, 0)
}
