package server

import (
	"caching_proxy/internal/client"
	"caching_proxy/internal/domain"
	"encoding/json"
	"errors"
	"net/http"
)

func (s *Server) WriteResponse(w http.ResponseWriter, message *domain.HTTPMessage) error {
	for k, v := range message.Headers {
		w.Header()[k] = append([]string(nil), v...)
	}
	w.WriteHeader(message.Status)

	_, err := w.Write(message.Body)
	return err
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, client.ErrBadGateway):
		writeJSONError(w, "bad_gateway", http.StatusBadGateway)
	case errors.Is(err, client.ErrTimeout):
		writeJSONError(w, "gateway_timeout", http.StatusGatewayTimeout)
	default:
		writeInternal(w)
	}
}

func writeInternal(w http.ResponseWriter) {
	writeJSONError(w, "internal_server_error", http.StatusInternalServerError)
}

func writeJSONError(w http.ResponseWriter, err string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err})
}
